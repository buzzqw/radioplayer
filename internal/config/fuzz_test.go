package config

import (
	"encoding/json"
	"testing"
)

func FuzzSanitizeConfig(f *testing.F) {
	f.Add([]byte(`{"volume":50,"theme":"contrast","favorites":["http://a"]}`))
	f.Add([]byte(`not json`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return
		}
		cfg := SanitizeConfig(data)
		if cfg.Volume < 0 || cfg.Volume > 100 {
			t.Fatalf("volume fuori range: %d", cfg.Volume)
		}
		if cfg.Theme == "" {
			t.Fatal("tema vuoto")
		}
	})
}
