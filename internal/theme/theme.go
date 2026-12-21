// Package theme defines the canonical list of color themes shared by the
// configuration loader, the player and the terminal UI.
package theme

import "strings"

// Default is the theme used when none is configured.
const Default = "cyber"

// Order is the cycle order used by the T key. Keep this list as the single
// source of truth for theme names.
var Order = []string{"cyber", "nord", "gruvbox", "emerald", "contrast"}

// Normalize returns the canonical theme name or "" when unknown.
func Normalize(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, t := range Order {
		if t == name {
			return t
		}
	}
	return ""
}

// Valid reports whether name is a known theme.
func Valid(name string) bool { return Normalize(name) != "" }
