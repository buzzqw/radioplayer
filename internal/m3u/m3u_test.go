package m3u

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buzzqw/radioplayer/internal/models"
)

func TestIsValidURL(t *testing.T) {
	if !IsValidURL("http://example.com/stream") {
		t.Fatal("expected valid http url")
	}
	if !IsValidURL("https://stream.example.com:8000/path") {
		t.Fatal("expected valid https url")
	}
	if IsValidURL("not-a-url") || IsValidURL("") {
		t.Fatal("expected invalid url")
	}
}

func TestParseStringWithCommaInAttrsAndTitle(t *testing.T) {
	content := `#EXTM3U
#EXTINF:-1 group-title="Rock, Pop" tvg-name="A, B",Radio, The Best
http://example.com/rock.mp3
#EXTGRP:Jazz
#EXTINF:-1,Jazz Radio
http://example.com/jazz.mp3
#EXTINF:-1,Invalid Station
not-a-valid-url
`
	stations := ParseString(content)
	if len(stations) != 2 {
		t.Fatalf("expected 2 stations, got %d", len(stations))
	}
	if stations[0].Name != "Radio, The Best" {
		t.Fatalf("unexpected station name: %q", stations[0].Name)
	}
	if stations[0].Group() != "Rock, Pop" {
		t.Fatalf("unexpected group: %q", stations[0].Group())
	}
	if stations[0].Metadata["tvg-name"] != "A, B" {
		t.Fatalf("unexpected tvg-name: %q", stations[0].Metadata["tvg-name"])
	}
	if stations[1].Group() != "Jazz" {
		t.Fatalf("expected EXTGRP Jazz, got %q", stations[1].Group())
	}
}

func TestParseFileBOMAndLatin1(t *testing.T) {
	dir := t.TempDir()
	bomFile := filepath.Join(dir, "bom.m3u")
	err := os.WriteFile(bomFile, []byte("\xEF\xBB\xBF#EXTM3U\n#EXTINF:-1,BOM Radio\nhttp://example.com/bom.mp3\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	stations, err := ParseFile(bomFile)
	if err != nil || len(stations) != 1 || stations[0].Name != "BOM Radio" {
		t.Fatalf("BOM parse failed: %v, %+v", err, stations)
	}

	latin1File := filepath.Join(dir, "latin1.m3u")
	// "Caffè" in ISO-8859-1 -> 0xE8
	raw := append([]byte("#EXTM3U\n#EXTINF:-1,Caff"), 0xE8)
	raw = append(raw, []byte("\nhttp://example.com/caffe.mp3\n")...)
	if err := os.WriteFile(latin1File, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	stations, err = ParseFile(latin1File)
	if err != nil || len(stations) != 1 || stations[0].Name != "Caffè" {
		t.Fatalf("Latin-1 parse failed: %v, %+v", err, stations)
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	in := []models.RadioStation{
		{
			Name: "Test Radio",
			URL:  "http://example.com/stream",
			Metadata: map[string]string{
				"group-title": "Pop",
				"tvg-logo":    "http://example.com/logo.png",
				"duration":    "-1",
			},
		},
	}
	out := Serialize(in)
	if !strings.Contains(out, `group-title="Pop"`) || !strings.Contains(out, `,Test Radio`) {
		t.Fatalf("unexpected serialized m3u:\n%s", out)
	}
	parsed := ParseString(out)
	if len(parsed) != 1 || parsed[0].Name != "Test Radio" || parsed[0].Group() != "Pop" {
		t.Fatalf("round-trip failed: %+v", parsed)
	}
}

func TestParseStringSanitizesControlChars(t *testing.T) {
	st := ParseString("#EXTM3U\n#EXTINF:-1 group-title=\"G\x1b[2J\",Nome\x1b]0;x\x07 Radio\nhttp://example.com/s\n")
	if len(st) != 1 {
		t.Fatalf("stations = %d", len(st))
	}
	if strings.ContainsAny(st[0].Name+st[0].Group(), "\x1b\x07") {
		t.Fatalf("control chars survived: %q %q", st[0].Name, st[0].Group())
	}
}

func TestSerializeStripsNewlinesFromURL(t *testing.T) {
	out := Serialize([]models.RadioStation{{Name: "x", URL: "http://a/b\n#EXTINF:-1,evil\nhttp://evil/"}})
	entries := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "#EXTINF") {
			entries++
		}
	}
	if entries != 1 || len(ParseString(out)) != 1 {
		t.Fatalf("playlist injection possible:\n%s", out)
	}
}

func TestDefaultPlaylistIsValid(t *testing.T) {
	st := ParseString(DefaultPlaylist())
	if len(st) < 5 {
		t.Fatalf("default playlist has only %d stations", len(st))
	}
	for _, s := range st {
		if !IsValidURL(s.URL) || s.Name == "" || s.Group() == "" {
			t.Fatalf("bad entry: %+v", s)
		}
	}
}
