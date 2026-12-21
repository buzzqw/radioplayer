package logging

import "testing"

func TestRedactURL(t *testing.T) {
	cases := map[string]string{
		"https://user:pass@example.com:8000/stream?token=abc#frag": "https://%2A%2A%2A@example.com:8000/stream?redacted#redacted",
		"http://example.com/live":                                  "http://example.com/live",
		"/tmp/local.m3u":                                           "/tmp/local.m3u",
		"not a url":                                                "not a url",
		"https://":                                                 "<url non valida>",
	}
	for in, want := range cases {
		if got := RedactURL(in); got != want {
			t.Errorf("RedactURL(%q) = %q, want %q", in, got, want)
		}
	}
}
