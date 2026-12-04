package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Config represents persistent user preferences.
type Config struct {
	Volume         int      `json:"volume"`
	ShowSongPopups bool     `json:"show_song_popups"`
	LoggingEnabled bool     `json:"logging_enabled"`
	LastM3U        *string  `json:"last_m3u"`
	Favorites      []string `json:"favorites"`
	FavoritesOnly  bool     `json:"favorites_only"`
	GroupFilter    *string  `json:"group_filter"`
	LastStation    *string  `json:"last_station"`
	EqPresetIdx    int      `json:"eq_preset_idx"`
	AutoReconnect  bool     `json:"auto_reconnect"`
	Theme          string   `json:"theme"`
	// ShortcutPrompt is "" (ask at startup if no menu shortcut exists) or
	// "never" (the user declined for good).
	ShortcutPrompt string `json:"shortcut_prompt"`
	// CheckUpdates enables the automatic (once a day) check for a new release.
	CheckUpdates bool `json:"check_updates"`
	// LastUpdateCheck is the Unix time of the last successful check.
	LastUpdateCheck int64 `json:"last_update_check"`
	// SkippedVersion is a release the user asked not to be notified about.
	SkippedVersion string `json:"skipped_version"`
}

// ShortcutNever is the ShortcutPrompt value meaning "do not offer shortcuts again".
const ShortcutNever = "never"

// DefaultConfig returns a Config initialized with default values.
func DefaultConfig() Config {
	return Config{
		Volume:         50,
		ShowSongPopups: true,
		LoggingEnabled: false,
		LastM3U:        nil,
		Favorites:      []string{},
		FavoritesOnly:  false,
		GroupFilter:    nil,
		LastStation:    nil,
		EqPresetIdx:    0,
		AutoReconnect:  true,
		Theme:          "cyber",
		CheckUpdates:   true,
	}
}

// GetConfigDir returns the platform-specific configuration directory.
func GetConfigDir() string {
	return getConfigDirForOS(runtime.GOOS, os.Getenv)
}

func getConfigDirForOS(goos string, getenv func(string) string) string {
	home, _ := os.UserHomeDir()
	switch goos {
	case "windows":
		appdata := getenv("APPDATA")
		if appdata != "" {
			return filepath.Join(appdata, "radioplayer")
		}
		return filepath.Join(home, "AppData", "Roaming", "radioplayer")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "radioplayer")
	default:
		xdg := getenv("XDG_CONFIG_HOME")
		if xdg != "" {
			return filepath.Join(xdg, "radioplayer")
		}
		return filepath.Join(home, ".config", "radioplayer")
	}
}

// ConfigFilePath returns the path to config.json inside the config directory.
func ConfigFilePath() string {
	return filepath.Join(GetConfigDir(), "config.json")
}

func asBool(val any, def bool) bool {
	switch v := val.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off", "":
			return false
		default:
			return false
		}
	default:
		return def
	}
}

func asInt(val any, def int) int {
	switch v := val.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
		return def
	default:
		return def
	}
}

func asInt64(val any, def int64) int64 {
	switch v := val.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n
		}
		return def
	default:
		return def
	}
}

func asOptionalStr(val any) *string {
	if val == nil {
		return nil
	}
	if s, ok := val.(string); ok {
		return &s
	}
	return nil
}

// SanitizeConfig normalizes arbitrary JSON data into a valid Config.
func SanitizeConfig(raw map[string]any) Config {
	cfg := DefaultConfig()
	if raw == nil {
		return cfg
	}

	vol := asInt(raw["volume"], 50)
	if vol < 0 {
		vol = 0
	} else if vol > 100 {
		vol = 100
	}
	cfg.Volume = vol

	if v, ok := raw["show_song_popups"]; ok {
		cfg.ShowSongPopups = asBool(v, true)
	}
	if v, ok := raw["logging_enabled"]; ok {
		cfg.LoggingEnabled = asBool(v, false)
	}
	if v, ok := raw["auto_reconnect"]; ok {
		cfg.AutoReconnect = asBool(v, true)
	}
	if v, ok := raw["check_updates"]; ok {
		cfg.CheckUpdates = asBool(v, true)
	}
	if v, ok := raw["last_update_check"]; ok {
		cfg.LastUpdateCheck = asInt64(v, 0)
	}
	if s, ok := raw["skipped_version"].(string); ok {
		cfg.SkippedVersion = strings.TrimSpace(s)
	}
	if v, ok := raw["favorites_only"]; ok {
		cfg.FavoritesOnly = asBool(v, false)
	}
	cfg.LastM3U = asOptionalStr(raw["last_m3u"])
	cfg.GroupFilter = asOptionalStr(raw["group_filter"])
	cfg.LastStation = asOptionalStr(raw["last_station"])

	eq := asInt(raw["eq_preset_idx"], 0)
	if eq < 0 {
		eq = 0
	}
	cfg.EqPresetIdx = eq

	if s, ok := raw["shortcut_prompt"].(string); ok && s == ShortcutNever {
		cfg.ShortcutPrompt = ShortcutNever
	}

	if t, ok := raw["theme"].(string); ok {
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "cyber", "nord", "gruvbox", "emerald":
			cfg.Theme = strings.ToLower(strings.TrimSpace(t))
		}
	}

	if favs, ok := raw["favorites"].([]any); ok {
		out := make([]string, 0, len(favs))
		for _, item := range favs {
			if item == nil {
				continue
			}
			s := fmt.Sprint(item)
			if s != "" {
				out = append(out, s)
			}
		}
		cfg.Favorites = out
	}

	return cfg
}

// LoadConfig loads configuration from the default config path.
func LoadConfig() Config {
	return LoadConfigFrom(ConfigFilePath())
}

// LoadConfigFrom loads configuration from a specific JSON file path.
func LoadConfigFrom(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig()
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return DefaultConfig()
	}
	return SanitizeConfig(raw)
}

// SaveConfig writes configuration atomically to the default config path.
func SaveConfig(cfg Config) error {
	return SaveConfigTo(ConfigFilePath(), cfg)
}

// SaveConfigTo writes configuration atomically to the given file path.
func SaveConfigTo(path string, cfg Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if cfg.Favorites == nil {
		cfg.Favorites = []string{}
	}
	payload, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := tmp.Write(payload); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
