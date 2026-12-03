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

// GetSocketPath returns a Unix socket path inside a freshly created, private
// (0700) directory. The directory name is random, so another local user cannot
// pre-create it in the shared temp dir to intercept the IPC channel.
func GetSocketPath() string {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if st, err := os.Stat(base); err != nil || !st.IsDir() {
		base = os.TempDir()
	}
	socketDir, err := os.MkdirTemp(base, fmt.Sprintf("radioplayer_%d_", os.Getuid()))
	if err != nil {
		socketDir = filepath.Join(base, fmt.Sprintf("radioplayer_%d_%d", os.Getuid(), os.Getpid()))
		_ = os.MkdirAll(socketDir, 0o700)
	}
	return filepath.Join(socketDir, "mpv.sock")
}
