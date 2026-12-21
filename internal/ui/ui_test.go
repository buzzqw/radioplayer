package ui

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/buzzqw/radioplayer/internal/metadata"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/player"
	tea "github.com/charmbracelet/bubbletea"
)

func TestViewsRenderWithoutPanic(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State: models.PlayerState{
			Volume:              65,
			IsPlaying:           true,
			PlayingStationIndex: 0,
			StreamInfo: models.StreamInfo{
				Artist:       "Miles Davis",
				Song:         "So What",
				AudioBitrate: "320 kbps",
				Codec:        "MP3",
				BufferStatus: "100%",
			},
		},
		Stations: []models.RadioStation{
			{Name: "Jazz FM", URL: "http://jazz.example.com/live", Metadata: map[string]string{"group-title": "Jazz"}},
			{Name: "Rock Radio", URL: "http://rock.example.com/live", Metadata: map[string]string{"group-title": "Rock"}},
		},
		Theme:            "cyber",
		Favorites:        map[string]bool{"http://jazz.example.com/live": true},
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: true},
	}

	m := NewModel(p)

	// Wide split-pane
	m.width, m.height = 120, 38
	wide := m.View()
	if !strings.Contains(wide, "Jazz FM") || !strings.Contains(wide, "Dettagli") || !strings.Contains(wide, "Miles Davis") {
		t.Fatalf("unexpected wide view:\n%s", wide)
	}

	// Compact single-pane
	m.width, m.height = 80, 24
	compact := m.View()
	if !strings.Contains(compact, "Jazz FM") {
		t.Fatalf("unexpected compact view:\n%s", compact)
	}

	// Mini terminal
	m.width, m.height = 60, 16
	mini := m.View()
	if !strings.Contains(mini, "Jazz FM") {
		t.Fatalf("unexpected mini view:\n%s", mini)
	}

	// Overlays
	m.width, m.height = 100, 30
	p.ToggleHelp()
	if !strings.Contains(m.View(), "Aiuto") {
		t.Fatal("expected help overlay")
	}
	p.ToggleHelp()

	p.UpdateAvailable = true
	p.UpdateVersion = "v9.9.9"
	p.OpenUpdateOverlay()
	upd := m.View()
	if !strings.Contains(upd, "Aggiornamento") || !strings.Contains(upd, "v9.9.9") {
		t.Fatalf("expected update overlay, got:\n%s", upd)
	}
	p.CloseUpdateOverlay()

	p.EnterSearchMode()
	if !strings.Contains(m.View(), "RadioBrowser.info") {
		t.Fatal("expected search overlay")
	}
	p.ExitSearchMode()

	p.OpenGroupPicker()
	if !strings.Contains(m.View(), "Tutti i gruppi") {
		t.Fatal("expected group overlay")
	}
	p.CloseGroupPicker()

	// Standard 88x24 split-pane should show both panels and all key options
	m.width, m.height = 88, 24
	medium := m.View()
	if !strings.Contains(medium, "Dettagli") || !strings.Contains(medium, "Browser") || !strings.Contains(medium, "Esci") {
		t.Fatalf("expected split-pane and all options at 88x24:\n%s", medium)
	}
	if lines := len(strings.Split(medium, "\n")); lines > m.height {
		t.Fatalf("88x24 view exceeded height %d: got %d lines", m.height, lines)
	}

	// Narrow terminal with long names should never exceed m.height lines
	p.Stations[0].Name = strings.Repeat("VeryLongStationName_", 6)
	m.width, m.height = 48, 16
	narrowOut := m.View()
	if lines := len(strings.Split(narrowOut, "\n")); lines > m.height {
		t.Fatalf("narrow view exceeded height %d: got %d lines", m.height, lines)
	}

	// Matrix check: exact height across all common terminal sizes while playing
	sizes := [][2]int{{80, 24}, {88, 24}, {100, 26}, {110, 30}, {140, 40}}
	for _, sz := range sizes {
		m.width, m.height = sz[0], sz[1]
		out := m.View()
		gotLines := strings.Split(out, "\n")
		if len(gotLines) != m.height {
			t.Fatalf("size %dx%d: expected %d lines, got %d", sz[0], sz[1], m.height, len(gotLines))
		}
	}
}

