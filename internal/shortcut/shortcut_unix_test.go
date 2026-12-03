//go:build linux || freebsd

package shortcut

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateWritesDesktopEntryAndIcon(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())

	if Exists() {
		t.Fatal("Exists true before Create")
	}
	if err := Create("/opt/radio player/radioplayer"); err != nil {
		t.Fatal(err)
	}
	if !Exists() {
		t.Fatal("Exists false after Create")
	}
	raw, err := os.ReadFile(filepath.Join(home, "applications", "radioplayer.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"[Desktop Entry]", "Terminal=true", `Exec="/opt/radio player/radioplayer" --last`,
		"Icon=" + filepath.Join(home, "icons", "hicolor", "64x64", "apps", "radioplayer.png"),
	} {
		if !strings.Contains(s, want) {
			t.Errorf("desktop file missing %q:\n%s", want, s)
		}
	}
	if st, err := os.Stat(filepath.Join(home, "icons", "hicolor", "64x64", "apps", "radioplayer.png")); err != nil || st.Size() == 0 {
		t.Fatalf("icon not written: %v", err)
	}
}

func TestExistsFindsSystemWideEntry(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	sys := t.TempDir()
	t.Setenv("XDG_DATA_DIRS", sys)
	if err := os.MkdirAll(filepath.Join(sys, "applications"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sys, "applications", "radioplayer.desktop"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Exists() {
		t.Fatal("system-wide entry not detected")
	}
}

func TestQuoteExec(t *testing.T) {
	got := quoteExec(`/a b/$x"y%z`)
	want := `"/a b/\$x\"y%%z"`
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestIsTemporaryBinary(t *testing.T) {
	if !IsTemporaryBinary("/tmp/go-build123/b001/exe/radioplayer") {
		t.Fatal("go run binary not detected")
	}
	if IsTemporaryBinary("/usr/local/bin/radioplayer") {
		t.Fatal("installed binary flagged as temporary")
	}
}

func TestRemoveDeletesEntry(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	if err := Remove(); err != nil {
		t.Fatalf("Remove on empty dir: %v", err)
	}
	if err := Create("/usr/bin/radioplayer"); err != nil {
		t.Fatal(err)
	}
	if err := Remove(); err != nil {
		t.Fatal(err)
	}
	if Exists() {
		t.Fatal("entry still present after Remove")
	}
}
