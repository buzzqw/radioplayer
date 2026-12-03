package m3u

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/buzzqw/radioplayer/internal/models"
	"golang.org/x/text/encoding/charmap"
)

var (
	commonAttrs   = []string{"tvg-id", "tvg-name", "tvg-logo", "group-title"}
	attrNameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	attrPairRegex = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	extinfRegex   = regexp.MustCompile(`^\s*(-?\d+)\s*(.*)$`)
	winDriveRegex = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	durationRegex = regexp.MustCompile(`^-?\d+$`)
)

// DiscoverM3UFiles finds *.m3u files in the given directories without duplicates.
func DiscoverM3UFiles(dirs ...string) []string {
	seen := make(map[string]struct{})
	var result []string

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var matches []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if strings.EqualFold(filepath.Ext(e.Name()), ".m3u") {
				matches = append(matches, filepath.Join(dir, e.Name()))
			}
		}
		sort.Strings(matches)
		for _, m := range matches {
			abs, err := filepath.Abs(m)
			if err != nil {
				abs = m
			}
			if realPath, err := filepath.EvalSymlinks(abs); err == nil {
				abs = realPath
			}
			if _, ok := seen[abs]; !ok {
				seen[abs] = struct{}{}
				result = append(result, m)
			}
		}
	}
	return result
}

// IsValidURL checks whether raw has both scheme and host.
func IsValidURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return u.Scheme != "" && u.Host != ""
}

// IsPlayableTarget accepts HTTP(S)/stream URLs as well as local/relative file paths.
func IsPlayableTarget(target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	if IsValidURL(target) {
		return true
	}
	for _, prefix := range []string{"./", "../", "/", "~"} {
		if strings.HasPrefix(target, prefix) {
			return true
		}
	}
	if winDriveRegex.MatchString(target) {
		return true
	}
	info, err := os.Stat(target)
	return err == nil && !info.IsDir()
}

// ParseFile reads and parses an M3U playlist file (UTF-8 with optional BOM, or Latin-1 fallback).
func ParseFile(path string) ([]models.RadioStation, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var content string
	if utf8.Valid(raw) {
		content = strings.TrimPrefix(string(raw), "\xEF\xBB\xBF")
	} else {
		decoded, err := charmap.ISO8859_1.NewDecoder().Bytes(raw)
		if err != nil {
			content = string(raw)
		} else {
			content = string(decoded)
		}
	}

	return ParseString(content), nil
}

// ParseString parses M3U content into a slice of RadioStation without splitting into a full lines slice.
func ParseString(content string) []models.RadioStation {
	var stations []models.RadioStation
	currentAttrs := make(map[string]string, 4)

	for len(content) > 0 {
		var rawLine string
		if idx := strings.IndexByte(content, '\n'); idx >= 0 {
			rawLine = content[:idx]
			content = content[idx+1:]
		} else {
			rawLine = content
			content = ""
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#EXTINF:") {
			duration, attrs, title, ok := parseExtinf(line)
			if ok {
				title = models.SanitizeText(title)
				for k, v := range attrs {
					attrs[k] = models.SanitizeText(v)
				}
				attrs["title"] = title
				attrs["duration"] = duration
				for k, v := range attrs {
					currentAttrs[k] = v
				}
			}
		} else if strings.HasPrefix(line, "#EXTGRP:") {
			group := strings.TrimSpace(models.SanitizeText(strings.TrimPrefix(line, "#EXTGRP:")))
			currentAttrs["group-title"] = group
		} else if !strings.HasPrefix(line, "#") {
			if IsPlayableTarget(line) {
				name := currentAttrs["title"]
				if name == "" {
					name = "Station " + strconv.Itoa(len(stations)+1)
				}
				meta := make(map[string]string, len(currentAttrs))
				for k, v := range currentAttrs {
					meta[k] = v
				}
				stations = append(stations, models.RadioStation{
					Name:     name,
					URL:      line,
					Metadata: meta,
				})
				clear(currentAttrs)
			}
		}
	}

	return stations
}

func parseExtinf(line string) (string, map[string]string, string, bool) {
	body := strings.TrimPrefix(line, "#EXTINF:")
	m := extinfRegex.FindStringSubmatch(body)
	if m == nil {
		return "", nil, "", false
	}

	duration := m[1]
	rest := m[2]

	inQuotes := false
	comma := -1
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '"':
			inQuotes = !inQuotes
		case ',':
			if !inQuotes {
				comma = i
			}
		}
		if comma >= 0 {
			break
		}
	}
	if comma < 0 {
		return "", nil, "", false
	}

	attrsStr := rest[:comma]
	title := strings.TrimSpace(rest[comma+1:])
	if title == "" {
		return "", nil, "", false
	}

	attrs := make(map[string]string)
	for _, match := range attrPairRegex.FindAllStringSubmatch(attrsStr, -1) {
		attrs[match[1]] = match[2]
	}

	return duration, attrs, title, true
}

// FormatExtinf formats an #EXTINF line preserving the station's attributes.
func FormatExtinf(station models.RadioStation) string {
	metadata := station.Metadata
	var keys []string
	seen := make(map[string]bool)

	for _, k := range commonAttrs {
		if metadata != nil && metadata[k] != "" {
			keys = append(keys, k)
			seen[k] = true
		}
	}

	var extra []string
	for k, v := range metadata {
		if seen[k] || k == "title" || k == "duration" || v == "" {
			continue
		}
		if attrNameRegex.MatchString(k) {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	keys = append(keys, extra...)

	var attrs []string
	for _, k := range keys {
		val := strings.ReplaceAll(metadata[k], `"`, `'`)
		val = strings.ReplaceAll(val, "\n", " ")
		val = strings.TrimSpace(val)
		if val != "" {
			attrs = append(attrs, k+`="`+val+`"`)
		}
	}

	duration := "-1"
	if metadata != nil {
		if d := strings.TrimSpace(metadata["duration"]); d != "" && durationRegex.MatchString(d) {
			duration = d
		}
	}

	suffix := ""
	if len(attrs) > 0 {
		suffix = " " + strings.Join(attrs, " ")
	}
	name := strings.ReplaceAll(station.Name, "\r", " ")
	name = strings.ReplaceAll(name, "\n", " ")
	name = strings.TrimSpace(name)
	return "#EXTINF:" + duration + suffix + "," + name
}

// Serialize formats stations as a complete M3U playlist string.
func Serialize(stations []models.RadioStation) string {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, st := range stations {
		b.WriteString(FormatExtinf(st))
		b.WriteByte('\n')
		b.WriteString(strings.NewReplacer("\r", "", "\n", "").Replace(st.URL))
		b.WriteByte('\n')
	}
	return b.String()
}
