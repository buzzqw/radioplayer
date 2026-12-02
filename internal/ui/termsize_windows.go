//go:build windows

package ui

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	minPreferredCols = 110
	minPreferredRows = 30
)

var (
	kernel32                       = windows.NewLazySystemDLL("kernel32.dll")
	procSetConsoleScreenBufferSize = kernel32.NewProc("SetConsoleScreenBufferSize")
	procSetConsoleWindowInfo       = kernel32.NewProc("SetConsoleWindowInfo")
)

func coordToUintptr(c windows.Coord) uintptr {
	return uintptr(uint32(uint16(c.X)) | (uint32(uint16(c.Y)) << 16))
}

// ensureMinTerminalSize enlarges the Windows console / Windows Terminal window
// to at least 110x30 (clamped to maximum desktop fit) when smaller at startup.
func ensureMinTerminalSize() {
	h, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err != nil || h == 0 || h == windows.InvalidHandle {
		return
	}
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(h, &info); err != nil {
		return
	}

	curCols := int(info.Window.Right - info.Window.Left + 1)
	curRows := int(info.Window.Bottom - info.Window.Top + 1)
	if curCols >= minPreferredCols && curRows >= minPreferredRows {
		return
	}

	targetCols := curCols
	if targetCols < minPreferredCols {
		targetCols = minPreferredCols
	}
	targetRows := curRows
	if targetRows < minPreferredRows {
		targetRows = minPreferredRows
	}

	maxCols := int(info.MaximumWindowSize.X)
	maxRows := int(info.MaximumWindowSize.Y)
	if maxCols > 0 && targetCols > maxCols {
		targetCols = maxCols
	}
	if maxRows > 0 && targetRows > maxRows {
		targetRows = maxRows
	}

	bufCols := int(info.Size.X)
	if bufCols < targetCols {
		bufCols = targetCols
	}
	bufRows := int(info.Size.Y)
	if bufRows < targetRows {
		bufRows = targetRows
	}

	// Ensure buffer is large enough before expanding the window rect.
	_, _, _ = procSetConsoleScreenBufferSize.Call(
		uintptr(h),
		coordToUintptr(windows.Coord{X: int16(bufCols), Y: int16(bufRows)}),
	)

	rect := windows.SmallRect{
		Left:   0,
		Top:    0,
		Right:  int16(targetCols - 1),
		Bottom: int16(targetRows - 1),
	}
	_, _, _ = procSetConsoleWindowInfo.Call(
		uintptr(h),
		1,
		uintptr(unsafe.Pointer(&rect)),
	)

	// Also emit xterm resize sequence for Windows Terminal / ConPTY hosts.
	_, _ = fmt.Fprintf(os.Stdout, "\x1b[8;%d;%dt", targetRows, targetCols)
}
