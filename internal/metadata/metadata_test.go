package metadata

import (
	"path/filepath"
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
