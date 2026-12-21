package logging

import (
	"net/url"
	"strings"
)

// RedactURL masks credentials, query strings and fragments before a URL is
// written to logs. Non-URL values (e.g. local file paths) are returned as-is.
func RedactURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		if strings.Contains(trimmed, "://") {
			return "<url non valida>"
		}
		return raw
	}
	if u.User != nil {
		u.User = url.User("***")
	}
	if u.RawQuery != "" {
		u.RawQuery = "redacted"
	}
	if u.Fragment != "" {
		u.Fragment = "redacted"
	}
	return u.String()
}
