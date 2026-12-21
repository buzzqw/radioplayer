package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestInstallRejectsOversizedAsset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/asset" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", strconv.FormatInt(maxAssetBytes+1, 10))
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "radioplayer")
	if err := os.WriteFile(target, []byte("originale"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Install(context.Background(), srv.URL+"/asset", srv.URL+"/SHA256SUMS", "radioplayer-linux-amd64", target, nil)
	if err == nil || !strings.Contains(err.Error(), "troppo grande") {
		t.Fatalf("atteso errore dimensione, got %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "originale" {
		t.Fatalf("il binario non doveva cambiare: %q", got)
	}
}
