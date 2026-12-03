package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buzzqw/radioplayer/internal/m3u"
)

func stubPlaylist(t *testing.T, tty bool) string {
	t.Helper()
	dir := t.TempDir()
	oldDir, oldTTY := defaultPlaylistDirFn, isTerminalFn
	t.Cleanup(func() { defaultPlaylistDirFn, isTerminalFn = oldDir, oldTTY })
	defaultPlaylistDirFn = func() string { return dir }
	isTerminalFn = func() bool { return tty }
	return dir
}

func TestOfferDefaultPlaylistCreates(t *testing.T) {
	dir := stubPlaylist(t, true)
	for _, ans := range []string{"\n", "s\n"} {
		os.Remove(filepath.Join(dir, "radio.m3u"))
		var out bytes.Buffer
		path := offerDefaultPlaylist(strings.NewReader(ans), &out)
		if path != filepath.Join(dir, "radio.m3u") {
			t.Fatalf("answer %q: path = %q out=%q", ans, path, out.String())
		}
		st, err := m3u.ParseFile(path)
		if err != nil || len(st) < 5 {
			t.Fatalf("created playlist unusable: %v (%d stations)", err, len(st))
		}
	}
}

func TestOfferDefaultPlaylistDeclinedOrNoInput(t *testing.T) {
	dir := stubPlaylist(t, true)
	var out bytes.Buffer
	if p := offerDefaultPlaylist(strings.NewReader("n\n"), &out); p != "" {
		t.Fatalf("declined but got %q", p)
	}
	if p := offerDefaultPlaylist(strings.NewReader(""), &out); p != "" {
		t.Fatalf("EOF must not create a file, got %q", p)
	}
	if _, err := os.Stat(filepath.Join(dir, "radio.m3u")); err == nil {
		t.Fatal("file created without consent")
	}
}

func TestOfferDefaultPlaylistNeverWithoutTerminal(t *testing.T) {
	dir := stubPlaylist(t, false)
	var out bytes.Buffer
	if p := offerDefaultPlaylist(strings.NewReader("s\n"), &out); p != "" || out.Len() != 0 {
		t.Fatalf("non-interactive must stay silent: %q %q", p, out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "radio.m3u")); err == nil {
		t.Fatal("file created without a terminal")
	}
}
