//go:build linux || freebsd || openbsd || netbsd

package tray

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

func checkTrayAvailable() error {
	if _, err := dbus.SessionBus(); err != nil {
		return fmt.Errorf("sessione D-Bus non disponibile: %w", err)
	}
	return nil
}