func TestInteractiveKeysDoNotDeadlock(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State: models.PlayerState{
			Volume:              50,
			PlayingStationIndex: -1,
		},
		Stations: []models.RadioStation{
			{Name: "Station 1", URL: "http://one.example.com/live"},
			{Name: "Station 2", URL: "http://two.example.com/live"},
		},
		Favorites:        make(map[string]bool),
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: false},
	}

	pr, pw := io.Pipe()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- runWithOpts(p, false, tea.WithInput(pr), tea.WithOutput(&out))
	}()

	// Send Down arrow, '*', '?', '?', 'q'
	go func() {
		time.Sleep(50 * time.Millisecond)
		_, _ = pw.Write([]byte("\x1b[B")) // Down arrow -> select Station 2
		time.Sleep(30 * time.Millisecond)
		_, _ = pw.Write([]byte("*")) // Favorite Station 2
		time.Sleep(30 * time.Millisecond)
		_, _ = pw.Write([]byte("?")) // Open help
		time.Sleep(30 * time.Millisecond)
		_, _ = pw.Write([]byte("?")) // Close help
		time.Sleep(30 * time.Millisecond)
		_, _ = pw.Write([]byte("q")) // Quit
		_ = pw.Close()
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithOpts returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("BubbleTea event loop deadlocked on key input")
	}

	snap := p.Snapshot()
	if snap.State.SelectedStationIndex != 1 {
		t.Fatalf("expected Station 2 (index 1) selected, got %d", snap.State.SelectedStationIndex)
	}
	if !snap.Favorites["http://two.example.com/live"] {
		t.Fatalf("expected Station 2 favorited")
	}
}

func TestNoEmojiAndNoAnimationRender(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State: models.PlayerState{
			Volume:              65,
			IsPlaying:           true,
			PlayingStationIndex: 0,
			StreamInfo:          models.StreamInfo{Artist: "Miles", Song: "So What"},
		},
		Stations:         []models.RadioStation{{Name: "Jazz FM", URL: "http://jazz.example.com/live"}},
		Theme:            "contrast",
		Favorites:        map[string]bool{},
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: true, NoEmoji: true, NoAnimation: true, NoMouse: true},
	}
	m := NewModel(p)
	m.width, m.height = 110, 30
	out := m.View()
	if lines := len(strings.Split(out, "\n")); lines != m.height {
		t.Fatalf("expected %d lines, got %d", m.height, lines)
	}
	if !strings.Contains(out, "Dettagli selezione") || !strings.Contains(out, "Jazz FM") {
		t.Fatalf("unexpected view without emoji:\n%s", out)
	}
	for _, r := range out {
		if _, mapped := emojiASCII[r]; mapped && r != '▏' {
			t.Fatalf("emoji %q not stripped from --no-emoji view", r)
		}
		if r >= 0x1F000 {
			t.Fatalf("emoji %q not stripped from --no-emoji view", r)
		}
	}
	// The static equalizer must not change between renders.
	if renderEqualizer(false) != renderEqualizer(false) {
		t.Fatal("static equalizer should be stable with animation disabled")
	}
}

func TestHelpScrollAndHintToggle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State:            models.PlayerState{Volume: 50, PlayingStationIndex: -1},
		Stations:         []models.RadioStation{{Name: "Jazz FM", URL: "http://jazz.example.com/live"}},
		Favorites:        map[string]bool{},
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: true},
	}
	m := NewModel(p)
	m.width, m.height = 100, 24
	p.ToggleHelp()
	first := m.View()
	m.handleKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.helpScroll == 0 {
		t.Fatal("expected help page down to scroll")
	}
	if m.View() == first {
		t.Fatal("expected scrolled help view to change")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if p.Snapshot().ShowHelpOverlay || m.helpScroll != 0 {
		t.Fatal("expected help to close and scroll to reset")
	}
	mainView := m.View()
	for _, label := range []string{"Play/Pausa", "Browser", "Cronologia", "Aggiungi/Mod", "Solo preferiti", "Rimuovi/Annulla", "Registra", "Riconn.", "Aiuto", "Esci"} {
		if !strings.Contains(mainView, label) {
			t.Fatalf("expected all shortcuts visible in main view, missing %q:\n%s", label, mainView)
		}
	}
}

func TestHelpWideUsesTwoColumnsWithAllSections(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State:            models.PlayerState{Volume: 50, PlayingStationIndex: -1},
		Stations:         []models.RadioStation{{Name: "Jazz FM", URL: "http://jazz.example.com/live"}},
		Favorites:        map[string]bool{},
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: true},
	}
	m := NewModel(p)
	m.width, m.height = 110, 30
	p.ToggleHelp()
	out := m.View()
	for _, want := range []string{"Riproduzione", "Navigazione", "Playlist e ricerca", "Vista e strumenti", "│"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help view manca %q:\n%s", want, out)
		}
	}
	if lines := len(strings.Split(out, "\n")); lines != m.height {
		t.Fatalf("expected %d lines, got %d", m.height, lines)
	}
	if strings.Contains(out, "[1–") {
		t.Fatalf("la guida a 110x30 non dovrebbe richiedere scroll:\n%s", out)
	}
}

