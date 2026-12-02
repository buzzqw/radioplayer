package mpv

import (
	"bufio"
	"encoding/json"
	"net"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
)

type ipcRequest struct {
	Command   []any  `json:"command"`
	RequestID uint64 `json:"request_id"`
}

type ipcResponse struct {
	Data      any    `json:"data"`
	Error     string `json:"error"`
	RequestID uint64 `json:"request_id"`
}

// IPCClient communicates with MPV over a Unix socket or Windows named pipe.
type IPCClient struct {
	socketPath string
	mu         sync.Mutex
	requestID  uint64
	conn       net.Conn
	reader     *bufio.Reader
}

// NewIPCClient creates an IPCClient targeting socketPath.
func NewIPCClient(socketPath string) *IPCClient {
	logging.Default().Info("Inizializzato MPV IPC client: %s", socketPath)
	return &IPCClient{socketPath: socketPath}
}

// Close closes the persistent IPC connection if open.
func (c *IPCClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeLocked()
}

func (c *IPCClient) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
		c.reader = nil
	}
}

func (c *IPCClient) ensureConnLocked(timeout time.Duration) error {
	if c.conn != nil {
		return nil
	}
	conn, err := dialIPC(c.socketPath, timeout)
	if err != nil {
		return err
	}
	c.conn = conn
	c.reader = bufio.NewReader(conn)
	return nil
}

// SendCommand sends an MPV command and returns (data, ok).
func (c *IPCClient) SendCommand(command string, args ...any) (any, bool) {
	return c.dispatch(command, args, 2*time.Second)
}

// SendCommandOK sends an MPV command and returns true if MPV accepted it.
func (c *IPCClient) SendCommandOK(command string, args ...any) bool {
	_, ok := c.dispatch(command, args, 2*time.Second)
	return ok
}

// SendCommandTimeout sends an MPV command with a custom timeout.
func (c *IPCClient) SendCommandTimeout(timeout time.Duration, command string, args ...any) (any, bool) {
	return c.dispatch(command, args, timeout)
}

// GetProperty retrieves an MPV property.
func (c *IPCClient) GetProperty(name string) (any, bool) {
	return c.SendCommand("get_property", name)
}

// SetProperty sets an MPV property.
func (c *IPCClient) SetProperty(name string, value any) bool {
	return c.SendCommandOK("set_property", name, value)
}

func (c *IPCClient) dispatch(command string, args []any, timeout time.Duration) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.requestID++
	reqID := c.requestID
	cmd := make([]any, 0, 1+len(args))
	cmd = append(cmd, command)
	cmd = append(cmd, args...)
	req := ipcRequest{Command: cmd, RequestID: reqID}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, false
	}
	payload = append(payload, '\n')

	for attempt := 0; attempt < 2; attempt++ {
		if err := c.ensureConnLocked(timeout); err != nil {
			c.closeLocked()
			if attempt == 0 {
				continue
			}
			logging.Default().Warn("IPC connessione fallita su '%s': %v", command, err)
			return nil, false
		}

		deadline := time.Now().Add(timeout)
		_ = c.conn.SetDeadline(deadline)

		if _, err := c.conn.Write(payload); err != nil {
			c.closeLocked()
			if attempt == 0 {
				continue
			}
			logging.Default().Warn("IPC write fallita su '%s': %v", command, err)
			return nil, false
		}

		for {
			if time.Now().After(deadline) {
				c.closeLocked()
				if attempt == 0 {
					break
				}
				return nil, false
			}
			line, err := c.reader.ReadBytes('\n')
			if err != nil {
				c.closeLocked()
				if attempt == 0 {
					break
				}
				logging.Default().Warn("IPC read fallita su '%s': %v", command, err)
				return nil, false
			}

			var resp ipcResponse
			if err := json.Unmarshal(line, &resp); err != nil {
				continue
			}
			if resp.RequestID != reqID {
				// Async MPV event: ignore.
				continue
			}
			if resp.Error == "success" {
				return resp.Data, true
			}
			logging.Default().Warn("IPC error su '%s': %s", command, resp.Error)
			return nil, false
		}
	}

	return nil, false
}
