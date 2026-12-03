//go:build linux || freebsd

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/buzzqw/radioplayer/internal/tray"
)

const desktopFile = "radioplayer.desktop"

// Supported reports whether this platform has a menu we can add to.
func Supported() bool { return true }

func dataHome() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return x
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

func dataDirs() []string {
	dirs := []string{dataHome()}
	xdg := os.Getenv("XDG_DATA_DIRS")
	if xdg == "" {
		xdg = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(xdg, ":") {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// Path is where Create writes the entry.
func Path() string { return filepath.Join(dataHome(), "applications", desktopFile) }

// Exists reports whether a radioplayer menu entry is already installed
// (by us or by a distribution package).
func Exists() bool {
	for _, d := range dataDirs() {
		if _, err := os.Stat(filepath.Join(d, "applications", desktopFile)); err == nil {
			return true
		}
	}
	return false
}

// Remove deletes the menu entry and its icon. Missing files are not an error.
func Remove() error {
	iconPath := filepath.Join(dataHome(), "icons", "hicolor", "64x64", "apps", "radioplayer.png")
	for _, p := range []string{Path(), iconPath} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Create writes the .desktop entry (and its icon) pointing at exe.
func Create(exe string) error {
	iconPath := filepath.Join(dataHome(), "icons", "hicolor", "64x64", "apps", "radioplayer.png")
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(iconPath, tray.AppIconPNG(), 0o644); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(Path()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(Path(), []byte(desktopEntry(exe, iconPath)), 0o644)
}

func desktopEntry(exe, icon string) string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
GenericName=Radio da terminale
Comment=Lettore di stazioni radio M3U
Exec=%s --last
Icon=%s
Terminal=true
Categories=AudioVideo;Audio;Player;
Keywords=radio;stream;m3u;
`, DisplayName, quoteExec(exe), icon)
}

// quoteExec quotes a path for the Exec key (freedesktop spec).
func quoteExec(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`)
	return `"` + r.Replace(s) + `"`
}
