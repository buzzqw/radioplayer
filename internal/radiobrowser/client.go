package radiobrowser

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/m3u"
	"github.com/buzzqw/radioplayer/internal/models"
)

var baseURLs = []string{
	"https://all.api.radio-browser.info/json",
	"https://de1.api.radio-browser.info/json",
	"https://at1.api.radio-browser.info/json",
	"https://fi1.api.radio-browser.info/json",
	"https://nl1.api.radio-browser.info/json",
}

// maxResponseBytes caps an API response so a hostile or broken server cannot exhaust memory.
const maxResponseBytes = 16 << 20

var userAgent = "RadioPlayerM3U/" + models.Version

type cacheKey struct {
	query  string
	limit  int
	offset int
}

type rbStation struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	URLResolved string `json:"url_resolved"`
	Country     string `json:"country"`
	Favicon     string `json:"favicon"`
	StationUUID string `json:"stationuuid"`
	Votes       int    `json:"votes"`
	Bitrate     int    `json:"bitrate"`
	Codec       string `json:"codec"`
	Tags        string `json:"tags"`
}

// API is a client for RadioBrowser.info with mirror failover, caching, and optional TLS fallback.
type API struct {
	StrictTLS   bool
	tlsInsecure bool

	mu           sync.Mutex
	lastError    string
	workingBase  string
	insecureBase string
	cache        map[cacheKey][]models.RadioStation
	cacheOrder   []cacheKey

	secureClient   *http.Client
	insecureClient *http.Client
}

// NewAPI creates a RadioBrowser API client.
func NewAPI(strictTLS bool) *API {
	dialer := &net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}
	return &API{
		StrictTLS: strictTLS,
		cache:     make(map[cacheKey][]models.RadioStation),
		secureClient: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DialContext:         dialer.DialContext,
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     30 * time.Second,
			},
		},
		insecureClient: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DialContext:         dialer.DialContext,
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     30 * time.Second,
				TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

// LastError returns the last network/API error message.
func (a *API) LastError() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastError
}

func (a *API) setError(msg string) {
	a.mu.Lock()
	a.lastError = msg
	a.mu.Unlock()
}

func isTLSError(err error) bool {
	if err == nil {
		return false
	}
	var unknownAuth x509.UnknownAuthorityError
	var certInvalid x509.CertificateInvalidError
	var hostErr x509.HostnameError
	if errors.As(err, &unknownAuth) || errors.As(err, &certInvalid) || errors.As(err, &hostErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "x509:") || strings.Contains(msg, "tls:")
}

func (a *API) getJSON(path string, params url.Values) ([]rbStation, bool) {
	return a.getJSONCtx(context.Background(), path, params)
}

