// Package shortcut creates the application-menu entry for radioplayer:
// a Start Menu .lnk on Windows, a freedesktop .desktop file on Linux/FreeBSD.
package shortcut

import (
	"os"
	"path/filepath"
	"strings"
)

// DisplayName is the name shown in the menu.
const DisplayName = "Radio Player"

// ExePath returns the absolute, symlink-resolved path of the running binary.
func ExePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Abs(exe)
}

// IsTemporaryBinary reports whether exe looks like a throw-away build
// (go run / go test), for which a menu entry would be useless.
func IsTemporaryBinary(exe string) bool {
	p := filepath.ToSlash(exe)
	return strings.Contains(p, "/go-build") || strings.HasPrefix(p, "/tmp/") && strings.Contains(p, "/exe/")
}
