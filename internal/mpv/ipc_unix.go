//go:build !windows

package mpv

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func dialIPC(socketPath string, timeout time.Duration) (net.Conn, error) {
	if _, err := os.Stat(socketPath); err != nil {
		return nil, err
	}
	return net.DialTimeout("unix", socketPath, timeout)
}

// GetSocketPath returns a per-process Unix socket path inside a 0700 temp directory.
func GetSocketPath() string {
	socketDir := filepath.Join(
		os.TempDir(),
		fmt.Sprintf("radioplayer_%d_%d", os.Getuid(), os.Getpid()),
	)
	_ = os.MkdirAll(socketDir, 0o700)
	return filepath.Join(socketDir, "mpv.sock")
}
