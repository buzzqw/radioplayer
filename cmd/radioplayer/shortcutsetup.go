package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/shortcut"
)

// Hooks replaced in tests.
var (
	saveConfigFn        = config.SaveConfig
	shortcutSupportedFn = shortcut.Supported
	shortcutExistsFn    = shortcut.Exists
	shortcutCreateFn    = shortcut.Create
	shortcutPathFn      = shortcut.Path
	shortcutRemoveFn    = shortcut.Remove
	exePathFn           = shortcut.ExePath
)

// ask prints prompt and reads a yes/no answer. An empty line gives def.
// ok is false when no answer could be read (EOF), so callers never act on
// an answer the user did not give.
func ask(r *bufio.Reader, out io.Writer, prompt string, def bool) (yes, ok bool) {
	_, _ = fmt.Fprint(out, prompt)
	line, err := r.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		_, _ = fmt.Fprintln(out)
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return def, true
	case "s", "si", "sì", "y", "yes":
		return true, true
	default:
		return false, true
	}
}

func createShortcut(out io.Writer) bool {
	exe, err := exePathFn()
	if err != nil {
		_, _ = fmt.Fprintf(out, "❌ Impossibile determinare il percorso del programma: %v\n", err)
		return false
	}
	if err := shortcutCreateFn(exe); err != nil {
		_, _ = fmt.Fprintf(out, "❌ Collegamento non creato: %v\n", err)
		return false
	}
	_, _ = fmt.Fprintf(out, "✅ Collegamento creato: %s\n", shortcutPathFn())
	return true
}

// ensureShortcut offers to add a menu entry on startup.
//
//   - Nothing is asked if an entry already exists or the user opted out.
//   - If the user declines, they are asked whether to be asked again next
//     start; answering no stores "never" and the offer is not repeated.
func ensureShortcut(interactive bool, in io.Reader, out io.Writer) {
	if !interactive || !shortcutSupportedFn() {
		return
	}
	cfg := loadConfigFn()
	if cfg.ShortcutPrompt == config.ShortcutNever || shortcutExistsFn() {
		return
	}
	if exe, err := exePathFn(); err != nil || shortcut.IsTemporaryBinary(exe) {
		return
	}

	r := bufio.NewReader(in)
	yes, ok := ask(r, out, "🔗 Creare un collegamento nel menu delle applicazioni / menu Start? [S/n] ", true)
	if !ok {
		return
	}
	if yes {
		createShortcut(out)
		_, _ = fmt.Fprintln(out)
		return
	}

	again, ok := ask(r, out, "   Vuoi che te lo richieda al prossimo avvio? [s/N] ", false)
	if !ok {
		return
	}
	if !again {
		cfg.ShortcutPrompt = config.ShortcutNever
		if err := saveConfigFn(cfg); err != nil {
			_, _ = fmt.Fprintf(out, "⚠️  Impossibile salvare la scelta: %v\n", err)
		} else {
			_, _ = fmt.Fprintln(out, "   Va bene, non lo chiederò più (usa --install-shortcut per crearlo quando vuoi).")
		}
	}
	_, _ = fmt.Fprintln(out)
}