func (a *API) getJSONCtx(ctx context.Context, path string, params url.Values) ([]rbStation, bool) {
	a.mu.Lock()
	wb := a.workingBase
	ib := a.insecureBase
	a.mu.Unlock()

	bases := make([]string, 0, len(baseURLs))
	if wb != "" {
		bases = append(bases, wb)
	}
	for _, b := range baseURLs {
		if b != wb {
			bases = append(bases, b)
		}
	}

	for _, base := range bases {
		if ctx.Err() != nil {
			return nil, false
		}
		fullURL := base + path + "?" + params.Encode()
		verify := base != ib

		for {
			if ctx.Err() != nil {
				return nil, false
			}
			client := a.secureClient
			if !verify {
				client = a.insecureClient
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
			if err != nil {
				a.setError(fmt.Sprintf("Errore di rete: %v", err))
				break
			}
			req.Header.Set("User-Agent", userAgent)

			resp, err := client.Do(req)
			if err != nil {
				if ctx.Err() != nil {
					return nil, false
				}
				if isTLSError(err) {
					if verify && !a.StrictTLS {
						logging.Default().Warn(
							"RadioBrowser: certificato TLS non valido su %s, riprovo senza verifica (usare --strict-tls per impedirlo)",
							base,
						)
						a.mu.Lock()
						a.tlsInsecure = true
						a.mu.Unlock()
						verify = false
						continue
					}
					msg := fmt.Sprintf("Errore TLS: %v", err)
					if a.StrictTLS {
						msg += " (disattiva --strict-tls per il fallback)"
					}
					a.setError(msg)
					logging.Default().Warn("RadioBrowser: %s — %v", base, err)
					break
				}
				var netErr net.Error
				if errors.As(err, &netErr) && netErr.Timeout() {
					a.setError("Timeout nella connessione a RadioBrowser")
					logging.Default().Warn("RadioBrowser: timeout su %s", base)
				} else {
					a.setError(fmt.Sprintf("Errore di rete: %v", err))
					logging.Default().Warn("RadioBrowser: %s — %v", base, err)
				}
				break
			}

			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
			_ = resp.Body.Close()

			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				a.setError(fmt.Sprintf("Errore di rete: HTTP %d", resp.StatusCode))
				logging.Default().Warn("RadioBrowser: %s — HTTP %d", base, resp.StatusCode)
				break
			}
			if readErr != nil {
				a.setError(fmt.Sprintf("Errore di rete: %v", readErr))
				break
			}

			var items []rbStation
			if err := json.Unmarshal(body, &items); err != nil {
				a.setError("Risposta non valida da RadioBrowser")
				logging.Default().Warn("RadioBrowser: risposta non valida — %v", err)
				break
			}

			a.mu.Lock()
			a.workingBase = base
			if verify {
				a.insecureBase = ""
			} else {
				a.insecureBase = base
			}
			a.lastError = ""
			a.mu.Unlock()
			return items, true
		}
	}

	return nil, false
}

// Search queries RadioBrowser stations by name (or #tag / @country) ordered by votes descending.
func (a *API) Search(query string, limit, offset int) []models.RadioStation {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil
	}
	return a.searchWithOrder(query, "votes", limit, offset)
}

// SearchTop queries top RadioBrowser stations by order ("votes", "clickcount", "clicktrend") with optional query.
func (a *API) SearchTop(query, order string, limit, offset int) []models.RadioStation {
	if order == "" {
		order = "votes"
	}
	return a.searchWithOrder(query, order, limit, offset)
}

func (a *API) searchWithOrder(query, order string, limit, offset int) []models.RadioStation {
	a.setError("")
	trimmed := strings.TrimSpace(query)
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	key := cacheKey{
		query:  order + ":" + strings.ToLower(trimmed),
		limit:  limit,
		offset: offset,
	}

	a.mu.Lock()
	if cached, ok := a.cache[key]; ok {
		out := make([]models.RadioStation, len(cached))
		copy(out, cached)
		a.mu.Unlock()
		return out
	}
	a.mu.Unlock()

	// SearchTop accepts both station names and stream URLs. RadioBrowser has
	// no substring filter on URLs, but /stations/byurl can match a full URL
	// exactly (including a scheme-less one, which we try with http/https).
	if trimmed != "" && offset == 0 {
		if urlResults := a.searchByURL(trimmed); len(urlResults) > 0 {
			if len(urlResults) > limit {
				urlResults = urlResults[:limit]
			}
			logging.Default().Info("RadioBrowser: %d stazioni per URL '%s'", len(urlResults), trimmed)
			a.putCache(key, urlResults)
			return urlResults
		}
	}

	params := url.Values{}
	switch {
	case strings.HasPrefix(trimmed, "#") && len(trimmed) > 1:
		params.Set("tag", strings.TrimSpace(trimmed[1:]))
	case strings.HasPrefix(trimmed, "@") && len(trimmed) > 1:
		params.Set("country", strings.TrimSpace(trimmed[1:]))
	case trimmed != "":
		params.Set("name", query)
	}
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	params.Set("hidebroken", "true")
	params.Set("order", order)
	params.Set("reverse", "true")

	endpoint := "/stations/search"
	if trimmed == "" {
		endpoint = "/stations"
	}
	items, ok := a.getJSON(endpoint, params)
	if !ok {
		return nil
	}

	results := convertRBStations(items)
	logging.Default().Info("RadioBrowser: %d stazioni per '%s'", len(results), query)
	a.putCache(key, results)
	return results
}

