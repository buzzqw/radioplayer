package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseStreamTitle(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"StreamTitle='Artist - Song';", "Artist - Song"},
		{"StreamTitle='Rock 'n' Roll - Live';StreamUrl='http://x';", "Rock 'n' Roll - Live"},
		{"StreamTitle='No Semicolon'", "No Semicolon"},
		{"Other='Value';", ""},
	}
	for _, tc := range cases {
		got := ParseStreamTitle(tc.in)
		if got != tc.want {
			t.Fatalf("ParseStreamTitle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHistoryAddExportLoad(t *testing.T) {
	h := NewHistory(2)
	h.Add("A1", "S1", "R1")
	h.Add("A2", "S2", "R2")
	h.Add("A3", "S3", "R3")

	last := h.GetLast(10)
	if len(last) != 2 || last[0].Song != "S2" || last[1].Song != "S3" {
		t.Fatalf("unexpected history: %+v", last)
	}

	path := filepath.Join(t.TempDir(), "history.json")
	if err := h.Export(path); err != nil {
		t.Fatal(err)
	}

	h2 := NewHistory(10)
	h2.Load(path)
	if got := h2.GetLast(10); len(got) != 2 || got[1].Artist != "A3" {
		t.Fatalf("loaded history mismatch: %+v", got)
	}
}

func TestParseStreamTitleStripsControlChars(t *testing.T) {
	got := ParseStreamTitle("StreamTitle='Artist - \x1b]0;pwned\x07Song\x1b[31m';")
	if strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("control characters survived: %q", got)
	}
}

func TestStreamOnceRejectsHugeMetaint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("icy-metaint", "2000000000")
		_, _ = w.Write([]byte("x"))
	}))
	defer srv.Close()
	m := NewMonitor(nil)
	if m.streamOnce(context.Background(), srv.URL) {
		t.Fatal("a 2 GB icy-metaint must be rejected, not allocated")
	}
}
