package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/buzzqw/radioplayer/internal/mpv"
)

// Hooks replaced in tests.
var (
	mpvAvailableFn = mpv.CheckMPV
	mpvDownloadFn  = func(ctx context.Context, progress mpv.ProgressFunc) error {
		return mpv.Download(ctx, mpv.WindowsURL, mpv.WindowsSHA256, mpv.ManagedDir(), progress)
	}
	mpvInstallDir = mpv.ManagedDir
)

// ensureMPV makes sure mpv can be started. On Windows, when it is missing and
// the session is interactive, it offers to download it. It returns false only
// if the user should not continue; when it returns true but mpv is still
// missing, the normal "mpv not found" error is reported later by the player.
func ensureMPV(goos string, interactive bool, in io.Reader, out io.Writer) bool {
	if mpvAvailableFn() {
		return true
	}
	if goos != "windows" || !interactive {
		return true
	}

	_, _ = fmt.Fprintln(out, "⚠️  mpv non trovato: è il motore di riproduzione audio di Radio Player.")
	_, _ = fmt.Fprintf(out, "   Scaricarlo ora (~%d MB) in %s ? [S/n] ", mpv.WindowsSizeMB, mpvInstallDir())

	answer, _ := bufio.NewReader(in).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "", "s", "si", "sì", "y", "yes":
	default:
		_, _ = fmt.Fprintln(out, "   Download annullato. Installa mpv o imposta RADIOPLAYER_MPV.")
		return true
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	lastPct := -1
	err := mpvDownloadFn(ctx, func(done, total int64) {
		if total <= 0 {
			return
		}
		pct := int(done * 100 / total)
		if pct != lastPct {
			lastPct = pct
			_, _ = fmt.Fprintf(out, "\r   Download: %3d%% (%d/%d MB)", pct, done>>20, total>>20)
		}
	})
	_, _ = fmt.Fprintln(out)
	if err != nil {
		_, _ = fmt.Fprintf(out, "❌ Download di mpv fallito: %v\n", err)
		return true
	}
	_, _ = fmt.Fprintln(out, "✅ mpv installato.")
	_, _ = fmt.Fprintln(out)
	return true
}
