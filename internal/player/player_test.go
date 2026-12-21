package player

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/mpv"
)

func newTestPlayer(t *testing.T) *RadioPlayer {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	p := &RadioPlayer{
		State:         models.NewPlayerState(),
		mpvController: mpv.NewController("", ""),
		History:       nil,
		Favorites:     make(map[string]bool),
		healthStatus:  make(map[string]string),
		Theme:         "cyber",
		filteredDirty: true,
		AutoReconnect: true,
		Options:       Options{Color: true},
	}
	return p
}

func TestDeleteAndUndoStation(t *testing.T) {
	dir := t.TempDir()
	playlist := filepath.Join(dir, "test.m3u")
	err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n"+
			"#EXTINF:-1,Radio A\nhttp://a/1\n"+
			"#EXTINF:-1,Radio B\nhttp://b/2\n",
	), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	p := newTestPlayer(t)
	if !p.LoadM3U(playlist) {
		t.Fatal("failed to load m3u")
	}
	if len(p.Stations) != 2 {
		t.Fatalf("expected 2 stations, got %d", len(p.Stations))
	}

	// First press arms confirmation, second deletes
	p.RemoveSelectedStation()
	if len(p.Stations) != 2 || !p.HasPendingDelete() {
		t.Fatalf("expected pending delete on first press")
	}
	p.RemoveSelectedStation()
	if len(p.Stations) != 1 || p.Stations[0].Name != "Radio B" {
		t.Fatalf("expected Radio A deleted, got %+v", p.Stations)
	}

	p.UndoDelete()
	if len(p.Stations) != 2 || p.Stations[0].Name != "Radio A" {
		t.Fatalf("expected Radio A restored, got %+v", p.Stations)
	}
}

func TestFiltersAndSelection(t *testing.T) {
	p := newTestPlayer(t)
	p.Stations = []models.RadioStation{
		{Name: "Alpha", URL: "http://a", Metadata: map[string]string{"group-title": "Pop"}},
		{Name: "Beta", URL: "http://b", Metadata: map[string]string{"group-title": "Rock"}},
		{Name: "Gamma", URL: "http://c", Metadata: map[string]string{"group-title": "Pop"}},
	}
	p.refreshGroupsLocked()
	p.Favorites["http://b"] = true

	p.ToggleFavoritesOnly()
	snap := p.Snapshot()
	if len(snap.VisibleEntries) != 1 || snap.VisibleEntries[0].Station.Name != "Beta" {
		t.Fatalf("expected only favorite Beta visible, got %+v", snap.VisibleEntries)
	}

	p.ClearFiltersIfActive()
	p.SelectByNumber(1)
	if p.Snapshot().State.SelectedStationIndex != 0 {
		t.Fatalf("expected index 0 selected")
	}
	p.JumpToLetter("g")
	if p.Snapshot().State.SelectedStationIndex != 2 {
		t.Fatalf("expected Gamma (index 2) selected")
	}
}

func TestSleepTimerAndAutoReconnect(t *testing.T) {
	p := newTestPlayer(t)
	if !p.Snapshot().AutoReconnect {
		t.Fatal("expected AutoReconnect default true")
	}
	p.ToggleAutoReconnect()
	if p.Snapshot().AutoReconnect {
		t.Fatal("expected AutoReconnect toggled false")
	}

	p.CycleSleepTimer()
	snap := p.Snapshot()
	if snap.SleepRemaining <= 0 {
		t.Fatalf("expected positive sleep remaining, got %v", snap.SleepRemaining)
	}
	// Cycle through 15 -> 30 -> 60 -> 90 -> OFF
	p.CycleSleepTimer()
	p.CycleSleepTimer()
	p.CycleSleepTimer()
	p.CycleSleepTimer()
	if p.Snapshot().SleepRemaining != 0 {
		t.Fatalf("expected sleep timer OFF after full cycle, got %v", p.Snapshot().SleepRemaining)
	}
}