func TestBrowseSearchAllowsPAndShowsSelectedURL(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State:             models.PlayerState{Volume: 50, PlayingStationIndex: -1},
		Stations:          []models.RadioStation{{Name: "Local", URL: "http://local.example.com/live"}},
		Favorites:         map[string]bool{},
		SessionStartTime:  time.Now(),
		Options:           player.Options{Color: false},
		SearchMode:        true,
		SearchQuery:       "radio",
		SearchOrder:       "votes",
		SearchSelectedIdx: 0,
		SearchResults: []models.RadioStation{
			{Name: "P Radio One", URL: "http://first.example.com/stream"},
			{Name: "Second Radio", URL: "http://second.example.com/stream"},
		},
	}
	m := NewModel(p)
	m.width, m.height = 100, 30

	out := m.View()
	if !strings.Contains(out, "http://first.example.com/stream") {
		t.Fatalf("expected selected station URL in browse view:\n%s", out)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	out = m.View()
	if !strings.Contains(out, "http://second.example.com/stream") || strings.Contains(out, "http://first.example.com/stream") {
		t.Fatalf("expected URL to follow selection:\n%s", out)
	}

	// Typing 'p' must edit the query, not start playback preview.
	p.SearchQuery = ""
	p.SearchResults = nil
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if got := p.Snapshot().SearchQuery; got != "p" {
		t.Fatalf("typing p in browse should append to query, got %q", got)
	}
	p.ExitSearchMode()
}

func TestBrowseKeyEOpensM3UEditorAndReloads(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "vim")

	playlist := filepath.Join(t.TempDir(), "radio.m3u")
	if err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n#EXTINF:-1,Radio A\nhttp://a.example.com/live\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &player.RadioPlayer{
		State:            models.PlayerState{Volume: 50, PlayingStationIndex: -1},
		Favorites:        map[string]bool{},
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: false},
	}
	if !p.LoadM3U(playlist) {
		t.Fatal("failed to load M3U")
	}
	p.EnterSearchMode()
	p.SearchMode = true
	p.SearchQuery = "test"

	m := NewModel(p)
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'E'}})
	if m.pendingCmd == nil {
		t.Fatal("E in Browse should schedule opening the M3U editor")
	}
	if got := p.Snapshot().SearchQuery; got != "test" {
		t.Fatalf("E must not edit the search query, got %q", got)
	}

	if err := os.WriteFile(playlist, []byte(
		"#EXTM3U\n#EXTINF:-1,Radio A\nhttp://a.example.com/live\n#EXTINF:-1,Radio B\nhttp://b.example.com/live\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _ = m.Update(editorDoneMsg{})
	snap := p.Snapshot()
	if len(snap.Stations) != 2 || snap.Stations[1].Name != "Radio B" {
		t.Fatalf("expected M3U reload after editor closes, got %+v", snap.Stations)
	}
	if !snap.SearchMode {
		t.Fatal("Browse should remain open after editing the M3U")
	}
	p.ExitSearchMode()
}

func TestRecentTracksKeyboardAndMouseSelection(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State:            models.PlayerState{Volume: 50, PlayingStationIndex: -1},
		Stations:         []models.RadioStation{{Name: "Jazz FM", URL: "http://jazz.example.com/live"}},
		Favorites:        map[string]bool{},
		History:          metadata.NewHistory(10),
		SessionStartTime: time.Now(),
		Options:          player.Options{Color: true},
	}
	p.History.Add("Artist One", "Song One", "Jazz FM")
	p.History.Add("Artist Two", "Song Two", "Jazz FM")
	m := NewModel(p)
	m.width, m.height = 120, 36

	m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if !m.recentFocus || m.recentIndex != 0 {
		t.Fatalf("Tab should focus newest recent track: focus=%v idx=%d", m.recentFocus, m.recentIndex)
	}
	if view := m.View(); !strings.Contains(view, "[↑/↓ ↵]") {
		t.Fatalf("expected recent focus hint in view:\n%s", view)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if m.recentIndex != 1 {
		t.Fatalf("Down should select older track, got idx=%d", m.recentIndex)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if m.recentFocus {
		t.Fatal("Esc should leave recent focus")
	}

	// Click the newest row of the recent feed in the right panel.
	_, _, _, bodyH, _, leftW, _ := m.mainGeometry(p.Snapshot())
	inspectorH, _ := inspectorFeedHeights(bodyH)
	m.handleMouse(tea.MouseMsg{
		X:      leftW + 3,
		Y:      8 + inspectorH + 1,
		Action: tea.MouseActionPress,
		Button: tea.MouseButtonLeft,
	})
	if !m.recentFocus || m.recentIndex != 0 {
		t.Fatalf("click on recent feed should select newest track: focus=%v idx=%d", m.recentFocus, m.recentIndex)
	}
}
