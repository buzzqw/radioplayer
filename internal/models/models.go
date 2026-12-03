package models

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

const (
	Author  = "Andres Zanzani <azanzani@gmail.com>"
	License = "GPL v3"
)

// Version is the application version. It is overridden at build time from
// the latest git tag (see the Makefile: -ldflags "-X .../models.Version=...").
var Version = "dev"

// RadioStation represents a radio station with extended M3U metadata.
type RadioStation struct {
	Name     string
	URL      string
	Metadata map[string]string
}

func (s RadioStation) String() string {
	return s.Name
}

// Group returns the station group-title or "Generale" if unset.
func (s RadioStation) Group() string {
	if s.Metadata != nil {
		if g, ok := s.Metadata["group-title"]; ok && g != "" {
			return g
		}
	}
	return "Generale"
}

// Logo returns the station tvg-logo URL if present.
func (s RadioStation) Logo() string {
	if s.Metadata != nil {
		return s.Metadata["tvg-logo"]
	}
	return ""
}

// StreamInfo holds metadata and technical info about the active stream.
type StreamInfo struct {
	Artist         string
	Song           string
	Title          string
	Bitrate        string
	AudioBitrate   string
	Codec          string
	BufferStatus   string
	CacheDuration  string
	StartTime      *time.Time
	SongStartTime  *time.Time
	PauseStartTime *time.Time
	TotalPauseTime time.Duration
}

// GetSongTime returns the formatted elapsed time of the current song ("MM:SS").
func (si StreamInfo) GetSongTime(isPlaying, isPaused bool) string {
	if si.SongStartTime == nil || !isPlaying {
		return "00:00"
	}

	var elapsed time.Duration
	if isPaused && si.PauseStartTime != nil {
		elapsed = si.PauseStartTime.Sub(*si.SongStartTime) - si.TotalPauseTime
	} else {
		elapsed = time.Since(*si.SongStartTime) - si.TotalPauseTime
	}

	if elapsed < 0 {
		elapsed = 0
	}
	totalSec := int(elapsed.Seconds())
	minutes := totalSec / 60
	seconds := totalSec % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// GetUptime returns the formatted playback uptime ("MM:SS" or "HH:MM:SS").
func (si StreamInfo) GetUptime(isPlaying, isPaused bool) string {
	if si.StartTime == nil || !isPlaying || isPaused {
		return "00:00"
	}

	elapsed := time.Since(*si.StartTime)
	if elapsed < 0 {
		elapsed = 0
	}
	totalSec := int(elapsed.Seconds())
	hours := totalSec / 3600
	minutes := (totalSec % 3600) / 60
	seconds := totalSec % 60
	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// PlayerState holds the full playback state.
type PlayerState struct {
	IsPlaying            bool
	IsPaused             bool
	IsMuted              bool
	Volume               int
	SelectedStationIndex int
	PlayingStationIndex  int
	StreamInfo           StreamInfo
	ShowSongPopups       bool
}

// NewPlayerState returns a PlayerState with default values.
func NewPlayerState() PlayerState {
	return PlayerState{
		Volume:              50,
		PlayingStationIndex: -1,
		ShowSongPopups:      true,
	}
}

// HistoryEntry represents one track played on a station.
type HistoryEntry struct {
	Artist    string `json:"artist"`
	Song      string `json:"song"`
	Station   string `json:"station"`
	Timestamp string `json:"timestamp"`
}

// SanitizeText makes untrusted text (ICY titles, station names, API data)
// safe to print in a terminal: control characters (including ESC, so no ANSI
// or OSC sequences), and bidi override characters, are removed; tabs and line
// breaks become spaces.
func SanitizeText(s string) string {
	if s == "" {
		return s
	}
	clean := true
	for _, r := range s {
		if unicode.IsControl(r) || isBidiControl(r) {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteByte(' ')
		case unicode.IsControl(r) || isBidiControl(r):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isBidiControl(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}
