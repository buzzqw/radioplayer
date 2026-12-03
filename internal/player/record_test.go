package player

import (
	"slices"
	"testing"
)

func TestFFmpegRecordArgs(t *testing.T) {
	a := ffmpegRecordArgs("https://x.example/stream", "out.mp3")
	i := slices.Index(a, "-protocol_whitelist")
	if i < 0 || a[i+1] != "http,https,tcp,tls,crypto" {
		t.Fatalf("whitelist missing for https: %v", a)
	}
	if j := slices.Index(a, "-i"); j < i || a[j+1] != "https://x.example/stream" {
		t.Fatalf("-i must follow the whitelist: %v", a)
	}
	if b := ffmpegRecordArgs("rtmp://x/y", "o.mka"); slices.Contains(b, "-protocol_whitelist") {
		t.Fatalf("non-http source must not get an http-only whitelist: %v", b)
	}
}
