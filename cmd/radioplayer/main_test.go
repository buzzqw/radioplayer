package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buzzqw/radioplayer/internal/config"
)

func TestVersionAndHelp(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &out)
	if code != 0 || !strings.Contains(out.String(), "Radio Player M3U v") {
		t.Fatalf("unexpected version output: code=%d out=%q", code, out.String())
	}

	out.Reset()
	code = run([]string{"--help"}, strings.NewReader(""), &out)
	if code != 0 || !strings.Contains(out.String(), "--no-tray") {
		t.Fatalf("unexpected help output: code=%d out=%q", code, out.String())
	}
}

func TestListStations(t *testing.T) {
	dir := t.TempDir()
	playlist := filepath.Join(dir, "stations.m3u")
	err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n"+
			`#EXTINF:-1 group-title="Italia",Radio Uno`+"\nhttp://a/1\n"+
			`#EXTINF:-1 group-title="UK",Radio Two`+"\nhttp://a/2\n",
	), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	code := run([]string{"--list", playlist}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}
	s := out.String()
	if !strings.Contains(s, "Radio Uno") || !strings.Contains(s, "Radio Two") || !strings.Contains(s, "2 stazioni") {
		t.Fatalf("unexpected list output:\n%s", s)
	}
}

func TestResolveM3ULastAndChoice(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "radio.m3u")
	second := filepath.Join(dir, "stations.m3u")
	_ = os.WriteFile(first, []byte("#EXTM3U\n"), 0o644)
	_ = os.WriteFile(second, []byte("#EXTM3U\n"), 0o644)

	origFind := findM3UFilesFn
	origCfg := loadConfigFn
	t.Cleanup(func() {
		findM3UFilesFn = origFind
		loadConfigFn = origCfg
	})

	findM3UFilesFn = func() []string { return []string{first, second} }
	loadConfigFn = func() config.Config {
		c := config.DefaultConfig()
		c.LastM3U = &second
		return c
	}

	var out bytes.Buffer
	got := resolveM3UFile("", false, false, strings.NewReader("1\n"), &out)
	if got != first {
		t.Fatalf("expected %s, got %s", first, got)
	}

	out.Reset()
	got = resolveM3UFile("", false, true, strings.NewReader(""), &out)
	if got != second {
		t.Fatalf("expected --last to return %s, got %s", second, got)
	}
}
