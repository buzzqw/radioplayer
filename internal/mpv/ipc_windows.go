//go:build windows

package mpv

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/Microsoft/go-winio"
)

func dialIPC(socketPath string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(socketPath, &timeout)
}

// GetSocketPath returns a per-process Windows named pipe path.
func GetSocketPath() string {
	return fmt.Sprintf(`\\.\pipe\radio_player_mpv_%d`, os.Getpid())
}
