package player

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/m3u"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/mpris"
	"github.com/buzzqw/radioplayer/internal/mpv"
	"github.com/buzzqw/radioplayer/internal/theme"
)

func (p *RadioPlayer) updateMPRIS() {
	if p.mprisSvc == nil {
		return
	}
	p.mu.RLock()
	status := "Stopped"
	if p.State.IsPlaying && p.State.IsPaused {
		status = "Paused"
	} else if p.State.IsPlaying {
		status = "Playing"
	}
	title := p.State.StreamInfo.Song
	if title == "" {
		title = p.State.StreamInfo.Title
	}
	artist := p.State.StreamInfo.Artist
	station := p.playingStationNameLocked()
	vol := p.State.Volume
	p.mu.RUnlock()

	p.mprisSvc.Update(mpris.State{
		Status:  status,
		Title:   title,
		Artist:  artist,
		Station: station,
		Volume:  vol,
	})
}

// ---------------------------------------------------------------------------
// Themes
// ---------------------------------------------------------------------------

var themeOrder = theme.Order

// CycleTheme switches between color themes and persists to config.
func (p *RadioPlayer) CycleTheme() {
	p.mu.Lock()
	idx := 0
	for i, t := range themeOrder {
		if t == p.Theme {
			idx = (i + 1) % len(themeOrder)
			break
		}
	}
	p.Theme = themeOrder[idx]
	p.showTempMessageLocked("🎨 Tema: " + strings.ToUpper(p.Theme[:1]) + p.Theme[1:])
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

// ---------------------------------------------------------------------------
// Station Editor (Add / Edit) & Reordering
// ---------------------------------------------------------------------------

func (p *RadioPlayer) OpenAddStation() {
	p.mu.Lock()
	if p.M3UFilePath == "" {
		p.showTempMessageLocked("❌ Nessun file M3U caricato")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	p.editor = EditorState{
		Active: true,
		IsEdit: false,
		Group:  "Generale",
		Cursor: 0,
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) OpenEditStation() {
	p.mu.Lock()
	idx := p.State.SelectedStationIndex
	if idx < 0 || idx >= len(p.Stations) {
		p.showTempMessageLocked("❌ Nessuna stazione selezionata")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	st := p.Stations[idx]
	p.editor = EditorState{
		Active:    true,
		IsEdit:    true,
		EditIndex: idx,
		Cursor:    len([]rune(st.Name)),
		Name:      st.Name,
		URL:       st.URL,
		Group:     st.Group(),
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) CloseStationEditor() {
	p.mu.Lock()
	p.editor = EditorState{}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) editorField() *string {
	switch p.editor.FocusField {
	case 0:
		return &p.editor.Name
	case 1:
		return &p.editor.URL
	default:
		return &p.editor.Group
	}
}

func (p *RadioPlayer) clampEditorCursor() {
	r := []rune(*p.editorField())
	if p.editor.Cursor < 0 {
		p.editor.Cursor = 0
	}
	if p.editor.Cursor > len(r) {
		p.editor.Cursor = len(r)
	}
}

func (p *RadioPlayer) MoveEditorField(delta int) {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.FocusField = ((p.editor.FocusField+delta)%3 + 3) % 3
		p.editor.Cursor = len([]rune(*p.editorField()))
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) MoveEditorCursor(delta int) {
	p.mu.Lock()
	if p.editor.Active {
		p.clampEditorCursor()
		p.editor.Cursor += delta
		p.clampEditorCursor()
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) EditorCursorStart() {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Cursor = 0
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) EditorCursorEnd() {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Cursor = len([]rune(*p.editorField()))
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) AppendEditorChar(s string) {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Error = ""
		field := p.editorField()
		p.clampEditorCursor()
		r := []rune(*field)
		ins := []rune(s)
		out := make([]rune, 0, len(r)+len(ins))
		out = append(out, r[:p.editor.Cursor]...)
		out = append(out, ins...)
		out = append(out, r[p.editor.Cursor:]...)
		*field = string(out)
		p.editor.Cursor += len(ins)
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) BackspaceEditorChar() {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Error = ""
		p.clampEditorCursor()
		if p.editor.Cursor > 0 {
			field := p.editorField()
			r := []rune(*field)
			*field = string(append(r[:p.editor.Cursor-1], r[p.editor.Cursor:]...))
			p.editor.Cursor--
		}
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ClearEditorField() {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Error = ""
		*p.editorField() = ""
		p.editor.Cursor = 0
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) DeleteEditorChar() {
	p.mu.Lock()
	if p.editor.Active {
		p.editor.Error = ""
		p.clampEditorCursor()
		r := []rune(*p.editorField())
		if p.editor.Cursor < len(r) {
			*p.editorField() = string(append(r[:p.editor.Cursor], r[p.editor.Cursor+1:]...))
		}
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) SaveStationEditor() {
	p.mu.Lock()
	if !p.editor.Active {
		p.mu.Unlock()
		return
	}
	name := strings.TrimSpace(p.editor.Name)
	rawURL := strings.TrimSpace(p.editor.URL)
	group := strings.TrimSpace(p.editor.Group)
	if group == "" {
		group = "Generale"
	}
	if name == "" {
		p.editor.Error = "Il nome della stazione è obbligatorio"
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	if !m3u.IsPlayableTarget(rawURL) {
		p.editor.Error = "URL o percorso stream non valido"
		p.mu.Unlock()
		p.notifyUI()
		return
	}

	if p.editor.IsEdit {
		idx := p.editor.EditIndex
		if idx < 0 || idx >= len(p.Stations) {
			p.editor = EditorState{}
			p.mu.Unlock()
			p.notifyUI()
			return
		}
		oldURL := p.Stations[idx].URL
		meta := make(map[string]string, len(p.Stations[idx].Metadata)+2)
		for k, v := range p.Stations[idx].Metadata {
			meta[k] = v
		}
		meta["title"] = name
		meta["group-title"] = group
		p.Stations[idx].Name = name
		p.Stations[idx].URL = rawURL
		p.Stations[idx].Metadata = meta
		if oldURL != rawURL && p.Favorites[oldURL] {
			delete(p.Favorites, oldURL)
			p.Favorites[rawURL] = true
		}
		p.invalidateFilteredLocked()
		p.refreshGroupsLocked()
		p.editor = EditorState{}
		if p.saveM3UFileLocked() {
			p.showTempMessageLocked("✏️ Aggiornata: " + name)
		}
		p.mu.Unlock()
		p.SaveUserConfig()
		p.notifyUI()
		return
	}

	// Add new station
	for _, s := range p.Stations {
		if strings.TrimRight(s.URL, "/") == strings.TrimRight(rawURL, "/") {
			p.editor.Error = "URL già presente nella playlist"
			p.mu.Unlock()
			p.notifyUI()
			return
		}
	}
	st := models.RadioStation{
		Name: name,
		URL:  rawURL,
		Metadata: map[string]string{
			"title":       name,
			"group-title": group,
			"duration":    "-1",
		},
	}
	p.Stations = append(p.Stations, st)
	p.State.SelectedStationIndex = len(p.Stations) - 1
	p.invalidateFilteredLocked()
	p.refreshGroupsLocked()
	p.editor = EditorState{}
	if p.saveM3UFileLocked() {
		p.showTempMessageLocked("✅ Aggiunta: " + name)
	}
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

// MoveSelectedStation swaps the selected station by delta (-1 up, +1 down) in the playlist and saves.
func (p *RadioPlayer) MoveSelectedStation(delta int) {
	p.mu.Lock()
	if len(p.Stations) < 2 || p.M3UFilePath == "" {
		p.mu.Unlock()
		return
	}
	idx := p.State.SelectedStationIndex
	target := idx + delta
	if idx < 0 || idx >= len(p.Stations) || target < 0 || target >= len(p.Stations) {
		p.mu.Unlock()
		return
	}
	p.Stations[idx], p.Stations[target] = p.Stations[target], p.Stations[idx]
	p.State.SelectedStationIndex = target
	switch p.State.PlayingStationIndex {
	case idx:
		p.State.PlayingStationIndex = target
	case target:
		p.State.PlayingStationIndex = idx
	}
	p.invalidateFilteredLocked()
	if p.saveM3UFileLocked() {
		p.showTempMessageLocked("↕️ Posizione aggiornata")
	}
	p.mu.Unlock()
	p.notifyUI()
}

// ---------------------------------------------------------------------------
// Runtime M3U Playlist Switcher ('o')
// ---------------------------------------------------------------------------

func (p *RadioPlayer) OpenPlaylistPicker() {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	if cwd, err := os.Getwd(); err == nil {
		dirs = append(dirs, cwd)
	}
	p.mu.RLock()
	curPath := p.M3UFilePath
	p.mu.RUnlock()
	if curPath != "" {
		dirs = append(dirs, filepath.Dir(curPath))
	}

	files := m3u.DiscoverM3UFiles(dirs...)
	if len(files) == 0 {
		p.ShowTempMessage("❌ Nessun file .m3u trovato")
		return
	}

	sel := 0
	for i, f := range files {
		if abs, err := filepath.Abs(f); err == nil && abs == curPath {
			sel = i
			break
		}
	}

	p.mu.Lock()
	p.playlistChoices = files
	p.playlistOverlayIdx = sel
	p.showPlaylistOverlay = true
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ClosePlaylistPicker() {
	p.mu.Lock()
	p.showPlaylistOverlay = false
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) MovePlaylistSelection(delta int) {
	p.mu.Lock()
	n := len(p.playlistChoices)
	if n > 0 {
		p.playlistOverlayIdx = ((p.playlistOverlayIdx+delta)%n + n) % n
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ConfirmPlaylistSelection() {
	p.mu.Lock()
	if len(p.playlistChoices) == 0 {
		p.showPlaylistOverlay = false
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	chosen := p.playlistChoices[p.playlistOverlayIdx%len(p.playlistChoices)]
	p.showPlaylistOverlay = false
	p.mu.Unlock()

	p.Stop()
	if p.LoadM3U(chosen) {
		p.ShowTempMessage("📂 Caricata: " + filepath.Base(chosen))
	} else {
		p.ShowTempMessage("❌ Errore lettura " + filepath.Base(chosen))
	}
}

// ---------------------------------------------------------------------------
// Live Audio Output Device Picker ('O')
// ---------------------------------------------------------------------------

func (p *RadioPlayer) OpenAudioDevicePicker() {
	devices := mpv.ListAudioDevices()
	if len(devices) == 0 {
		p.ShowTempMessage("❌ Nessun dispositivo audio rilevato")
		return
	}
	p.mu.Lock()
	cur := p.mpvController.AudioOutputDev
	if cur == "" {
		cur = "auto"
	}
	sel := 0
	for i, d := range devices {
		if d.ID == cur {
			sel = i
			break
		}
	}
	p.audioDevChoices = devices
	p.audioDevOverlayIdx = sel
	p.showAudioDevOverlay = true
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) CloseAudioDevicePicker() {
	p.mu.Lock()
	p.showAudioDevOverlay = false
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) MoveAudioDeviceSelection(delta int) {
	p.mu.Lock()
	n := len(p.audioDevChoices)
	if n > 0 {
		p.audioDevOverlayIdx = ((p.audioDevOverlayIdx+delta)%n + n) % n
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ConfirmAudioDeviceSelection() {
	p.mu.Lock()
	if len(p.audioDevChoices) == 0 {
		p.showAudioDevOverlay = false
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	chosen := p.audioDevChoices[p.audioDevOverlayIdx%len(p.audioDevChoices)]
	p.showAudioDevOverlay = false
	p.mu.Unlock()

	if p.mpvController.SetAudioOutputDevice(chosen.ID) {
		p.ShowTempMessage("🔈 Output: " + chosen.Description)
	} else {
		p.ShowTempMessage("❌ Impossibile cambiare dispositivo audio")
	}
}

// ---------------------------------------------------------------------------
// Concurrent Stream Health Checker ('C')
// ---------------------------------------------------------------------------

func (p *RadioPlayer) StopHealthCheck() {
	p.mu.Lock()
	if p.healthCancel != nil {
		p.healthCancel()
		p.healthCancel = nil
	}
	p.healthChecking = false
	p.mu.Unlock()
}

func (p *RadioPlayer) StartHealthCheck() {
	p.mu.Lock()
	if p.healthChecking {
		if p.healthCancel != nil {
			p.healthCancel()
			p.healthCancel = nil
		}
		p.healthChecking = false
		p.showTempMessageLocked("🩺 Verifica stazioni annullata")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	if len(p.Stations) == 0 {
		p.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.healthCancel = cancel
	p.healthChecking = true
	urls := make([]string, 0, len(p.Stations))
	seen := make(map[string]bool, len(p.Stations))
	for _, st := range p.Stations {
		if strings.HasPrefix(strings.ToLower(st.URL), "http") && !seen[st.URL] {
			seen[st.URL] = true
			p.healthStatus[st.URL] = "checking"
			urls = append(urls, st.URL)
		}
	}
	p.collectionsVer++
	p.showTempMessageLocked(fmt.Sprintf("🩺 Verifica di %d stream in corso...", len(urls)))
	p.mu.Unlock()
	p.notifyUI()

	go p.runHealthCheck(ctx, urls)
}

func (p *RadioPlayer) runHealthCheck(ctx context.Context, urls []string) {
	client := &http.Client{Timeout: 4 * time.Second}
	jobs := make(chan string, len(urls))
	for _, u := range urls {
		jobs <- u
	}
	close(jobs)

	var wg sync.WaitGroup
	workers := 8
	if len(urls) < workers {
		workers = len(urls)
	}
	var okCount, errCount int
	var countMu sync.Mutex

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				if ctx.Err() != nil {
					return
				}
				status := checkStreamURL(ctx, client, u)
				countMu.Lock()
				if status == "ok" {
					okCount++
				} else {
					errCount++
				}
				countMu.Unlock()

				p.mu.Lock()
				p.healthStatus[u] = status
				p.collectionsVer++
				p.mu.Unlock()
				p.notifyUI()
			}
		}()
	}

	wg.Wait()
	p.mu.Lock()
	p.healthChecking = false
	p.healthCancel = nil
	if ctx.Err() == nil {
		p.showTempMessageLocked(fmt.Sprintf("🩺 Verifica completata: %d OK, %d non raggiungibili", okCount, errCount))
	}
	p.mu.Unlock()
	p.notifyUI()
}

func checkStreamURL(ctx context.Context, client *http.Client, streamURL string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return "err"
	}
	req.Header.Set("User-Agent", "RadioPlayer/3.1")
	req.Header.Set("Range", "bytes=0-1")
	resp, err := client.Do(req)
	if err != nil {
		return "err"
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "ok"
	}
	return "err"
}

// ---------------------------------------------------------------------------
// Interactive History Filter & Tune-Back ('h')
// ---------------------------------------------------------------------------

func (p *RadioPlayer) filteredHistoryLocked() []models.HistoryEntry {
	if p.History == nil {
		return nil
	}
	all := p.History.GetLast(100)
	// Reverse newest-first so index 0 is the most recent track
	rev := make([]models.HistoryEntry, 0, len(all))
	q := strings.ToLower(strings.TrimSpace(p.HistorySearchQuery))
	for i := len(all) - 1; i >= 0; i-- {
		e := all[i]
		if q != "" {
			if !strings.Contains(strings.ToLower(e.Artist), q) &&
				!strings.Contains(strings.ToLower(e.Song), q) &&
				!strings.Contains(strings.ToLower(e.Station), q) {
				continue
			}
		}
		rev = append(rev, e)
	}
	if p.HistorySelectedIdx >= len(rev) {
		if len(rev) > 0 {
			p.HistorySelectedIdx = len(rev) - 1
		} else {
			p.HistorySelectedIdx = 0
		}
	}
	return rev
}

func (p *RadioPlayer) MoveHistorySelection(delta int) {
	p.mu.Lock()
	entries := p.filteredHistoryLocked()
	if len(entries) > 0 {
		next := p.HistorySelectedIdx + delta
		if next < 0 {
			next = 0
		} else if next >= len(entries) {
			next = len(entries) - 1
		}
		p.HistorySelectedIdx = next
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) SetHistorySearchMode(active bool) {
	p.mu.Lock()
	p.HistorySearchMode = active
	if !active {
		p.HistorySearchQuery = ""
	}
	p.HistorySelectedIdx = 0
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) AppendHistorySearch(s string) {
	p.mu.Lock()
	p.HistorySearchQuery += s
	p.HistorySelectedIdx = 0
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) BackspaceHistorySearch() {
	p.mu.Lock()
	r := []rune(p.HistorySearchQuery)
	if len(r) > 0 {
		p.HistorySearchQuery = string(r[:len(r)-1])
		p.HistorySelectedIdx = 0
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ClearHistorySearch() {
	p.mu.Lock()
	p.HistorySearchQuery = ""
	p.HistorySelectedIdx = 0
	p.mu.Unlock()
	p.notifyUI()
}

// TuneSelectedHistoryStation finds the station from the selected history entry in the playlist and plays it.
func (p *RadioPlayer) TuneSelectedHistoryStation() {
	p.mu.Lock()
	entries := p.filteredHistoryLocked()
	if len(entries) == 0 || p.HistorySelectedIdx < 0 || p.HistorySelectedIdx >= len(entries) {
		p.mu.Unlock()
		return
	}
	targetStation := strings.TrimSpace(entries[p.HistorySelectedIdx].Station)
	foundIdx := -1
	for i, st := range p.Stations {
		if strings.EqualFold(strings.TrimSpace(st.Name), targetStation) {
			foundIdx = i
			break
		}
	}
	if foundIdx < 0 {
		p.showTempMessageLocked("❌ Stazione non presente nella playlist attuale: " + targetStation)
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	p.ShowHistoryOverlay = false
	p.HistorySearchMode = false
	p.HistorySearchQuery = ""
	p.GroupFilter = nil
	p.ShowFavoritesOnly = false
	p.LocalSearchMode = false
	p.LocalSearchQuery = ""
	p.invalidateFilteredLocked()
	p.State.SelectedStationIndex = foundIdx
	p.mu.Unlock()

	p.PlaySelected()
}

// SearchTrackInBrowser opens the default browser with a web search for the
// given artist/song query.
func (p *RadioPlayer) SearchTrackInBrowser(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		p.ShowTempMessage("❌ Nessun brano da cercare")
		return
	}
	searchURL := "https://www.google.com/search?q=" + url.QueryEscape(query)
	if err := openURLFn(searchURL); err != nil {
		p.ShowTempMessage("❌ Impossibile aprire il browser: " + err.Error())
		return
	}
	p.ShowTempMessage("🌐 Ricerca browser: " + query)
}

// ---------------------------------------------------------------------------
// CUE Sheet Writer for Stream Recordings
// ---------------------------------------------------------------------------

func writeCueSheet(audioFile, stationName string, tracks []cueTrack) error {
	if len(tracks) == 0 {
		return nil
	}
	ext := filepath.Ext(audioFile)
	cuePath := strings.TrimSuffix(audioFile, ext) + ".cue"
	if stationName == "" {
		stationName = "Radio Stream"
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("TITLE %q\n", stationName))
	b.WriteString(fmt.Sprintf("FILE %q MP3\n", filepath.Base(audioFile)))
	for i, tr := range tracks {
		b.WriteString(fmt.Sprintf("  TRACK %02d AUDIO\n", i+1))
		title := tr.Title
		if title == "" {
			title = fmt.Sprintf("Track %02d", i+1)
		}
		b.WriteString(fmt.Sprintf("    TITLE %q\n", title))
		if tr.Artist != "" {
			b.WriteString(fmt.Sprintf("    PERFORMER %q\n", tr.Artist))
		}
		totalSec := int(tr.Offset.Seconds())
		if totalSec < 0 {
			totalSec = 0
		}
		mm := totalSec / 60
		ss := totalSec % 60
		b.WriteString(fmt.Sprintf("    INDEX 01 %02d:%02d:00\n", mm, ss))
	}
	logging.Default().Info("Creato file CUE: %s (%d tracce)", cuePath, len(tracks))
	return os.WriteFile(cuePath, []byte(b.String()), 0o644)
}

// ---------------------------------------------------------------------------
// Inline Smart Discovery Search inside '/'
// ---------------------------------------------------------------------------

func (p *RadioPlayer) triggerInlineSearchLocked() {
	if p.inlineTimer != nil {
		p.inlineTimer.Stop()
		p.inlineTimer = nil
	}
	if p.inlineCancel != nil {
		p.inlineCancel()
		p.inlineCancel = nil
	}
	p.inlineError = ""
	trimmed := strings.TrimSpace(p.LocalSearchQuery)
	if len([]rune(trimmed)) < 2 {
		p.inlineDiscoveries = nil
		p.InlineSelectedIdx = -1
		p.inlineLoading = false
		return
	}

	p.inlineLoading = true
	query := p.LocalSearchQuery
	p.inlineTimer = time.AfterFunc(320*time.Millisecond, func() {
		p.doInlineSearch(query)
	})
}

func (p *RadioPlayer) doInlineSearch(query string) {
	p.mu.Lock()
	if !p.LocalSearchMode || query != p.LocalSearchQuery {
		p.mu.Unlock()
		return
	}
	if p.inlineCancel != nil {
		p.inlineCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.inlineCancel = cancel
	p.mu.Unlock()

	results := p.radioBrowser.SmartSearch(ctx, query, 20)
	if ctx.Err() != nil {
		return
	}
	errMsg := p.radioBrowser.LastError()

	p.mu.Lock()
	if !p.LocalSearchMode || query != p.LocalSearchQuery {
		p.mu.Unlock()
		return
	}
	existing := make(map[string]bool, len(p.Stations))
	for _, s := range p.Stations {
		existing[strings.TrimRight(s.URL, "/")] = true
	}
	filtered := make([]models.RadioStation, 0, len(results))
	for _, s := range results {
		if !existing[strings.TrimRight(s.URL, "/")] {
			filtered = append(filtered, s)
		}
	}
	p.inlineDiscoveries = filtered
	p.inlineLoading = false
	if len(filtered) > 0 {
		p.inlineError = ""
	} else {
		p.inlineError = errMsg
	}

	entries, _ := p.getVisibleEntriesLocked()
	if len(entries) == 0 && len(filtered) > 0 {
		p.InlineSelectedIdx = 0
	} else if p.InlineSelectedIdx >= len(filtered) {
		p.InlineSelectedIdx = len(filtered) - 1
	}
	p.mu.Unlock()
	p.notifyUI()
}

// MoveLocalOrInlineSelection moves cursor seamlessly between local M3U matches and online discoveries.
func (p *RadioPlayer) MoveLocalOrInlineSelection(delta int) {
	p.mu.Lock()
	entries, positions := p.getVisibleEntriesLocked()
	nLocal := len(entries)
	nOnline := len(p.inlineDiscoveries)
	if nLocal == 0 && nOnline == 0 {
		p.mu.Unlock()
		return
	}

	total := nLocal + nOnline
	curPos := 0
	if p.InlineSelectedIdx >= 0 && p.InlineSelectedIdx < nOnline {
		curPos = nLocal + p.InlineSelectedIdx
	} else if pos, ok := positions[p.State.SelectedStationIndex]; ok {
		curPos = pos
	}

	nextPos := ((curPos+delta)%total + total) % total
	if nextPos < nLocal {
		p.InlineSelectedIdx = -1
		p.State.SelectedStationIndex = entries[nextPos].GlobalIndex
	} else {
		p.InlineSelectedIdx = nextPos - nLocal
	}
	p.mu.Unlock()
	p.notifyUI()
}

// ActivateLocalSearchSelection plays an inline discovery in preview or exits local search on a local station.
func (p *RadioPlayer) ActivateLocalSearchSelection() {
	p.mu.RLock()
	idx := p.InlineSelectedIdx
	var disc *models.RadioStation
	if idx >= 0 && idx < len(p.inlineDiscoveries) {
		cp := p.inlineDiscoveries[idx]
		disc = &cp
	}
	p.mu.RUnlock()

	if disc != nil {
		p.PlayPreview(*disc)
		return
	}
	p.ExitLocalSearchMode()
}

// AddInlineDiscoveryToM3U adds the highlighted online discovery in '/' search to the active M3U playlist.
func (p *RadioPlayer) AddInlineDiscoveryToM3U() {
	p.mu.RLock()
	idx := p.InlineSelectedIdx
	if idx < 0 || idx >= len(p.inlineDiscoveries) {
		p.mu.RUnlock()
		return
	}
	st := p.inlineDiscoveries[idx]
	p.mu.RUnlock()

	if p.AddStationToM3U(st) {
		p.mu.Lock()
		if idx >= 0 && idx < len(p.inlineDiscoveries) && p.inlineDiscoveries[idx].URL == st.URL {
			p.inlineDiscoveries = append(p.inlineDiscoveries[:idx], p.inlineDiscoveries[idx+1:]...)
			if p.InlineSelectedIdx >= len(p.inlineDiscoveries) {
				p.InlineSelectedIdx = len(p.inlineDiscoveries) - 1
			}
		}
		p.mu.Unlock()
		p.notifyUI()
	}
}
