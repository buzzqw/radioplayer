package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/buzzqw/radioplayer/internal/config"
)

type scFake struct {
	cfg      config.Config
	exists   bool
	supp     bool
	created  int
	saved    []config.Config
	createEr error
	exe      string
}

func stubShortcut(t *testing.T, f *scFake) {
	t.Helper()
	oa, ob, oc, od, oe, of, og := loadConfigFn, saveConfigFn, shortcutSupportedFn, shortcutExistsFn, shortcutCreateFn, shortcutPathFn, exePathFn
	t.Cleanup(func() {
		loadConfigFn, saveConfigFn, shortcutSupportedFn, shortcutExistsFn, shortcutCreateFn, shortcutPathFn, exePathFn = oa, ob, oc, od, oe, of, og
	})
	loadConfigFn = func() config.Config { return f.cfg }
	saveConfigFn = func(c config.Config) error { f.saved = append(f.saved, c); f.cfg = c; return nil }
	shortcutSupportedFn = func() bool { return f.supp }
	shortcutExistsFn = func() bool { return f.exists }
	shortcutCreateFn = func(string) error { f.created++; return f.createEr }
	shortcutPathFn = func() string { return "/menu/radioplayer.desktop" }
	exePathFn = func() (string, error) { return f.exe, nil }
}

func newFake() *scFake { return &scFake{supp: true, exe: "/usr/local/bin/radioplayer"} }

func run1(f *scFake, interactive bool, input string) string {
	var out bytes.Buffer
	ensureShortcut(interactive, strings.NewReader(input), &out)
	return out.String()
}

func TestShortcutAcceptCreates(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	out := run1(f, true, "s\n")
	if f.created != 1 || len(f.saved) != 0 || !strings.Contains(out, "Collegamento creato") {
		t.Fatalf("created=%d saved=%d out=%q", f.created, len(f.saved), out)
	}
}

func TestShortcutEnterMeansYes(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	run1(f, true, "\n")
	if f.created != 1 {
		t.Fatal("Enter should accept the default (yes)")
	}
}

func TestShortcutAlreadyExistsNoPrompt(t *testing.T) {
	f := newFake()
	f.exists = true
	stubShortcut(t, f)
	if out := run1(f, true, "s\n"); out != "" || f.created != 0 {
		t.Fatalf("must stay silent: %q", out)
	}
}

func TestShortcutDeclineThenAskAgainKeepsAsking(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	run1(f, true, "n\ns\n")
	if f.created != 0 || len(f.saved) != 0 {
		t.Fatalf("created=%d saved=%d", f.created, len(f.saved))
	}
	// next start: asked again
	out := run1(f, true, "n\nn\n")
	if !strings.Contains(out, "Creare un collegamento") {
		t.Fatalf("not asked again: %q", out)
	}
}

func TestShortcutDeclineTwiceNeverAsksAgain(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	run1(f, true, "n\nn\n")
	if len(f.saved) != 1 || f.saved[0].ShortcutPrompt != config.ShortcutNever {
		t.Fatalf("saved = %+v", f.saved)
	}
	if out := run1(f, true, "s\n"); out != "" || f.created != 0 {
		t.Fatalf("asked after opt-out: %q", out)
	}
}

func TestShortcutEnterOnReaskMeansNever(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	run1(f, true, "n\n\n")
	if len(f.saved) != 1 || f.saved[0].ShortcutPrompt != config.ShortcutNever {
		t.Fatalf("default of re-ask must be no: %+v", f.saved)
	}
}

func TestShortcutEOFChangesNothing(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	run1(f, true, "")
	if f.created != 0 || len(f.saved) != 0 {
		t.Fatal("EOF must not create or opt out")
	}
	run1(f, true, "n\n")
	if len(f.saved) != 0 {
		t.Fatal("EOF on the re-ask must not opt out")
	}
}

func TestShortcutSkippedWhenNotInteractiveUnsupportedOrTemp(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	if run1(f, false, "s\n") != "" {
		t.Fatal("prompted without a terminal")
	}
	f.supp = false
	if run1(f, true, "s\n") != "" {
		t.Fatal("prompted on unsupported platform")
	}
	f.supp = true
	f.exe = "/tmp/go-build42/b001/exe/radioplayer"
	if run1(f, true, "s\n") != "" {
		t.Fatal("prompted for a temporary binary")
	}
}

func TestShortcutCreateErrorIsReportedAndNotFinal(t *testing.T) {
	f := newFake()
	f.createEr = errors.New("permesso negato")
	stubShortcut(t, f)
	out := run1(f, true, "s\n")
	if !strings.Contains(out, "permesso negato") || len(f.saved) != 0 {
		t.Fatalf("out=%q saved=%d", out, len(f.saved))
	}
}

func TestInstallShortcutFlag(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	var out bytes.Buffer
	if code := run([]string{"--install-shortcut"}, strings.NewReader(""), &out); code != 0 || f.created != 1 {
		t.Fatalf("code=%d created=%d out=%q", code, f.created, out.String())
	}
}

func TestRemoveShortcutFlag(t *testing.T) {
	f := newFake()
	stubShortcut(t, f)
	removed := 0
	old := shortcutRemoveFn
	t.Cleanup(func() { shortcutRemoveFn = old })
	shortcutRemoveFn = func() error { removed++; return nil }
	var out bytes.Buffer
	if code := run([]string{"--remove-shortcut"}, strings.NewReader(""), &out); code != 0 || removed != 1 {
		t.Fatalf("code=%d removed=%d out=%q", code, removed, out.String())
	}
}
