package metadata

import (
	"strings"
	"testing"
)

func FuzzParseStreamTitle(f *testing.F) {
	f.Add("StreamTitle='Artist - Song';")
	f.Add("StreamTitle='test';StreamUrl='http://x';")
	f.Add("garbage")
	f.Fuzz(func(t *testing.T, raw string) {
		got := ParseStreamTitle(raw)
		if strings.ContainsAny(got, "\x1b\x07\r\n") {
			t.Fatalf("caratteri di controllo sopravvissuti: %q", got)
		}
	})
}
