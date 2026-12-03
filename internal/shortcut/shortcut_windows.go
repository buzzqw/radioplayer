//go:build windows

package shortcut

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/tray"
)

// Supported reports whether this platform has a menu we can add to.
func Supported() bool { return true }

// Path is where Create writes the Start Menu shortcut.
func Path() string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		home, _ := os.UserHomeDir()
		appdata = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", DisplayName+".lnk")
}

// Exists reports whether the Start Menu shortcut is already there.
func Exists() bool {
	_, err := os.Stat(Path())
	return err == nil
}

// The shortcut is made through the WScript.Shell COM object. All values are
// passed in environment variables so no quoting of paths is needed.
const lnkScript = `$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:RP_LNK);` +
	`$s.TargetPath = $env:RP_EXE;` +
	`$s.Arguments = '--last';` +
	`$s.WorkingDirectory = $env:RP_DIR;` +
	`$s.IconLocation = $env:RP_ICO;` +
	`$s.Description = 'Lettore di stazioni radio M3U';` +
	`$s.Save()`

// Remove deletes the Start Menu shortcut. A missing file is not an error.
func Remove() error {
	if err := os.Remove(Path()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Create writes the Start Menu shortcut pointing at exe.
func Create(exe string) error {
	ico := filepath.Join(config.GetConfigDir(), "radioplayer.ico")
	if err := os.MkdirAll(filepath.Dir(ico), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(ico, tray.AppIconICO(), 0o644); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(Path()), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", lnkScript)
	cmd.Env = append(os.Environ(),
		"RP_LNK="+Path(), "RP_EXE="+exe, "RP_DIR="+filepath.Dir(exe), "RP_ICO="+ico)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("creazione collegamento fallita: %v: %s", err, out)
	}
	return nil
}
