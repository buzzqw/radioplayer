package mpv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
)

// ErrMPVNotFound is returned when the mpv binary is not in PATH.
var ErrMPVNotFound = errors.New(
	"MPV non trovato (cercato accanto all'eseguibile, in $RADIOPLAYER_MPV e nel PATH). Installalo con: " +
		"Ubuntu/Debian: sudo apt install mpv | " +
		"Fedora: sudo dnf install mpv | FreeBSD: pkg install mpv | macOS: brew install mpv | " +
		"Windows: usa lo zip di release, che include mpv.exe",
)

// CheckMPV returns true if mpv is executable.
func CheckMPV() bool {
	cmd := exec.Command(Binary(), "--version")
	return cmd.Run() == nil
}

// AudioStats represents audio metrics polled from MPV.
type AudioStats struct {
	Bitrate      string
	Codec        string
	Cache        string
	BufferStatus string
}

// AudioDeviceOption describes one audio output device detected by MPV.
type AudioDeviceOption struct {
	ID          string
	Description string
}

// ListAudioDevices queries `mpv --audio-device=help` and returns available output devices.
func ListAudioDevices() []AudioDeviceOption {
	out, err := exec.Command(Binary(), "--audio-device=help").Output()
	if err != nil {
		return nil
	}
	var devices []AudioDeviceOption
	for _, rawLine := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(rawLine)
		if !strings.HasPrefix(line, "'") {
			continue
		}
		endQuote := strings.Index(line[1:], "'")
		if endQuote < 0 {
			continue
		}
		id := line[1 : 1+endQuote]
		rest := strings.TrimSpace(line[2+endQuote:])
		desc := strings.TrimSuffix(strings.TrimPrefix(rest, "("), ")")
		if desc == "" {
			desc = id
		}
		devices = append(devices, AudioDeviceOption{ID: id, Description: desc})
	}
	return devices
}

// Controller manages the MPV process lifecycle and IPC communication.
type Controller struct {
	SocketPath     string
	AudioDevice    string
	AudioOutputDev string
	IPC            *IPCClient

	mu      sync.Mutex
	cmd     *exec.Cmd
	waitCh  chan error
	running bool
}

// NewController creates a new MPVController.
func NewController(socketPath, audioDevice string) *Controller {
	if socketPath == "" {
		socketPath = GetSocketPath()
	}
	logging.Default().Info("Inizializzato MPVController su %s", socketPath)
	return &Controller{
		SocketPath:  socketPath,
		AudioDevice: audioDevice,
		IPC:         NewIPCClient(socketPath),
	}
}

