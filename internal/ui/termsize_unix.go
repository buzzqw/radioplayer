//go:build !windows

package ui

import (
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/x/term"
)

const (
	minPreferredCols = 110
	minPreferredRows = 30
)

// ensureMinTerminalSize asks supporting terminal emulators to enlarge the window
// to at least 110x30 so all panels and controls are visible at startup.
func ensureMinTerminalSize() {
	fd := os.Stdout.Fd()
	if !term.IsTerminal(fd) {
		return
	}
	w, h, err := term.GetSize(fd)
	if err != nil || w <= 0 || h <= 0 {
		return
	}
	if w >= minPreferredCols && h >= minPreferredRows {
		return
	}

	targetW := w
	if targetW < minPreferredCols {
		targetW = minPreferredCols
	}
	targetH := h
	if targetH < minPreferredRows {
		targetH = minPreferredRows
	}

	_, _ = fmt.Fprintf(os.Stdout, "\x1b[8;%d;%dt", targetH, targetW)

	// Give the terminal emulator a brief moment to apply the resize before BubbleTea reads TIOCGWINSZ.
	deadline := time.Now().Add(60 * time.Millisecond)
	for time.Now().Before(deadline) {
		nw, nh, err := term.GetSize(fd)
		if err == nil && nw >= targetW && nh >= targetH {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}
