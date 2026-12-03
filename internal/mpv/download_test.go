package mpv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func serveFile(t *testing.T, path string) (url, sum string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(data)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, hex.EncodeToString(h[:])
}

func TestDownloadExtractsMPV(t *testing.T) {
	url, sum := serveFile(t, "testdata/fake-mpv.7z")
	dest := t.TempDir()
	var last int64
	if err := Download(context.Background(), url, sum, dest, func(done, _ int64) { last = done }); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "mpv.exe"))
	if err != nil || string(got) != "fake-mpv-binary" {
		t.Fatalf("mpv.exe = %q, err %v", got, err)
	}
	if last == 0 {
		t.Fatal("progress never reported")
	}
	entries, _ := os.ReadDir(dest)
	if len(entries) != 1 {
		t.Fatalf("leftover files in dest: %v", entries)
	}
}

func TestDownloadRejectsBadChecksum(t *testing.T) {
	url, _ := serveFile(t, "testdata/fake-mpv.7z")
	dest := t.TempDir()
	err := Download(context.Background(), url, "deadbeef", dest, nil)
	if err == nil {
		t.Fatal("expected checksum error")
	}
	if entries, _ := os.ReadDir(dest); len(entries) != 0 {
		t.Fatalf("files left after failed download: %v", entries)
	}
}

func TestDownloadHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if err := Download(context.Background(), srv.URL, "x", t.TempDir(), nil); err == nil {
		t.Fatal("expected HTTP error")
	}
}

func TestDownloadConstantsMatchMakefile(t *testing.T) {
	mk, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"MPV_WIN_TAG":    WindowsTag,
		"MPV_WIN_FILE":   WindowsFile,
		"MPV_WIN_SHA256": WindowsSHA256,
	} {
		m := regexp.MustCompile(`(?m)^` + name + `\s*:=\s*(\S+)`).FindSubmatch(mk)
		if m == nil || string(m[1]) != want {
			t.Errorf("%s in Makefile = %q, want %q", name, m, want)
		}
	}
}
