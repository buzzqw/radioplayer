package player

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// M3UEditorCommand returns the command that opens the active M3U playlist in
// the user's default editor. The caller is responsible for waiting for the
// command to exit and then reloading the playlist.
func (p *RadioPlayer) M3UEditorCommand() (*exec.Cmd, error) {
	p.mu.RLock()
	path := p.M3UFilePath
	p.mu.RUnlock()
	if path == "" {
		return nil, fmt.Errorf("nessun file M3U caricato")
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("file M3U non accessibile: %w", err)
	}
	return m3uEditorCommand(path), nil
}

// ReloadCurrentM3U re-reads the active M3U file, updating the available
// stations list (and therefore the duplicate checks shown in Browse).
func (p *RadioPlayer) ReloadCurrentM3U() bool {
	p.mu.RLock()
	path := p.M3UFilePath
	p.mu.RUnlock()
	if path == "" {
		p.ShowTempMessage("❌ Nessun file M3U caricato")
		return false
	}
	if !p.LoadM3U(path) {
		p.ShowTempMessage("❌ Impossibile ricaricare il file M3U")
		return false
	}
	p.ShowTempMessage("📋 Playlist M3U ricaricata")
	return true
}

// m3uEditorCommand picks the configured $VISUAL/$EDITOR command, falling back
// to the platform's default text editor.
func m3uEditorCommand(path string) *exec.Cmd {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor != "" {
		if runtime.GOOS == "windows" {
			parts := strings.Fields(editor)
			if len(parts) > 0 {
				return exec.Command(parts[0], append(parts[1:], path)...)
			}
		} else {
			return exec.Command("sh", "-c", `exec `+editor+` "$@"`, "sh", path)
		}
	}

	switch runtime.GOOS {
	case "windows":
		return exec.Command("notepad.exe", path)
	case "darwin":
		return exec.Command("open", "-W", "-t", path)
	default:
		for _, candidate := range []string{"sensible-editor", "nano", "vim", "vi"} {
			if _, err := exec.LookPath(candidate); err == nil {
				return exec.Command(candidate, path)
			}
		}
		return exec.Command("vi", path)
	}
}
