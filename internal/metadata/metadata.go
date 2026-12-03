package metadata

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/models"
)

// maxMetaInt bounds the icy-metaint a server may announce (real streams use
// 8–32 KiB), so a hostile value cannot make us allocate gigabytes.
const maxMetaInt = 1 << 20

var (
	streamTitleSemicolonRe = regexp.MustCompile(`(?s)StreamTitle='(.*?)'\s*;`)
	streamTitleFallbackRe  = regexp.MustCompile(`StreamTitle='([^']*)'`)
)

// ParseStreamTitle extracts StreamTitle from an ICY metadata block.
func ParseStreamTitle(metadataStr string) string {
	if m := streamTitleSemicolonRe.FindStringSubmatch(metadataStr); m != nil {
		return strings.TrimSpace(models.SanitizeText(m[1]))
	}
	if m := streamTitleFallbackRe.FindStringSubmatch(metadataStr); m != nil {
		return strings.TrimSpace(models.SanitizeText(m[1]))
	}
	return ""
}

// History manages the circular track history.
type History struct {
	mu      sync.Mutex
	entries []models.HistoryEntry
	maxlen  int
}

// NewHistory creates a History with the given max capacity (default 100).
func NewHistory(maxlen int) *History {
	if maxlen <= 0 {
		maxlen = 100
	}
	return &History{maxlen: maxlen}
}

// Add appends a new song entry to history.
func (h *History) Add(artist, song, station string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry := models.HistoryEntry{
		Artist:    artist,
		Song:      song,
		Station:   station,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	h.entries = append(h.entries, entry)
	if len(h.entries) > h.maxlen {
		h.entries = h.entries[len(h.entries)-h.maxlen:]
	}
}

// GetLast returns the last n history entries (oldest-to-newest).
func (h *History) GetLast(n int) []models.HistoryEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n <= 0 || len(h.entries) == 0 {
		return nil
	}
	if n > len(h.entries) {
		n = len(h.entries)
	}
	out := make([]models.HistoryEntry, n)
	copy(out, h.entries[len(h.entries)-n:])
	return out
}

// Export writes history to a JSON file.
func (h *History) Export(path string) error {
	h.mu.Lock()
	snapshot := make([]models.HistoryEntry, len(h.entries))
	copy(snapshot, h.entries)
	h.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// Load loads history from a JSON file, ignoring invalid entries.
func (h *History) Load(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var items []models.HistoryEntry
	if err := json.Unmarshal(raw, &items); err != nil {
		logging.Default().Warn("Errore caricamento cronologia: %v", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(items) > h.maxlen {
		items = items[len(items)-h.maxlen:]
	}
	h.entries = items
}

// UpdateFunc is called when ICY metadata updates arrive.
type UpdateFunc func(key, value string)

// Monitor polls ICY metadata directly from an HTTP stream as fallback.
type Monitor struct {
	mu         sync.Mutex
	callback   UpdateFunc
	cancel     context.CancelFunc
	generation uint64
	received   atomic.Bool
	client     *http.Client
}

// NewMonitor creates a MetadataMonitor.
func NewMonitor(cb UpdateFunc) *Monitor {
	return &Monitor{
		callback: cb,
		client: &http.Client{
			Timeout: 0, // streaming body, we use context + dial timeout
		},
	}
}

// ReceivedTitle returns true if an ICY StreamTitle has been received in the current session.
func (m *Monitor) ReceivedTitle() bool {
	return m.received.Load()
}

// ResetReceived clears the ReceivedTitle flag.
func (m *Monitor) ResetReceived() {
	m.received.Store(false)
}

// Start begins monitoring ICY metadata for url in a background goroutine.
func (m *Monitor) Start(url string) {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	m.generation++
	gen := m.generation
	m.received.Store(false)
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.mu.Unlock()

	logging.Default().Info("Avviato monitoraggio metadata per: %s", url)
	go m.loop(ctx, gen, url)
}

// Stop cancels any active ICY metadata monitor.
func (m *Monitor) Stop() {
	m.mu.Lock()
	m.generation++
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.mu.Unlock()
}

func (m *Monitor) loop(ctx context.Context, gen uint64, streamURL string) {
	for ctx.Err() == nil {
		m.mu.Lock()
		activeGen := m.generation
		m.mu.Unlock()
		if activeGen != gen {
			return
		}

		started := time.Now()
		ok := m.streamOnce(ctx, streamURL)
		// Wait before reconnecting unless the stream was healthy for a while,
		// so a server that closes immediately is not hammered in a tight loop.
		if !ok || time.Since(started) < 5*time.Second {
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}
}

func (m *Monitor) streamOnce(ctx context.Context, streamURL string) bool {
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, streamURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Icy-MetaData", "1")
	req.Header.Set("User-Agent", "RadioPlayer/3.0")

	resp, err := m.client.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			logging.Default().Warn("Errore richiesta metadata: %v", err)
		}
		return false
	}
	defer resp.Body.Close()

	if br := resp.Header.Get("icy-br"); br != "" && m.callback != nil {
		m.callback("bitrate", br+" kbps")
	}

	metaintStr := resp.Header.Get("icy-metaint")
	if metaintStr == "" {
		return false
	}
	metaint, err := strconv.Atoi(strings.TrimSpace(metaintStr))
	if err != nil || metaint <= 0 || metaint > maxMetaInt {
		return false
	}

	audioBuf := make([]byte, metaint)
	lenBuf := make([]byte, 1)

	for ctx.Err() == nil {
		if _, err := io.ReadFull(resp.Body, audioBuf); err != nil {
			return true
		}
		if _, err := io.ReadFull(resp.Body, lenBuf); err != nil {
			return true
		}
		metaLen := int(lenBuf[0]) * 16
		if metaLen > 0 {
			metaBuf := make([]byte, metaLen)
			if _, err := io.ReadFull(resp.Body, metaBuf); err != nil {
				return true
			}
			metaStr := strings.ToValidUTF8(string(metaBuf), "")
			if title := ParseStreamTitle(metaStr); title != "" {
				m.received.Store(true)
				if m.callback != nil {
					m.callback("stream_title", title)
				}
				logging.Default().Info("Metadata ICY: %s", title)
			}
		}
	}
	return true
}