// Start launches mpv with the given stream URL and volume.
func (c *Controller) Start(streamURL string, volume int) bool {
	c.IPC.Close()
	if runtime.GOOS != "windows" {
		_ = os.Remove(c.SocketPath)
	}

	args := []string{
		"--no-video",
		fmt.Sprintf("--volume=%d", volume),
		"--quiet",
		"--no-terminal",
		"--cache=yes",
		"--demuxer-max-bytes=8M",
		"--audio-buffer=0.5",
		fmt.Sprintf("--input-ipc-server=%s", c.SocketPath),
	}
	if c.AudioDevice != "" {
		args = append(args, fmt.Sprintf("--ao=%s", c.AudioDevice))
	}
	if c.AudioOutputDev != "" {
		args = append(args, fmt.Sprintf("--audio-device=%s", c.AudioOutputDev))
	}
	// "--" ends option parsing: a URL starting with "-" can never become an mpv option.
	args = append(args, "--", streamURL)

	logging.Default().Info("Avvio MPV: %s (volume %d) %s", Binary(), volume, logging.RedactURL(streamURL))

	cmd := exec.Command(Binary(), args...)
	configureProcess(cmd)

	if err := cmd.Start(); err != nil {
		logging.Default().Error("Errore avvio MPV: %v", err)
		return false
	}

	waitCh := make(chan error, 1)
	c.mu.Lock()
	c.cmd = cmd
	c.waitCh = waitCh
	c.running = true
	c.mu.Unlock()

	go func() {
		err := cmd.Wait()
		c.mu.Lock()
		if c.cmd == cmd {
			c.running = false
		}
		c.mu.Unlock()
		waitCh <- err
		close(waitCh)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !c.IsRunning() {
			logging.Default().Error("MPV terminato durante l'avvio")
			c.clearProcess()
			return false
		}
		if runtime.GOOS == "windows" {
			time.Sleep(200 * time.Millisecond)
			break
		}
		if _, err := os.Stat(c.SocketPath); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if !c.IsRunning() {
		logging.Default().Error("MPV terminato immediatamente")
		c.clearProcess()
		return false
	}

	if !c.waitForIPC(1 * time.Second) {
		logging.Default().Error("MPV avviato ma IPC non raggiungibile")
		c.Stop()
		return false
	}

	logging.Default().Info("MPV avviato con successo")
	return true
}

func (c *Controller) waitForIPC(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, ok := c.IPC.SendCommandTimeout(300*time.Millisecond, "get_property", "volume"); ok {
			return true
		}
		if !c.IsRunning() {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func (c *Controller) clearProcess() {
	c.mu.Lock()
	c.cmd = nil
	c.waitCh = nil
	c.running = false
	c.mu.Unlock()
}

// Stop terminates the MPV process and cleans up the IPC socket.
func (c *Controller) Stop() {
	c.mu.Lock()
	cmd := c.cmd
	waitCh := c.waitCh
	running := c.running
	c.mu.Unlock()

	if cmd != nil && cmd.Process != nil && running {
		logging.Default().Info("Fermata MPV")
		terminateProcess(cmd)
		if waitCh != nil {
			select {
			case <-waitCh:
			case <-time.After(2 * time.Second):
				logging.Default().Warn("MPV non risponde, force kill")
				killProcess(cmd)
				select {
				case <-waitCh:
				case <-time.After(1 * time.Second):
				}
			}
		}
	}

	c.IPC.Close()
	c.clearProcess()
	if runtime.GOOS != "windows" {
		_ = os.Remove(c.SocketPath)
	}
}

// CleanupSocketDir removes the per-process Unix socket directory on exit.
func (c *Controller) CleanupSocketDir() {
	if runtime.GOOS == "windows" || c.SocketPath == "" {
		return
	}
	_ = os.Remove(c.SocketPath)
	_ = os.Remove(filepath.Dir(c.SocketPath))
}

// IsRunning returns true if MPV is still alive.
func (c *Controller) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cmd != nil && c.running
}

func (c *Controller) SetVolume(volume int) bool {
	return c.IPC.SetProperty("volume", volume)
}

func (c *Controller) SetMute(muted bool) bool {
	return c.IPC.SetProperty("mute", muted)
}

func (c *Controller) SetPause(paused bool) bool {
	return c.IPC.SetProperty("pause", paused)
}

func (c *Controller) SetAudioOutputDevice(dev string) bool {
	c.mu.Lock()
	c.AudioOutputDev = dev
	running := c.cmd != nil && c.running
	c.mu.Unlock()
	if running {
		if dev == "" {
			dev = "auto"
		}
		return c.IPC.SetProperty("audio-device", dev)
	}
	return true
}

// GetAudioStats queries bitrate, codec, cache duration, and buffer status from MPV.
func (c *Controller) GetAudioStats() AudioStats {
	var stats AudioStats

	if val, ok := c.IPC.GetProperty("audio-bitrate"); ok && val != nil {
		if br, ok := asFloat(val); ok && br > 0 {
			stats.Bitrate = fmt.Sprintf("%d kbps", int(br/1000))
		}
	}

	if val, ok := c.IPC.GetProperty("audio-codec-name"); ok && val != nil {
		if codec, ok := val.(string); ok && codec != "" {
			stats.Codec = strings.ToUpper(codec)
		}
	}

	if val, ok := c.IPC.GetProperty("demuxer-cache-duration"); ok && val != nil {
		if cache, ok := asFloat(val); ok && cache > 0 {
			stats.Cache = fmt.Sprintf("%.1fs", cache)
		}
	}

	if val, ok := c.IPC.GetProperty("paused-for-cache"); ok {
		if buffering, ok := val.(bool); ok && buffering {
			stats.BufferStatus = "BUFFERING"
			return stats
		}
	}

	if val, ok := c.IPC.GetProperty("cache-buffering-state"); ok && val != nil {
		switch v := val.(type) {
		case float64:
			stats.BufferStatus = fmt.Sprintf("%d%%", int(v))
		case int:
			stats.BufferStatus = fmt.Sprintf("%d%%", v)
		default:
			stats.BufferStatus = "OK"
		}
	} else {
		stats.BufferStatus = "OK"
	}

	return stats
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
