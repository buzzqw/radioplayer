package config

import (
	"path/filepath"
	"testing"
)

func TestSanitizeRejectsUnexpectedTypes(t *testing.T) {
	res := SanitizeConfig(map[string]any{
		"volume":         "not-a-number",
		"favorites":      "not-a-list",
		"auto_reconnect": false,
		"last_station":   123,
		"eq_preset_idx":  -5,
	})
	if res.Volume != 50 {
		t.Fatalf("expected volume 50, got %d", res.Volume)
	}
	if len(res.Favorites) != 0 {
		t.Fatalf("expected empty favorites, got %v", res.Favorites)
	}
	if res.AutoReconnect {
		t.Fatalf("expected auto_reconnect false")
	}
	if res.LastStation != nil {
		t.Fatalf("expected nil last_station, got %v", *res.LastStation)
	}
	if res.EqPresetIdx != 0 {
		t.Fatalf("expected eq_preset_idx 0, got %d", res.EqPresetIdx)
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "config.json")

	cfg := DefaultConfig()
	cfg.Volume = 73
	cfg.Favorites = []string{"http://a/1"}
	cfg.ShowSongPopups = false

	if err := SaveConfigTo(path, cfg); err != nil {
		t.Fatalf("SaveConfigTo failed: %v", err)
	}

	loaded := LoadConfigFrom(path)
	if loaded.Volume != 73 {
		t.Fatalf("expected volume 73, got %d", loaded.Volume)
	}
	if loaded.ShowSongPopups {
		t.Fatalf("expected show_song_popups false")
	}
	if len(loaded.Favorites) != 1 || loaded.Favorites[0] != "http://a/1" {
		t.Fatalf("unexpected favorites: %v", loaded.Favorites)
	}
}

func TestGetConfigDirForOS(t *testing.T) {
	win := getConfigDirForOS("windows", func(k string) string {
		if k == "APPDATA" {
			return "/tmp/appdata"
		}
		return ""
	})
	if filepath.ToSlash(win) != "/tmp/appdata/radioplayer" {
		t.Fatalf("unexpected windows config dir: %s", win)
	}

	lin := getConfigDirForOS("linux", func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return "/tmp/xdg"
		}
		return ""
	})
	if filepath.ToSlash(lin) != "/tmp/xdg/radioplayer" {
		t.Fatalf("unexpected linux config dir: %s", lin)
	}

	bsd := getConfigDirForOS("freebsd", func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return "/tmp/xdg-bsd"
		}
		return ""
	})
	if filepath.ToSlash(bsd) != "/tmp/xdg-bsd/radioplayer" {
		t.Fatalf("unexpected freebsd config dir: %s", bsd)
	}
}
