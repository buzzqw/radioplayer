package models

import "testing"

func TestSanitizeText(t *testing.T) {
	cases := map[string]string{
		"":                    "",
		"Radio Deejay":        "Radio Deejay",
		"Città – è già":       "Città – è già",
		"a\x1b[31mred\x1b[0m": "a[31mred[0m",
		"x\x1b]0;pwned\x07y":  "x]0;pwnedy",
		"line1\nline2\tz":     "line1 line2 z",
		"c1\u009bctl":         "c1ctl",
		"ab\u202ecd":          "abcd",
	}
	for in, want := range cases {
		if got := SanitizeText(in); got != want {
			t.Errorf("SanitizeText(%q) = %q, want %q", in, got, want)
		}
	}
}