func TestAddEditReorderThemeAndCue(t *testing.T) {
	dir := t.TempDir()
	playlist := filepath.Join(dir, "list.m3u")
	if err := os.WriteFile(playlist, []byte("#EXTM3U\n#EXTINF:-1,First\nhttp://one.example.com/1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := newTestPlayer(t)
	if !p.LoadM3U(playlist) {
		t.Fatal("LoadM3U failed")
	}

	// Add station via editor
	p.OpenAddStation()
	p.AppendEditorChar("Second")
	p.MoveEditorField(1)
	p.AppendEditorChar("http://two.example.com/2")
	p.MoveEditorField(1)
	p.BackspaceEditorChar()
	p.AppendEditorChar("Rock")
	p.SaveStationEditor()
	if len(p.Stations) != 2 || p.Stations[1].Name != "Second" {
		t.Fatalf("expected added station, got %+v", p.Stations)
	}

	// Reorder up
	p.MoveSelectedStation(-1)
	if p.Stations[0].Name != "Second" || p.Snapshot().State.SelectedStationIndex != 0 {
		t.Fatalf("expected Second moved to index 0, got %+v", p.Stations)
	}

	// Edit station
	p.OpenEditStation()
	p.AppendEditorChar(" FM")
	p.SaveStationEditor()
	if p.Stations[0].Name != "Second FM" {
		t.Fatalf("expected edited name, got %q", p.Stations[0].Name)
	}

	// Cycle theme
	p.CycleTheme()
	if p.Snapshot().Theme != "nord" {
		t.Fatalf("expected theme nord, got %q", p.Snapshot().Theme)
	}

	// CUE writer
	rec := filepath.Join(dir, "rec.mp3")
	err := writeCueSheet(rec, "Second FM", []cueTrack{
		{Artist: "Miles", Title: "So What", Offset: 0},
		{Artist: "Coltrane", Title: "Blue Train", Offset: 125 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	cueRaw, err := os.ReadFile(filepath.Join(dir, "rec.cue"))
	if err != nil || !strings.Contains(string(cueRaw), "INDEX 01 02:05:00") || !strings.Contains(string(cueRaw), "So What") {
		t.Fatalf("unexpected cue content: %v\n%s", err, string(cueRaw))
	}
}

func TestSmartLocalSearchNarrowAndWiden(t *testing.T) {
	p := newTestPlayer(t)
	p.Stations = []models.RadioStation{
		{Name: "Virgin Rock 60", URL: "http://a", Metadata: map[string]string{"group-title": "Italia", "rb-tags": "60s,rock"}},
		{Name: "BBC 60s Rock", URL: "http://b", Metadata: map[string]string{"group-title": "UK", "rb-tags": "60s,rock"}},
		{Name: "Radio Jazz", URL: "http://c", Metadata: map[string]string{"group-title": "Italia", "rb-tags": "jazz"}},
	}

	p.EnterLocalSearchMode()
	p.AppendLocalSearch("italia anni 60 rock")
	if got := len(p.Snapshot().VisibleEntries); got != 1 || p.Snapshot().VisibleEntries[0].Station.Name != "Virgin Rock 60" {
		t.Fatalf("expected 1 local match for 'italia anni 60 rock', got %+v", p.Snapshot().VisibleEntries)
	}

	// Delete " italia" -> "anni 60 rock" widens to 2 stations
	p.ExitLocalSearchMode()
	p.EnterLocalSearchMode()
	p.AppendLocalSearch("anni 60 rock italia")
	if got := len(p.Snapshot().VisibleEntries); got != 1 {
		t.Fatalf("expected 1 match, got %d", got)
	}
	for range " italia" {
		p.BackspaceLocalSearch()
	}
	if got := len(p.Snapshot().VisibleEntries); got != 2 {
		t.Fatalf("expected 2 matches after deleting 'italia', got %d", got)
	}
	p.ExitLocalSearchMode()
}

func TestEditorCursorEditing(t *testing.T) {
	p := newTestPlayer(t)
	p.M3UFilePath = filepath.Join(t.TempDir(), "list.m3u")
	p.OpenAddStation()
	p.AppendEditorChar("Radio")
	p.MoveEditorCursor(-2)
	p.AppendEditorChar("X")
	if got := p.Snapshot().Editor.Name; got != "RadXio" {
		t.Fatalf("expected RadXio after cursor insert, got %q", got)
	}
	p.DeleteEditorChar()
	if got := p.Snapshot().Editor.Name; got != "RadXo" {
		t.Fatalf("expected RadXo after delete, got %q", got)
	}
	p.BackspaceEditorChar()
	if got := p.Snapshot().Editor.Name; got != "Rado" {
		t.Fatalf("expected Rado after backspace, got %q", got)
	}
	p.EditorCursorStart()
	p.AppendEditorChar("FM ")
	if got := p.Snapshot().Editor.Name; got != "FM Rado" {
		t.Fatalf("expected FM Rado after home insert, got %q", got)
	}
	p.EditorCursorEnd()
	p.AppendEditorChar("!")
	if got := p.Snapshot().Editor.Name; got != "FM Rado!" {
		t.Fatalf("expected FM Rado!, got %q", got)
	}
	p.ClearEditorField()
	if got := p.Snapshot().Editor.Name; got != "" {
		t.Fatalf("expected empty name after clear, got %q", got)
	}
}

func TestClearQueries(t *testing.T) {
	p := newTestPlayer(t)
	p.SearchMode = true
	p.SearchQuery = "jazz"
	p.ClearSearchQuery()
	if snap := p.Snapshot(); snap.SearchQuery != "" || snap.SearchResults != nil {
		t.Fatalf("search query not cleared: %+v", snap.SearchQuery)
	}

	p.LocalSearchMode = true
	p.LocalSearchQuery = "jazz"
	p.ClearLocalSearch()
	if p.LocalSearchQuery != "" {
		t.Fatalf("local search query not cleared: %q", p.LocalSearchQuery)
	}

	p.HistorySearchQuery = "artist"
	p.ClearHistorySearch()
	if p.HistorySearchQuery != "" || p.HistorySelectedIdx != 0 {
		t.Fatalf("history search not cleared: %q idx=%d", p.HistorySearchQuery, p.HistorySelectedIdx)
	}
}

func TestReloadCurrentM3UAndEditorCommand(t *testing.T) {
	p := newTestPlayer(t)
	if _, err := p.M3UEditorCommand(); err == nil {
		t.Fatal("expected error without an active M3U file")
	}

	dir := t.TempDir()
	playlist := filepath.Join(dir, "radio.m3u")
	if err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n#EXTINF:-1,Radio A\nhttp://a/1\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	if !p.LoadM3U(playlist) {
		t.Fatal("failed to load initial M3U")
	}

	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "vim -f")
	cmd, err := p.M3UEditorCommand()
	if err != nil || cmd == nil {
		t.Fatalf("expected editor command, got cmd=%v err=%v", cmd, err)
	}
	foundPath := false
	for _, arg := range cmd.Args {
		if arg == playlist {
			foundPath = true
			break
		}
	}
	if !foundPath {
		t.Fatalf("editor command does not reference playlist: %v", cmd.Args)
	}

	if err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n#EXTINF:-1,Radio A\nhttp://a/1\n#EXTINF:-1,Radio B\nhttp://b/2\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	if !p.ReloadCurrentM3U() {
		t.Fatal("failed to reload M3U")
	}
	snap := p.Snapshot()
	if len(snap.Stations) != 2 || snap.Stations[1].Name != "Radio B" {
		t.Fatalf("expected reloaded stations, got %+v", snap.Stations)
	}
}

func TestSearchTrackInBrowser(t *testing.T) {
	p := newTestPlayer(t)
	oldOpen := openURLFn
	t.Cleanup(func() { openURLFn = oldOpen })

	var opened string
	openURLFn = func(raw string) error {
		opened = raw
		return nil
	}
	p.SearchTrackInBrowser("Daft Punk - One More Time")
	if opened == "" {
		t.Fatal("browser non aperto")
	}
	u, err := url.Parse(opened)
	if err != nil || u.Host != "www.google.com" || u.Query().Get("q") != "Daft Punk - One More Time" {
		t.Fatalf("URL ricerca inatteso: %q (err=%v)", opened, err)
	}
}
