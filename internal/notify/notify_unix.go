//go:build !windows

package notify

import (
	"os/exec"
	"runtime"
	"strings"
)

// Show displays a desktop notification asynchronously.
func Show(message string) {
	go func() {
		if runtime.GOOS == "darwin" {
			escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(message)
			script := `display notification "` + escaped + `" with title "🎵 Radio Player"`
			_ = exec.Command("osascript", "-e", script).Run()
			return
		}
		_ = exec.Command(
			"notify-send",
			"--icon=audio-x-generic",
			"--expire-time=4000",
			"--",
			"🎵 Radio Player",
			message,
		).Run()
	}()
}
