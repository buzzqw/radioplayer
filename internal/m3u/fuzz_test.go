package m3u

import "testing"

func FuzzParseString(f *testing.F) {
	f.Add("#EXTM3U\n#EXTINF:-1 group-title=\"Rock\",Radio Test\nhttp://example.com/live\n")
	f.Add("#EXTINF:bad\n#EXTGRP:Jazz\nnot-a-url\n")
	f.Fuzz(func(t *testing.T, content string) {
		stations := ParseString(content)
		encoded := Serialize(stations)
		_ = ParseString(encoded)
	})
}
