package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/m3u"
)

// defaultPlaylistDirFn is replaced in tests.
var defaultPlaylistDirFn = config.GetConfigDir

// offerDefaultPlaylist is used when no M3U file was found: in an interactive
// session it offers to create a starter radio.m3u from the built-in list and
// returns its path ("" if declined or not possible).
func offerDefaultPlaylist(in io.Reader, out io.Writer) string {
	if !isTerminalFn() {
		return ""
	}
	cwd, _ := os.Getwd()
	dir := defaultPlaylistDirFn()
	path := filepath.Join(dir, "radio.m3u")

	_, _ = fmt.Fprintln(out, "❌ Nessun file M3U trovato")
	_, _ = fmt.Fprintf(out, "   Directory corrente: %s\n", cwd)
	if _, err := os.Stat(path); err == nil {
		// Present but not picked up (should not happen): just use it.
		return path
	}
	yes, ok := ask(bufio.NewReader(in), out,
		fmt.Sprintf("📻 Vuoi creare una playlist di esempio (radio.m3u) in %s ? [S/n] ", dir), true)
	if !ok || !yes {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		_, _ = fmt.Fprintf(out, "❌ Impossibile creare %s: %v\n", dir, err)
		return ""
	}
	if err := os.WriteFile(path, []byte(m3u.DefaultPlaylist()), 0o644); err != nil {
		_, _ = fmt.Fprintf(out, "❌ Impossibile scrivere %s: %v\n", path, err)
		return ""
	}
	_, _ = fmt.Fprintf(out, "✅ Creata %s\n\n", path)
	return path
}
