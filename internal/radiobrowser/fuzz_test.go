package radiobrowser

import (
	"strings"
	"testing"
)

func FuzzParseSmartQuery(f *testing.F) {
	f.Add("italia anni 60 rock")
	f.Add("#jazz @Italy")
	f.Add("")
	f.Fuzz(func(t *testing.T, raw string) {
		pq := ParseSmartQuery(raw)
		_, _ = pq.MatchStationText(strings.ToLower(raw))
	})
}
