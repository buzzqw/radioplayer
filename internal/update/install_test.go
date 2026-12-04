package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAssetName(t *testing.T) {
	cases := []struct {
		goos, goarch, want string
		ok                 bool
	}{
		{"linux", "amd64", "radioplayer-linux-amd64", true},
		{"linux", "arm64", "radioplayer-linux-arm64", true},
		{"freebsd", "amd64", "radioplayer-freebsd-amd64", true},
		{"freebsd", "arm64", "radioplayer-freebsd-arm64", true},
		{"windows", "amd64", "radioplayer-windows-amd64.exe", true},
		{"windows", "arm64", "", false},
		{"darwin", "arm64", "", false},
	}
	for _, c := range cases {
		got, ok := AssetName(c.goos, c.goarch)
		if got != c.want || ok != c.ok {
			t.Errorf("AssetName(%q,%q) = %q,%v; want %q,%v", c.goos, c.goarch, got, ok, c.want, c.ok)
		}
	}
}

func TestReleaseAssetURL(t *testing.T) {
	r := Release{Assets: []Asset{{Name: "a", URL: "https://x/a"}, {Name: ChecksumsName, URL: "https://x/s"}}}
	if got := r.AssetURL("a"); got != "https://x/a" {
		t.Fatalf("got %q", got)
	}
	if got := r.AssetURL("missing"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func newReleaseServer(t *testing.T, payload []byte) (*httptest.Server, string, string) {
	t.Helper()
	sum := sha256.Sum256(payload)
	assetName := "radioplayer-linux-amd64"
	sumsBody := hex.EncodeToString(sum[:]) + "  " + assetName + "\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asset":
			_, _ = w.Write(payload)
		case "/SHA256SUMS":
			_, _ = w.Write([]byte(sumsBody))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, srv.URL + "/asset", srv.URL + "/SHA256SUMS"
}

func TestInstallReplacesBinary(t *testing.T) {
	payload := []byte("nuovo binario")
	srv, assetURL, sumsURL := newReleaseServer(t, payload)
	_ = srv
	dir := t.TempDir()
	target := filepath.Join(dir, "radioplayer")
	if err := os.WriteFile(target, []byte("vecchio"), 0o755); err != nil {
		t.Fatal(err)
	}

	var lastDone, lastTotal int64
	err := Install(context.Background(), assetURL, sumsURL, "radioplayer-linux-amd64", target, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("contenuto = %q", got)
	}
	if lastDone != int64(len(payload)) || lastTotal != int64(len(payload)) {
		t.Fatalf("progress = %d/%d", lastDone, lastTotal)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o755 {
			t.Fatalf("permessi = %o", info.Mode().Perm())
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".radioplayer-update-") {
			t.Fatalf("file temporaneo rimasto: %s", e.Name())
		}
	}
}

func TestInstallRejectsBadChecksum(t *testing.T) {
	payload := []byte("binario")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/asset" {
			_, _ = w.Write(payload)
			return
		}
		_, _ = w.Write([]byte(strings.Repeat("0", 64) + "  radioplayer-linux-amd64\n"))
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "radioplayer")
	if err := os.WriteFile(target, []byte("originale"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Install(context.Background(), srv.URL+"/asset", srv.URL+"/SHA256SUMS", "radioplayer-linux-amd64", target, nil)
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("atteso errore checksum, got %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "originale" {
		t.Fatalf("il binario non doveva cambiare: %q", got)
	}
}

func TestInstallMissingAsset(t *testing.T) {
	target := filepath.Join(t.TempDir(), "radioplayer")
	if err := Install(context.Background(), "", "https://x/SHA256SUMS", "x", target, nil); err == nil {
		t.Fatal("expected error for missing asset")
	}
	if err := Install(context.Background(), "https://x/a", "", "x", target, nil); err == nil {
		t.Fatal("expected error for missing checksums")
	}
}

func TestFetchChecksumAcceptsBinaryMarker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 64) + " *radioplayer-windows-amd64.exe\n"))
	}))
	defer srv.Close()
	got, err := fetchChecksum(context.Background(), srv.URL, "radioplayer-windows-amd64.exe")
	if err != nil || got != strings.Repeat("a", 64) {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestFetchChecksumMissingName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 64) + "  altro\n"))
	}))
	defer srv.Close()
	if _, err := fetchChecksum(context.Background(), srv.URL, "radioplayer-linux-amd64"); err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestOpenURLRejectsSchemes(t *testing.T) {
	for _, u := range []string{"file:///etc/passwd", "javascript:alert(1)", ""} {
		if err := OpenURL(u); err == nil {
			t.Errorf("OpenURL(%q) doveva fallire", u)
		}
	}
}
