package m3u

import _ "embed"

//go:embed default.m3u
var defaultPlaylist string

// DefaultPlaylist returns the built-in starter playlist (verified streams),
// offered to the user when no M3U file can be found.
func DefaultPlaylist() string { return defaultPlaylist }
