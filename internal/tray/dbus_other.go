//go:build !linux && !freebsd && !openbsd && !netbsd

package tray

func checkTrayAvailable() error {
	return nil
}