// urlQueryVariants returns candidate exact URLs for /stations/byurl when the
// query looks like a stream URL. A pasted URL is tried as-is, with/without its
// trailing slash, and with the alternate scheme; a scheme-less URL such as
// "stream.example.com/live" is tried as both http and https.
func urlQueryVariants(query string) []string {
	q := strings.TrimSpace(query)
	if q == "" || strings.ContainsAny(q, " \t\r\n") {
		return nil
	}
	if strings.HasPrefix(q, "#") || strings.HasPrefix(q, "@") {
		return nil
	}
	lower := strings.ToLower(q)
	var raw []string
	switch {
	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
		if !m3u.IsValidURL(q) {
			return nil
		}
		altScheme := "https://" + q[len("http://"):]
		if strings.HasPrefix(lower, "https://") {
			altScheme = "http://" + q[len("https://"):]
		}
		raw = append(raw, q, toggleTrailingSlash(q), altScheme, toggleTrailingSlash(altScheme))
	case strings.HasPrefix(lower, "www."):
		raw = append(raw,
			"http://"+q,
			toggleTrailingSlash("http://"+q),
			"https://"+q,
			toggleTrailingSlash("https://"+q),
		)
	case strings.Contains(q, ".") && strings.Contains(q, "/"):
		raw = append(raw,
			"http://"+q,
			toggleTrailingSlash("http://"+q),
			"https://"+q,
			toggleTrailingSlash("https://"+q),
		)
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if !m3u.IsValidURL(v) || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func toggleTrailingSlash(u string) string {
	if strings.HasSuffix(u, "/") {
		return strings.TrimRight(u, "/")
	}
	return u + "/"
}

func (a *API) searchByURL(query string) []models.RadioStation {
	variants := urlQueryVariants(query)
	if len(variants) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	var out []models.RadioStation
	for _, variant := range variants {
		params := url.Values{}
		params.Set("url", variant)
		items, ok := a.getJSON("/stations/byurl", params)
		if !ok {
			return out
		}
		for _, st := range convertRBStations(items) {
			key := strings.TrimRight(st.URL, "/")
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, st)
		}
		// Stop at the first variant that produced matches to avoid needless
		// requests (the exact URL is normally the first candidate).
		if len(out) > 0 {
			return out
		}
	}
	return out
}

func convertRBStations(items []rbStation) []models.RadioStation {
	results := make([]models.RadioStation, 0, len(items))
	for _, item := range items {
		streamURL := item.URLResolved
		if streamURL == "" {
			streamURL = item.URL
		}
		if streamURL == "" || !m3u.IsValidURL(streamURL) {
			continue
		}
		name := strings.TrimSpace(models.SanitizeText(item.Name))
		if name == "" {
			name = "Unknown"
		}
		results = append(results, models.RadioStation{
			Name: name,
			URL:  streamURL,
			Metadata: map[string]string{
				"title":       name,
				"group-title": models.SanitizeText(item.Country),
				"tvg-logo":    item.Favicon,
				"rb-uuid":     item.StationUUID,
				"rb-votes":    strconv.Itoa(item.Votes),
				"rb-bitrate":  strconv.Itoa(item.Bitrate),
				"rb-codec":    models.SanitizeText(item.Codec),
				"rb-country":  models.SanitizeText(item.Country),
				"rb-tags":     models.SanitizeText(item.Tags),
			},
		})
	}
	return results
}

func (a *API) putCache(key cacheKey, results []models.RadioStation) {
	a.mu.Lock()
	copied := make([]models.RadioStation, len(results))
	copy(copied, results)
	a.cache[key] = copied
	a.cacheOrder = append(a.cacheOrder, key)
	for len(a.cacheOrder) > 32 {
		old := a.cacheOrder[0]
		a.cacheOrder = a.cacheOrder[1:]
		delete(a.cache, old)
	}
	a.mu.Unlock()
}
