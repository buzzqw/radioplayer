package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/player"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// RefreshMsg triggers a re-render in the BubbleTea loop.
type RefreshMsg struct{}

type tickMsg time.Time

// editorDoneMsg is delivered after the external M3U editor exits.
type editorDoneMsg struct {
	err error
}

// Model implements tea.Model for RadioPlayer.
type Model struct {
	player      *player.RadioPlayer
	width       int
	height      int
	helpScroll  int
	noEmoji     bool
	noAnimation bool
	lastClickAt time.Time
	lastClickID int
	now         func() time.Time
	recentFocus bool
	recentIndex int
	pendingCmd  tea.Cmd
}

// NewModel creates a BubbleTea Model wrapping p.
func NewModel(p *player.RadioPlayer) Model {
	return Model{
		player:      p,
		width:       minPreferredCols,
		height:      minPreferredRows,
		noEmoji:     p.Options.NoEmoji,
		noAnimation: p.Options.NoAnimation,
		lastClickID: -1,
		now:         time.Now,
	}
}

func (m Model) recentVisibleCount(snap player.Snapshot) int {
	_, _, _, bodyH, _, _, isSplit := m.mainGeometry(snap)
	if !isSplit || len(snap.RecentHistory) == 0 {
		return 0
	}
	_, feedH := inspectorFeedHeights(bodyH)
	if feedH < 3 {
		return 0
	}
	return minInt(len(snap.RecentHistory), maxInt(1, feedH-2))
}

func (m *Model) openRecentSelection(snap player.Snapshot) {
	maxItems := m.recentVisibleCount(snap)
	if maxItems <= 0 {
		return
	}
	idx := m.recentIndex
	if idx < 0 {
		idx = 0
	}
	if idx >= maxItems {
		idx = maxItems - 1
	}
	e := snap.RecentHistory[len(snap.RecentHistory)-1-idx]
	query := strings.TrimSpace(e.Song)
	if artist := strings.TrimSpace(e.Artist); artist != "" {
		if query != "" {
			query = artist + " - " + query
		} else {
			query = artist
		}
	}
	m.player.SearchTrackInBrowser(query)
}

func (m Model) nowTime() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// Run starts the BubbleTea TUI blocking until exit.
func Run(p *player.RadioPlayer, color bool) error {
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if !p.Options.NoMouse {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	return runWithOpts(p, color, opts...)
}

func runWithOpts(p *player.RadioPlayer, color bool, extraOpts ...tea.ProgramOption) error {
	if !color {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	prog := tea.NewProgram(NewModel(p), extraOpts...)

	// Coalesce refresh signals on a buffered channel so notifyUI() never blocks
	// inside BubbleTea's Update() goroutine (prog.Send uses an unbuffered channel).
	refreshCh := make(chan struct{}, 1)
	stopPump := make(chan struct{})
	defer close(stopPump)

	go func() {
		for {
			select {
			case <-stopPump:
				return
			case <-refreshCh:
				prog.Send(RefreshMsg{})
			}
		}
	}()

	p.SetCallbacks(
		func() {
			select {
			case refreshCh <- struct{}{}:
			default:
			}
		},
		func() {
			go prog.Quit()
		},
	)
	_, err := prog.Run()
	return err
}

func tickCmd(fast bool) tea.Cmd {
	interval := 500 * time.Millisecond
	if fast {
		interval = 160 * time.Millisecond
	}
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(false), tea.SetWindowTitle("RadioPlayer"))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		nw := maxInt(40, msg.Width)
		nh := maxInt(10, msg.Height)
		changed := nw != m.width || nh != m.height
		m.width = nw
		m.height = nh
		if changed {
			return m, tea.ClearScreen
		}
		return m, nil

	case RefreshMsg:
		return m, nil

	case editorDoneMsg:
		m.player.ReloadCurrentM3U()
		if msg.err != nil {
			m.player.ShowTempMessage("❌ Editor: " + msg.err.Error())
		}
		return m, nil

	case tickMsg:
		m.player.ExpireTempMessage()
		m.player.CheckSleepTimer()
		return m, tickCmd(m.player.IsAnimating() && !m.noAnimation)

	case tea.MouseMsg:
		m.handleMouse(msg)
		return m, nil

	case tea.KeyMsg:
		if m.handleKey(msg) {
			return m, tea.Quit
		}
		cmd := m.pendingCmd
		m.pendingCmd = nil
		return m, cmd
	}
	return m, nil
}

func (m *Model) handleMouse(msg tea.MouseMsg) {
	snap := m.player.Snapshot()

	// Scroll wheel works across main view and overlays
	if msg.Button == tea.MouseButtonWheelUp {
		switch {
		case snap.SearchMode:
			m.player.MoveSearchSelection(-1)
		case snap.ShowGroupOverlay:
			m.player.MoveGroupSelection(-1)
		case snap.ShowPlaylistOverlay:
			m.player.MovePlaylistSelection(-1)
		case snap.ShowAudioDevOverlay:
			m.player.MoveAudioDeviceSelection(-1)
		case snap.ShowUpdateOverlay:
			m.player.MoveUpdateSelection(-1)
		case snap.ShowHistoryOverlay:
			m.player.MoveHistorySelection(-1)
		default:
			m.player.ChangeSelection(-1)
		}
		return
	}
	if msg.Button == tea.MouseButtonWheelDown {
		switch {
		case snap.SearchMode:
			m.player.MoveSearchSelection(1)
		case snap.ShowGroupOverlay:
			m.player.MoveGroupSelection(1)
		case snap.ShowPlaylistOverlay:
			m.player.MovePlaylistSelection(1)
		case snap.ShowAudioDevOverlay:
			m.player.MoveAudioDeviceSelection(1)
		case snap.ShowUpdateOverlay:
			m.player.MoveUpdateSelection(1)
		case snap.ShowHistoryOverlay:
			m.player.MoveHistorySelection(1)
		default:
			m.player.ChangeSelection(1)
		}
		return
	}

	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return
	}

	// Click in Playlist Overlay
	if snap.ShowPlaylistOverlay {
		bodyH := maxInt(5, m.height-4)
		nVisible := maxInt(1, bodyH-2)
		total := len(snap.PlaylistChoices)
		start := maxInt(0, snap.PlaylistOverlayIdx-nVisible/2)
		if start+nVisible > total {
			start = maxInt(0, total-nVisible)
		}
		rowY := msg.Y - 4
		if rowY >= 0 && rowY < nVisible {
			idx := start + rowY
			if idx >= 0 && idx < total {
				if idx == snap.PlaylistOverlayIdx {
					m.player.ConfirmPlaylistSelection()
				} else {
					m.player.MovePlaylistSelection(idx - snap.PlaylistOverlayIdx)
				}
			}
		}
		return
	}

	// Click in Audio Device Overlay
	if snap.ShowAudioDevOverlay {
		bodyH := maxInt(5, m.height-4)
		nVisible := maxInt(1, bodyH-2)
		total := len(snap.AudioDeviceChoices)
		start := maxInt(0, snap.AudioDevOverlayIdx-nVisible/2)
		if start+nVisible > total {
			start = maxInt(0, total-nVisible)
		}
		rowY := msg.Y - 4
		if rowY >= 0 && rowY < nVisible {
			idx := start + rowY
			if idx >= 0 && idx < total {
				if idx == snap.AudioDevOverlayIdx {
					m.player.ConfirmAudioDeviceSelection()
				} else {
					m.player.MoveAudioDeviceSelection(idx - snap.AudioDevOverlayIdx)
				}
			}
		}
		return
	}

	// Click in History Overlay
	if snap.ShowHistoryOverlay {
		bodyH := maxInt(5, m.height-4)
		nVisible := maxInt(1, bodyH-3)
		total := len(snap.HistoryEntries)
		start := maxInt(0, snap.HistorySelectedIdx-nVisible/2)
		if start+nVisible > total {
			start = maxInt(0, total-nVisible)
		}
		rowY := msg.Y - 5
		if rowY >= 0 && rowY < nVisible {
			idx := start + rowY
			if idx >= 0 && idx < total {
				if idx == snap.HistorySelectedIdx {
					m.player.TuneSelectedHistoryStation()
				} else {
					m.player.MoveHistorySelection(idx - snap.HistorySelectedIdx)
				}
			}
		}
		return
	}

	// Click in Group Overlay
	if snap.ShowGroupOverlay {
		// Header = 3 lines, top border = 1 -> row 0 starts at Y = 4
		bodyH := maxInt(5, m.height-4)
		nVisible := maxInt(1, bodyH-2)
		totalChoices := 1 + len(snap.AvailableGroups)
		start := maxInt(0, snap.GroupOverlayIdx-nVisible/2)
		if start+nVisible > totalChoices {
			start = maxInt(0, totalChoices-nVisible)
		}
		rowY := msg.Y - 4
		if rowY >= 0 && rowY < nVisible {
			idx := start + rowY
			if idx >= 0 && idx < totalChoices {
				if idx == snap.GroupOverlayIdx {
					m.player.ConfirmGroupSelection()
				} else {
					m.player.SelectGroupByIndex(idx)
				}
			}
		}
		return
	}

	// Click in RadioBrowser Search results
	if snap.SearchMode && len(snap.SearchResults) > 0 && !snap.SearchLoading {
		// Header(3) + SearchInput(3) + ResultsTopBorder(1) + TableHeader(1) = Y 8
		resultsHeight := maxInt(5, m.height-9)
		nVisible := maxInt(1, resultsHeight-4)
		start := maxInt(0, snap.SearchSelectedIdx-nVisible/2)
		if start+nVisible > len(snap.SearchResults) {
			start = maxInt(0, len(snap.SearchResults)-nVisible)
		}
		rowIdx := msg.Y - 8
		if rowIdx >= 0 && rowIdx < nVisible {
			idx := start + rowIdx
			if idx >= 0 && idx < len(snap.SearchResults) {
				if idx == snap.SearchSelectedIdx {
					m.player.PlaySelectedSearchPreview()
				} else {
					m.player.SelectSearchByIndex(idx)
				}
			}
		}
		return
	}

	// Click in Main View Stations list / Recent tracks panel
	if !snap.ShowHelpOverlay && !snap.ShowHistoryOverlay && !snap.ShowUpdateOverlay {
		_, _, _, stationsH, _, leftW, isSplit := m.mainGeometry(snap)
		if isSplit && msg.X >= leftW {
			inspectorH, _ := inspectorFeedHeights(stationsH)
			maxItems := m.recentVisibleCount(snap)
			rowY := msg.Y - (8 + inspectorH + 1)
			if rowY >= 0 && rowY < maxItems {
				now := m.nowTime()
				clickID := -(rowY + 1)
				doubleClick := clickID == m.lastClickID && now.Sub(m.lastClickAt) < 400*time.Millisecond
				m.recentFocus = true
				m.recentIndex = rowY
				if doubleClick {
					m.openRecentSelection(snap)
					m.lastClickID = -1
				} else {
					m.lastClickID = clickID
					m.lastClickAt = now
				}
			}
			return
		}
		m.recentFocus = false
		m.recentIndex = 0
		// Header(3) + NowPlaying(5) + StationsTopBorder(1) = Y 9
		rowY := msg.Y - 9
		visibleRows := maxInt(3, stationsH-2)
		if rowY < 0 || rowY >= visibleRows {
			return
		}
		selectedPos := snap.FilteredPositions[snap.State.SelectedStationIndex]
		_, _, rows := buildStationRows(snap.VisibleEntries, selectedPos, visibleRows)

		curLine := 0
		for _, r := range rows {
			if r.newGroup {
				if curLine == rowY {
					return // clicked on group header
				}
				curLine++
			}
			if curLine == rowY {
				idx := r.entry.GlobalIndex
				now := m.nowTime()
				doubleClick := idx == m.lastClickID && now.Sub(m.lastClickAt) < 400*time.Millisecond
				if doubleClick && idx == snap.State.SelectedStationIndex {
					m.player.TogglePlayPause()
					m.lastClickID = -1
				} else {
					if idx != snap.State.SelectedStationIndex {
						m.player.SelectStationByGlobalIndex(idx)
					}
					m.lastClickID = idx
					m.lastClickAt = now
				}
				return
			}
			curLine++
		}
	}
}

// handleKey processes keyboard input and returns true if the program should quit.
func (m *Model) handleKey(msg tea.KeyMsg) bool {
	keyStr := msg.String()

	if keyStr == "ctrl+c" {
		return true
	}

	snap := m.player.Snapshot()

	if m.player.HasPendingDelete() && strings.ToLower(keyStr) != "d" {
		if keyStr == "esc" {
			m.player.CancelPendingDelete(true)
			return false
		}
		m.player.CancelPendingDelete(false)
	}

	// 0. Station Editor Modal
	if snap.Editor.Active {
		switch keyStr {
		case "esc":
			m.player.CloseStationEditor()
		case "tab", "down":
			m.player.MoveEditorField(1)
		case "shift+tab", "up":
			m.player.MoveEditorField(-1)
		case "left":
			m.player.MoveEditorCursor(-1)
		case "right":
			m.player.MoveEditorCursor(1)
		case "home", "ctrl+a":
			m.player.EditorCursorStart()
		case "end", "ctrl+e":
			m.player.EditorCursorEnd()
		case "delete":
			m.player.DeleteEditorChar()
		case "ctrl+u":
			m.player.ClearEditorField()
		case "enter":
			m.player.SaveStationEditor()
		case "backspace":
			m.player.BackspaceEditorChar()
		default:
			if msg.Type == tea.KeySpace {
				m.player.AppendEditorChar(" ")
			} else if len(msg.Runes) > 0 {
				var sb strings.Builder
				for _, r := range msg.Runes {
					if r >= 32 {
						sb.WriteRune(r)
					}
				}
				if sb.Len() > 0 {
					m.player.AppendEditorChar(sb.String())
				}
			}
		}
		return false
	}

	// 1. RadioBrowser search mode
	if snap.SearchMode {
		switch keyStr {
		case "esc":
			m.player.ExitSearchMode()
		case "f1":
			m.player.FetchSearchRanking("votes")
		case "f2":
			m.player.FetchSearchRanking("clickcount")
		case "f3":
			m.player.FetchSearchRanking("clicktrend")
		case "up":
			m.player.MoveSearchSelection(-1)
		case "down":
			m.player.MoveSearchSelection(1)
		case "pgup":
			m.player.MoveSearchSelection(-10)
		case "pgdown":
			m.player.MoveSearchSelection(10)
		case "tab":
			m.player.LoadMoreSearch()
		case "enter":
			m.player.AddSelectedSearchStation()
		case "ctrl+p":
			m.player.PlaySelectedSearchPreview()
		case "E":
			cmd, err := m.player.M3UEditorCommand()
			if err != nil {
				m.player.ShowTempMessage("❌ " + err.Error())
			} else {
				m.pendingCmd = tea.ExecProcess(cmd, func(err error) tea.Msg {
					return editorDoneMsg{err: err}
				})
			}
		case "backspace":
			m.player.BackspaceSearchQuery()
		case "ctrl+u":
			m.player.ClearSearchQuery()
		default:
			if msg.Type == tea.KeySpace {
				m.player.AppendSearchQuery(" ")
			} else if len(msg.Runes) > 0 {
				var sb strings.Builder
				for _, r := range msg.Runes {
					if unicode.IsPrint(r) {
						sb.WriteRune(r)
					}
				}
				if sb.Len() > 0 {
					m.player.AppendSearchQuery(sb.String())
				}
			}
		}
		return false
	}

	// 2. Smart search mode ('/' — local multi-token + inline RadioBrowser discoveries)
	if snap.LocalSearchMode {
		switch keyStr {
		case "esc":
			m.player.ExitLocalSearchMode()
		case "enter":
			m.player.ActivateLocalSearchSelection()
		case "tab":
			m.player.AddInlineDiscoveryToM3U()
		case "backspace":
			m.player.BackspaceLocalSearch()
		case "ctrl+u":
			m.player.ClearLocalSearch()
		case "up":
			m.player.MoveLocalOrInlineSelection(-1)
		case "down":
			m.player.MoveLocalOrInlineSelection(1)
		case "pgup":
			m.player.MoveLocalOrInlineSelection(-5)
		case "pgdown":
			m.player.MoveLocalOrInlineSelection(5)
		default:
			if msg.Type == tea.KeySpace {
				m.player.AppendLocalSearch(" ")
			} else if len(msg.Runes) > 0 {
				var sb strings.Builder
				for _, r := range msg.Runes {
					if unicode.IsPrint(r) {
						sb.WriteRune(r)
					}
				}
				if sb.Len() > 0 {
					m.player.AppendLocalSearch(sb.String())
				}
			}
		}
		return false
	}

	// 3. Number input mode
	if snap.NumberInputMode {
		switch keyStr {
		case "enter":
			buf := snap.NumberBuffer
			m.player.SetNumberInput(false, "")
			if buf != "" {
				if n, err := strconv.Atoi(buf); err == nil {
					m.player.SelectByNumber(n)
				}
			}
		case "esc":
			m.player.SetNumberInput(false, "")
		case "backspace":
			if len(snap.NumberBuffer) > 0 {
				m.player.SetNumberInput(true, snap.NumberBuffer[:len(snap.NumberBuffer)-1])
			}
		default:
			var digits strings.Builder
			for _, r := range msg.Runes {
				if unicode.IsDigit(r) {
					digits.WriteRune(r)
				}
			}
			if digits.Len() > 0 {
				m.player.SetNumberInput(true, snap.NumberBuffer+digits.String())
			}
		}
		return false
	}

	// 4. Jump-to-letter mode
	if snap.JumpInputMode {
		if len(msg.Runes) == 1 && unicode.IsLetter(msg.Runes[0]) {
			m.player.JumpToLetter(string(msg.Runes[0]))
		}
		m.player.SetJumpInput(false)
		return false
	}

	// 5. Overlays
	if snap.ShowUpdateOverlay {
		switch keyStr {
		case "esc", "U":
			m.player.CloseUpdateOverlay()
		case "up":
			m.player.MoveUpdateSelection(-1)
		case "down":
			m.player.MoveUpdateSelection(1)
		case "enter":
			m.player.ConfirmUpdateSelection()
		}
		return false
	}

	if snap.ShowGroupOverlay {
		switch keyStr {
		case "esc", "g", "G":
			m.player.CloseGroupPicker()
		case "up":
			m.player.MoveGroupSelection(-1)
		case "down":
			m.player.MoveGroupSelection(1)
		case "pgup":
			m.player.MoveGroupSelection(-5)
		case "pgdown":
			m.player.MoveGroupSelection(5)
		case "enter":
			m.player.ConfirmGroupSelection()
		}
		return false
	}

	if snap.ShowPlaylistOverlay {
		switch keyStr {
		case "esc", "o":
			m.player.ClosePlaylistPicker()
		case "up":
			m.player.MovePlaylistSelection(-1)
		case "down":
			m.player.MovePlaylistSelection(1)
		case "enter":
			m.player.ConfirmPlaylistSelection()
		}
		return false
	}

	if snap.ShowAudioDevOverlay {
		switch keyStr {
		case "esc", "O":
			m.player.CloseAudioDevicePicker()
		case "up":
			m.player.MoveAudioDeviceSelection(-1)
		case "down":
			m.player.MoveAudioDeviceSelection(1)
		case "pgup":
			m.player.MoveAudioDeviceSelection(-5)
		case "pgdown":
			m.player.MoveAudioDeviceSelection(5)
		case "enter":
			m.player.ConfirmAudioDeviceSelection()
		}
		return false
	}

	if snap.ShowHelpOverlay {
		visible := m.helpVisibleLines()
		total := m.helpTotalLines()
		maxScroll := maxInt(0, total-visible)
		switch keyStr {
		case "esc", "?":
			m.player.ToggleHelp()
			m.helpScroll = 0
		case "up", "k":
			m.helpScroll = maxInt(0, m.helpScroll-1)
		case "down", "j":
			m.helpScroll = minInt(maxScroll, m.helpScroll+1)
		case "pgup":
			m.helpScroll = maxInt(0, m.helpScroll-visible)
		case "pgdown":
			m.helpScroll = minInt(maxScroll, m.helpScroll+visible)
		case "home":
			m.helpScroll = 0
		case "end":
			m.helpScroll = maxScroll
		}
		return false
	}

	if snap.ShowHistoryOverlay {
		if snap.HistorySearchMode {
			switch keyStr {
			case "esc":
				m.player.SetHistorySearchMode(false)
			case "enter":
				m.player.TuneSelectedHistoryStation()
			case "backspace":
				m.player.BackspaceHistorySearch()
			case "ctrl+u":
				m.player.ClearHistorySearch()
			case "up":
				m.player.MoveHistorySelection(-1)
			case "down":
				m.player.MoveHistorySelection(1)
			default:
				if msg.Type == tea.KeySpace {
					m.player.AppendHistorySearch(" ")
				} else if len(msg.Runes) > 0 {
					var sb strings.Builder
					for _, r := range msg.Runes {
						if unicode.IsPrint(r) {
							sb.WriteRune(r)
						}
					}
					if sb.Len() > 0 {
						m.player.AppendHistorySearch(sb.String())
					}
				}
			}
			return false
		}
		switch keyStr {
		case "esc", "h", "H":
			m.player.ToggleHistory()
		case "/":
			m.player.SetHistorySearchMode(true)
		case "up":
			m.player.MoveHistorySelection(-1)
		case "down":
			m.player.MoveHistorySelection(1)
		case "pgup":
			m.player.MoveHistorySelection(-5)
		case "pgdown":
			m.player.MoveHistorySelection(5)
		case "enter":
			m.player.TuneSelectedHistoryStation()
		}
		return false
	}

	if m.recentFocus {
		maxItems := m.recentVisibleCount(snap)
		if maxItems <= 0 {
			m.recentFocus = false
			m.recentIndex = 0
		} else {
			if m.recentIndex >= maxItems {
				m.recentIndex = maxItems - 1
			}
			switch keyStr {
			case "up", "shift+tab":
				m.recentIndex = (m.recentIndex - 1 + maxItems) % maxItems
				return false
			case "down", "tab":
				m.recentIndex = (m.recentIndex + 1) % maxItems
				return false
			case "enter":
				m.openRecentSelection(snap)
				return false
			case "esc":
				m.recentFocus = false
				m.recentIndex = 0
				return false
			}
			// Any other key leaves the recent feed focus and is handled normally.
			m.recentFocus = false
			m.recentIndex = 0
		}
	}

	// 6. Normal mode keybindings
	switch keyStr {
	case "q", "Q":
		return true
	case "tab":
		if maxItems := m.recentVisibleCount(snap); maxItems > 0 {
			m.recentFocus = true
			m.recentIndex = 0
		}
	case "shift+tab":
		if maxItems := m.recentVisibleCount(snap); maxItems > 0 {
			m.recentFocus = true
			m.recentIndex = maxItems - 1
		}
	case "p", "P", " ", "enter":
		m.player.TogglePlayPause()
	case "x", "X":
		m.player.StopPlayback()
	case "n":
		m.player.NextStation(1)
	case "N":
		m.player.NextStation(-1)
	case "m", "M":
		m.player.ToggleMute()
	case "+", "=":
		m.player.ChangeVolume(5)
	case "-", "_":
		m.player.ChangeVolume(-5)
	case "up":
		m.player.ChangeSelection(-1)
	case "down":
		m.player.ChangeSelection(1)
	case "shift+up":
		m.player.MoveSelectedStation(-1)
	case "shift+down":
		m.player.MoveSelectedStation(1)
	case "pgup":
		m.player.ChangeSelection(-5)
	case "pgdown":
		m.player.ChangeSelection(5)
	case "home":
		m.player.SelectFirstOrLast(true)
	case "end":
		m.player.SelectFirstOrLast(false)
	case "t":
		m.player.ToggleNotifications()
	case "T":
		m.player.CycleTheme()
	case "l", "L":
		m.player.ToggleLogging()
	case "r", "R":
		m.player.ToggleRecording()
	case "s", "S":
		m.player.ExportHistory()
	case "h", "H":
		m.player.ToggleHistory()
	case "b", "B":
		m.player.EnterSearchMode()
	case "G":
		m.player.CycleGroupFilter()
	case "g":
		m.player.OpenGroupPicker()
	case "*":
		m.player.ToggleFavorite()
	case "f", "F":
		m.player.ToggleFavoritesOnly()
	case "esc":
		m.player.ClearFiltersIfActive()
	case "d", "D":
		m.player.RemoveSelectedStation()
	case "u", "U":
		if keyStr == "U" {
			m.player.OpenUpdateOverlay()
		} else {
			m.player.UndoDelete()
		}
	case "/":
		m.player.EnterLocalSearchMode()
	case "e":
		m.player.CycleEQ()
	case "E":
		m.player.OpenEditStation()
	case "a":
		m.player.OpenAddStation()
	case "A":
		m.player.ToggleAutoReconnect()
	case "o":
		m.player.OpenPlaylistPicker()
	case "O":
		m.player.OpenAudioDevicePicker()
	case "C":
		m.player.StartHealthCheck()
	case "z", "Z":
		m.player.CycleSleepTimer()
	case "?":
		if !snap.ShowHelpOverlay {
			m.helpScroll = 0
		}
		m.player.ToggleHelp()
	case "j", "J":
		m.player.SetJumpInput(true)
	default:
		if len(msg.Runes) == 1 {
			r := msg.Runes[0]
			if unicode.IsDigit(r) {
				m.player.SetNumberInput(true, string(r))
			} else if unicode.IsLetter(r) {
				m.player.JumpToLetter(string(r))
			}
		}
	}
	return false
}

// View renders the current UI screen.
func (m Model) View() string {
	out := m.renderView()
	if m.noEmoji {
		out = stripEmoji(out)
	}
	return out
}

func (m Model) renderView() string {
	snap := m.player.Snapshot()
	applyTheme(snap.Theme)

	if snap.Editor.Active {
		return m.renderEditor(snap)
	}
	if snap.ShowUpdateOverlay {
		return m.renderUpdate(snap)
	}
	if snap.ShowPlaylistOverlay {
		return m.renderPlaylists(snap)
	}
	if snap.ShowAudioDevOverlay {
		return m.renderAudioDevices(snap)
	}
	if snap.SearchMode {
		return m.renderSearch(snap)
	}
	if snap.ShowGroupOverlay {
		return m.renderGroups(snap)
	}
	if snap.ShowHistoryOverlay {
		return m.renderHistory(snap)
	}
	if snap.ShowHelpOverlay {
		return m.renderHelp(snap)
	}
	return m.renderMain(snap)
}

// Modern color palette
var (
	colCyan    = lipgloss.Color("#38BDF8")
	colViolet  = lipgloss.Color("#A78BFA")
	colEmerald = lipgloss.Color("#34D399")
	colAmber   = lipgloss.Color("#FBBF24")
	colRose    = lipgloss.Color("#FB7185")
	colSlate   = lipgloss.Color("#64748B")
	colBorder  = lipgloss.Color("#334155")
	colSelect  = lipgloss.Color("#312E81")
	colWhite   = lipgloss.Color("#F8FAFC")
	colMuted   = lipgloss.Color("#94A3B8")

	stBrand       = lipgloss.NewStyle().Foreground(lipgloss.Color("#0F172A")).Background(colCyan).Bold(true).Padding(0, 1)
	stVerPill     = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	stCyanBold    = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	stCyan        = lipgloss.NewStyle().Foreground(colCyan)
	stVioletBold  = lipgloss.NewStyle().Foreground(colViolet).Bold(true)
	stViolet      = lipgloss.NewStyle().Foreground(colViolet)
	stEmeraldBold = lipgloss.NewStyle().Foreground(colEmerald).Bold(true)
	stEmerald     = lipgloss.NewStyle().Foreground(colEmerald)
	stAmberBold   = lipgloss.NewStyle().Foreground(colAmber).Bold(true)
	stAmber       = lipgloss.NewStyle().Foreground(colAmber)
	stRoseBold    = lipgloss.NewStyle().Foreground(colRose).Bold(true)
	stRose        = lipgloss.NewStyle().Foreground(colRose)
	stWhiteBold   = lipgloss.NewStyle().Foreground(colWhite).Bold(true)
	stWhite       = lipgloss.NewStyle().Foreground(colWhite)
	stMuted       = lipgloss.NewStyle().Foreground(colMuted)
	stDim         = lipgloss.NewStyle().Foreground(colSlate)
	stDimItalic   = lipgloss.NewStyle().Foreground(colSlate).Italic(true)

	stPillLive   = lipgloss.NewStyle().Foreground(lipgloss.Color("#052E16")).Background(colEmerald).Bold(true).Padding(0, 1)
	stPillPaused = lipgloss.NewStyle().Foreground(lipgloss.Color("#451A03")).Background(colAmber).Bold(true).Padding(0, 1)
	stPillStop   = lipgloss.NewStyle().Foreground(lipgloss.Color("#4C0519")).Background(colRose).Bold(true).Padding(0, 1)
	stPillRec    = lipgloss.NewStyle().Foreground(colWhite).Background(lipgloss.Color("#E11D48")).Bold(true).Padding(0, 1)
	stKeyCap     = lipgloss.NewStyle().Foreground(colCyan).Background(lipgloss.Color("#1E293B")).Bold(true).Padding(0, 1)
	stSelectRow  = lipgloss.NewStyle().Foreground(colWhite).Background(colSelect).Bold(true)
	stTagBadge   = lipgloss.NewStyle().Foreground(colViolet).Background(lipgloss.Color("#1E1B4B")).Padding(0, 1)
)

func renderTitledBox(title, body string, borderColor lipgloss.Color, width, height int) string {
	key := fmt.Sprintf("box|%016x|%d|%d", memoHash(title, string(borderColor), body), width, height)
	return memoize(key, func() string {
		return renderTitledBoxUncached(title, body, borderColor, width, height)
	})
}

func renderTitledBoxUncached(title, body string, borderColor lipgloss.Color, width, height int) string {
	innerW := maxInt(10, width-2)
	bodyLines := strings.Split(body, "\n")
	for i := range bodyLines {
		if lipgloss.Width(bodyLines[i]) > innerW {
			bodyLines[i] = ansi.Truncate(bodyLines[i], innerW, "")
		}
	}
	if height > 2 && len(bodyLines) > height-2 {
		bodyLines = bodyLines[:height-2]
	}
	// Riempimento manuale invece di lipgloss .Width()/.Height(): quelli passano
	// da cellbuf.Wrap, che a pool vuoto alloca un parser con buffer da 4 MB.
	for i := range bodyLines {
		bodyLines[i] = padRightTo(bodyLines[i], innerW)
	}
	if height > 2 {
		blank := strings.Repeat(" ", innerW)
		for len(bodyLines) < height-2 {
			bodyLines = append(bodyLines, blank)
		}
	}
	body = strings.Join(bodyLines, "\n")

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor)
	rendered := box.Render(body)
	if title == "" {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	if len(lines) == 0 {
		return rendered
	}
	bStyle := lipgloss.NewStyle().Foreground(borderColor)
	cleanTitle := " " + title + " "
	maxTitleW := maxInt(4, innerW-4)
	if lipgloss.Width(cleanTitle) > maxTitleW {
		cleanTitle = ansi.Truncate(cleanTitle, maxTitleW, "…") + " "
	}
	titleW := lipgloss.Width(cleanTitle)
	if titleW < innerW-2 {
		leftDash := 2
		rightDash := innerW - leftDash - titleW
		lines[0] = bStyle.Render("╭"+strings.Repeat("─", leftDash)) +
			cleanTitle +
			bStyle.Render(strings.Repeat("─", rightDash)+"╮")
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderHeader(snap player.Snapshot) string {
	now := m.nowTime().Format("15:04:05")
	elapsed := time.Since(snap.SessionStartTime)
	if elapsed < 0 {
		elapsed = 0
	}
	sec := int(elapsed.Seconds())
	h, rem := sec/3600, sec%3600
	min, s := rem/60, rem%60
	uptime := fmt.Sprintf("%02d:%02d", min, s)
	if h > 0 {
		uptime = fmt.Sprintf("%02d:%02d:%02d", h, min, s)
	}

	filled := int(math.Round(float64(snap.State.Volume) / 100.0 * 10.0))
	barFull := strings.Repeat("━", filled)
	barEmpty := strings.Repeat("─", 10-filled)

	brand := stBrand.Render("♫ RADIO PLAYER")
	if !snap.Color {
		brand = stCyanBold.Render("♫ RADIO PLAYER")
	}
	leftNoVer := brand
	leftWithVer := brand + " " + stVerPill.Render("v"+models.Version)

	var badges []string
	if snap.UpdateAvailable {
		badges = append(badges, stAmberBold.Render("⬆ "+snap.UpdateVersion))
	}
	if snap.SleepRemaining > 0 {
		mRem := int(snap.SleepRemaining.Minutes())
		sRem := int(snap.SleepRemaining.Seconds()) % 60
		badges = append(badges, stVioletBold.Render(fmt.Sprintf("💤 %02d:%02d", mRem, sRem)))
	}
	if m.width >= 108 && snap.EqPresetIdx != 0 {
		badges = append(badges, stViolet.Render("🎧 "+snap.EqPresetName))
	}
	if m.width >= 96 {
		if snap.LoggingEnabled {
			badges = append(badges, stRoseBold.Render("📝 LOG"))
		}
		if snap.State.ShowSongPopups {
			badges = append(badges, stCyan.Render("🔔"))
		} else {
			badges = append(badges, stDim.Render("🔕"))
		}
	}

	var volPart string
	if snap.State.IsMuted {
		if m.width >= 72 {
			volPart = stRose.Render(fmt.Sprintf("🔇 %s%s %3d%%", barFull, barEmpty, snap.State.Volume))
		} else {
			volPart = stRose.Render(fmt.Sprintf("🔇 %d%%", snap.State.Volume))
		}
	} else {
		if m.width >= 72 {
			volPart = stEmeraldBold.Render("🔊 "+barFull) + stDim.Render(barEmpty) + stEmeraldBold.Render(fmt.Sprintf(" %3d%%", snap.State.Volume))
		} else {
			volPart = stEmeraldBold.Render(fmt.Sprintf("🔊 %d%%", snap.State.Volume))
		}
	}

	rightNoClock := make([]string, 0, len(badges)+3)
	if len(badges) > 0 {
		rightNoClock = append(rightNoClock, strings.Join(badges, "  "))
	}
	rightNoClock = append(rightNoClock, volPart)
	if m.width >= 88 {
		rightNoClock = append(rightNoClock, stAmber.Render("⏱ "+uptime))
	}
	withClock := m.width >= 64

	innerW := maxInt(10, m.width-4)
	compose := func(left string, right []string) (string, bool) {
		rightStr := strings.Join(right, "  ")
		gap := innerW - lipgloss.Width(left) - lipgloss.Width(rightStr)
		if gap < 1 {
			return "", false
		}
		return " " + left + strings.Repeat(" ", gap) + rightStr, true
	}
	rightWithClock := append(append([]string{}, rightNoClock...), stWhite.Render("🕒 "+now))

	// Drop optional pieces in order of least importance instead of cutting
	// off the right side (clock, volume, status) with an ellipsis.
	var line string
	var ok bool
	if withClock {
		if line, ok = compose(leftWithVer, rightWithClock); !ok {
			if line, ok = compose(leftNoVer, rightWithClock); !ok {
				line, ok = compose(leftNoVer, rightNoClock)
			}
		}
	} else {
		if line, ok = compose(leftWithVer, rightNoClock); !ok {
			line, ok = compose(leftNoVer, rightNoClock)
		}
	}
	if !ok {
		line = ansi.Truncate(" "+leftNoVer+"  "+strings.Join(rightNoClock, "  "), innerW, "…")
	}

	return renderTitledBox("", line, colCyan, m.width, 3)
}

var (
	eqHeights = [12]int{2, 4, 6, 5, 7, 4, 6, 8, 5, 7, 4, 3}
	eqLevels  = [8]string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	eqCached  [8]string
)

func rebuildEQCache() {
	for i, seg := range eqLevels {
		level := i + 1
		switch {
		case level >= 6:
			eqCached[i] = stVioletBold.Render(seg)
		case level >= 4:
			eqCached[i] = stCyanBold.Render(seg)
		default:
			eqCached[i] = stEmerald.Render(seg)
		}
	}
}

func renderEqualizer(animate bool) string {
	if eqCached[0] == "" {
		rebuildEQCache()
	}
	t := 0
	if animate {
		t = int(time.Now().UnixMilli() / 160)
	}
	var b strings.Builder
	b.Grow(12 * 16)
	for i, h := range eqHeights {
		amp := (t + i*3) % (h + 2)
		level := 1 + (amp % h)
		idx := level - 1
		if idx >= len(eqCached) {
			idx = len(eqCached) - 1
		}
		b.WriteString(eqCached[idx])
	}
	return b.String()
}

func (m Model) renderNowPlaying(snap player.Snapshot) string {
	si := snap.State.StreamInfo
	var pill string
	borderColor := colBorder
	switch {
	case snap.State.IsPlaying && !snap.State.IsPaused:
		pill = stPillLive.Render("▶ LIVE")
		borderColor = colEmerald
	case snap.State.IsPaused:
		pill = stPillPaused.Render("⏸ PAUSA")
		borderColor = colAmber
	default:
		pill = stPillStop.Render("⏹ FERMO")
		borderColor = colBorder
	}

	stationPart := stDim.Render("  Nessuna stazione attiva")
	if snap.State.PlayingStationIndex >= 0 && snap.State.PlayingStationIndex < len(snap.Stations) {
		st := snap.Stations[snap.State.PlayingStationIndex]
		fav := ""
		if snap.Favorites[st.URL] {
			fav = stAmberBold.Render("★ ")
		}
		stationPart = "  " + fav + stCyanBold.Render("📡 "+st.Name) + "  " + stTagBadge.Render(st.Group())
	} else if snap.PreviewStation != nil {
		stationPart = "  " + stVioletBold.Render("👂 "+snap.PreviewStation.Name+" (anteprima)")
	}

	recBadge := ""
	if snap.IsRecording {
		recBadge = "  " + stPillRec.Render("● REC")
	}
	line1 := " " + pill + stationPart + recBadge

	var line2 string
	if si.Artist != "" && si.Song != "" {
		st := si.GetSongTime(snap.State.IsPlaying, snap.State.IsPaused)
		timeStr := ""
		if st != "00:00" {
			timeStr = " " + stAmber.Render("["+st+"]")
		}
		eq := ""
		if snap.State.IsPlaying && !snap.State.IsPaused {
			eq = "  " + renderEqualizer(!m.noAnimation)
		}
		line2 = " " + stVioletBold.Render("🎤 "+si.Artist) + stDim.Render("  •  ") + stWhiteBold.Render("🎼 "+si.Song) + timeStr + eq
	} else if si.Song != "" || si.Title != "" {
		song := si.Song
		if song == "" {
			song = si.Title
		}
		st := si.GetSongTime(snap.State.IsPlaying, snap.State.IsPaused)
		timeStr := ""
		if st != "00:00" {
			timeStr = " " + stAmber.Render("["+st+"]")
		}
		eq := ""
		if snap.State.IsPlaying && !snap.State.IsPaused {
			eq = "  " + renderEqualizer(!m.noAnimation)
		}
		line2 = " " + stWhiteBold.Render("🎼 "+song) + timeStr + eq
	} else if snap.State.IsPlaying {
		eq := ""
		if !snap.State.IsPaused {
			eq = "  " + renderEqualizer(!m.noAnimation)
		}
		line2 = " " + stDimItalic.Render("🎼 In attesa dei metadata dello stream...") + eq
	} else {
		line2 = " " + stDimItalic.Render("Premi Spazio o Invio sulla stazione selezionata per iniziare l'ascolto")
	}

	var line3 string
	if snap.TempMessage != "" {
		line3 = " " + stAmberBold.Render("💬 "+snap.TempMessage)
	} else {
		var tech []string
		if si.AudioBitrate != "" || si.Bitrate != "" {
			br := si.AudioBitrate
			if br == "" {
				br = si.Bitrate
			}
			tech = append(tech, stCyan.Render("⚡ "+br))
		}
		if si.Codec != "" {
			tech = append(tech, stMuted.Render(si.Codec))
		}
		if si.CacheDuration != "" {
			tech = append(tech, stMuted.Render("Buf "+si.CacheDuration))
		}
		if si.BufferStatus != "" {
			if si.BufferStatus == "BUFFERING" {
				tech = append(tech, stRoseBold.Render("🔄 BUFFERING"))
			} else if pct, err := strconv.Atoi(strings.TrimSuffix(si.BufferStatus, "%")); err == nil && strings.HasSuffix(si.BufferStatus, "%") {
				if pct < 30 {
					tech = append(tech, stAmber.Render(fmt.Sprintf("📦 Cache %d%%", pct)))
				} else {
					tech = append(tech, stEmerald.Render(fmt.Sprintf("📦 Cache %d%%", pct)))
				}
			} else {
				tech = append(tech, stEmerald.Render("📦 "+si.BufferStatus))
			}
		}
		if len(tech) > 0 {
			line3 = " " + strings.Join(tech, stDim.Render("  •  "))
		}
	}

	maxLineW := maxInt(10, m.width-4)
	parts := []string{
		ansi.Truncate(line1, maxLineW, "…"),
		ansi.Truncate(line2, maxLineW, "…"),
	}
	if line3 != "" {
		parts = append(parts, ansi.Truncate(line3, maxLineW, "…"))
	}

	title := stEmeraldBold.Render("In riproduzione")
	if !snap.State.IsPlaying {
		title = stMuted.Render("In riproduzione")
	}
	return renderTitledBox(title, strings.Join(parts, "\n"), borderColor, m.width, 5)
}

type stationRow struct {
	entry    player.VisibleEntry
	newGroup bool
}

func buildStationRows(entries []player.VisibleEntry, selectedPos, budget int) (int, int, []stationRow) {
	if budget < 1 {
		budget = 1
	}
	start := selectedPos - budget/2
	if start < 0 {
		start = 0
	}

	build := func(from int) ([]stationRow, int) {
		var rows []stationRow
		used := 0
		lastGroup := "\x00__unset__"
		end := from
		for pos := from; pos < len(entries); pos++ {
			e := entries[pos]
			g := e.Station.Group()
			newGrp := g != lastGroup
			need := 1
			if newGrp {
				need++
			}
			if used+need > budget {
				break
			}
			rows = append(rows, stationRow{entry: e, newGroup: newGrp})
			used += need
			lastGroup = g
			end = pos + 1
		}
		return rows, end
	}

	rows, end := build(start)
	if selectedPos >= end && len(entries) > 0 {
		start = selectedPos
		rows, end = build(start)
	}
	return start, end, rows
}

func (m Model) renderStations(snap player.Snapshot, boxWidth, boxHeight int) string {
	entries := snap.VisibleEntries
	nStations := len(entries)
	totalStations := len(snap.Stations)
	selectedPos := snap.FilteredPositions[snap.State.SelectedStationIndex]
	visibleRows := maxInt(3, boxHeight-2)
	innerW := maxInt(16, boxWidth-4)

	if snap.LocalSearchMode && (len(snap.InlineDiscoveries) > 0 || snap.InlineLoading) {
		return m.renderSmartSearchStations(snap, boxWidth, boxHeight, visibleRows, innerW)
	}

	startIdx, endIdx, rows := buildStationRows(entries, selectedPos, visibleRows)
	showScroll := nStations > (endIdx - startIdx)

	// Scrollbar geometry
	thumbStart, thumbEnd := 0, -1
	if showScroll && nStations > 0 {
		thumbSize := maxInt(1, (visibleRows*(endIdx-startIdx))/nStations)
		thumbStart = (startIdx * visibleRows) / nStations
		if thumbStart+thumbSize > visibleRows {
			thumbStart = visibleRows - thumbSize
		}
		thumbEnd = thumbStart + thumbSize
	}

	var lines []string
	if len(entries) == 0 {
		lines = append(lines, ansi.Truncate("  "+stDimItalic.Render("Nessuna stazione con i filtri attivi (Esc per rimuovere)"), innerW, "…"))
	} else {
		query := ""
		if snap.LocalSearchMode {
			query = strings.ToLower(snap.LocalSearchQuery)
		}

		contentW := innerW
		if showScroll {
			contentW = maxInt(12, innerW-2)
		}
		nameBudget := maxInt(10, contentW-16)

		lineNum := 0
		appendRow := func(text string) {
			if showScroll {
				bar := memoize("bar|dim", func() string { return stDim.Render("│") })
				if lineNum >= thumbStart && lineNum < thumbEnd {
					bar = memoize("bar|thumb", func() string { return stCyan.Render("█") })
				}
				padded := memoize(fmt.Sprintf("pad|%d|%s", contentW, text), func() string { return padRightTo(text, contentW) })
				lines = append(lines, padded+" "+bar)
			} else {
				lines = append(lines, text)
			}
			lineNum++
		}

		for _, row := range rows {
			if row.newGroup {
				groupName := row.entry.Station.Group()
				hdr := memoize(fmt.Sprintf("grp|%d|%s", contentW, groupName), func() string {
					grp := truncateDisplay(groupName, maxInt(6, contentW-10))
					dashCount := maxInt(2, contentW-lipgloss.Width(grp)-8)
					return "   " + stVioletBold.Render("── "+grp+" ") + stDim.Render(strings.Repeat("─", dashCount))
				})
				appendRow(hdr)
			}

			gIdx := row.entry.GlobalIndex
			st := row.entry.Station
			favStar := " "
			if snap.Favorites[st.URL] {
				favStar = "★"
			}

			isSelected := gIdx == snap.State.SelectedStationIndex
			isPlaying := gIdx == snap.State.PlayingStationIndex && snap.State.IsPlaying

			marker := "  "
			if isSelected {
				marker = "▸ "
			}
			playIcon := " "
			if isPlaying {
				if snap.State.IsPaused {
					playIcon = "⏸"
				} else {
					playIcon = "▶"
				}
			}

			numStr := fmt.Sprintf("%3d", gIdx+1)
			healthChar := " "
			switch snap.HealthStatus[st.URL] {
			case "ok":
				healthChar = "●"
			case "err":
				healthChar = "×"
			case "checking":
				healthChar = "◐"
			}
			dispName := truncateDisplay(st.Name, maxInt(8, nameBudget-2))

			useSel := isSelected && !(snap.LocalSearchMode && snap.InlineSelectedIdx >= 0)
			rowKey := fmt.Sprintf("row|%v|%s|%s|%s|%s|%s|%s|%d|%s|%v", useSel, marker, playIcon, favStar, healthChar, numStr, dispName, contentW, query, isPlaying)
			rowStr := memoize(rowKey, func() string {
				var rowStr string
				if useSel {
					plain := fmt.Sprintf(" %s%s %s%s %s %s", marker, playIcon, favStar, healthChar, numStr, dispName)
					rowStr = stSelectRow.Render(padRightTo(plain, contentW))
				} else {
					starStyled := " "
					if favStar == "★" {
						starStyled = stAmberBold.Render("★")
					}
					healthStyled := " "
					switch snap.HealthStatus[st.URL] {
					case "ok":
						healthStyled = stEmerald.Render("●")
					case "err":
						healthStyled = stRose.Render("×")
					case "checking":
						healthStyled = stAmber.Render("◐")
					}
					playStyled := " "
					if isPlaying {
						if snap.State.IsPaused {
							playStyled = stAmberBold.Render("⏸")
						} else {
							playStyled = stEmeraldBold.Render("▶")
						}
					}
					namePart := stWhite.Render(dispName)
					if isPlaying {
						namePart = stEmeraldBold.Render(dispName)
					} else if query != "" {
						namePart = highlightMatch(dispName, query)
					}
					rowStr = " " + marker + playStyled + " " + starStyled + healthStyled + " " + stDim.Render(numStr) + " " + namePart
				}
				return rowStr
			})
			appendRow(rowStr)
		}
	}

	titleParts := []string{stCyanBold.Render("📻 Stazioni")}
	if snap.ShowFavoritesOnly {
		titleParts = append(titleParts, stAmberBold.Render("★"))
	}
	if snap.GroupFilter != nil {
		titleParts = append(titleParts, stTagBadge.Render(*snap.GroupFilter))
	}
	if snap.LocalSearchMode && snap.LocalSearchQuery != "" {
		titleParts = append(titleParts, stVioletBold.Render("/"+snap.LocalSearchQuery))
	}
	if nStations != totalStations {
		titleParts = append(titleParts, stMuted.Render(fmt.Sprintf("(%d/%d)", nStations, totalStations)))
	} else {
		titleParts = append(titleParts, stMuted.Render(fmt.Sprintf("(%d)", nStations)))
	}
	if len(entries) > 0 && len(rows) > 0 {
		titleParts = append(titleParts, stDim.Render(fmt.Sprintf("[%d–%d]", startIdx+1, endIdx)))
	}

	return renderTitledBox(strings.Join(titleParts, " "), strings.Join(lines, "\n"), colCyan, boxWidth, boxHeight)
}

func (m Model) renderSmartSearchStations(snap player.Snapshot, boxWidth, boxHeight, visibleRows, innerW int) string {
	type item struct {
		isHeader bool
		text     string
		selected bool
	}

	var all []item
	if len(snap.VisibleEntries) > 0 {
		all = append(all, item{
			isHeader: true,
			text:     stVioletBold.Render(fmt.Sprintf("   ── 📁 Nella Playlist (%d) ", len(snap.VisibleEntries))) + stDim.Render(strings.Repeat("─", maxInt(2, innerW-28))),
		})
		for _, e := range snap.VisibleEntries {
			st := e.Station
			isSel := snap.InlineSelectedIdx < 0 && e.GlobalIndex == snap.State.SelectedStationIndex
			isPlay := e.GlobalIndex == snap.State.PlayingStationIndex && snap.State.IsPlaying
			marker := "  "
			if isSel {
				marker = "▸ "
			}
			playIcon := " "
			if isPlay {
				playIcon = "▶"
			}
			fav := " "
			if snap.Favorites[st.URL] {
				fav = "★"
			}
			name := truncateDisplay(st.Name, maxInt(10, innerW-14))
			if isSel {
				all = append(all, item{selected: true, text: stSelectRow.Render(padRightTo(fmt.Sprintf(" %s%s %s %3d %s", marker, playIcon, fav, e.GlobalIndex+1, name), innerW))})
			} else {
				styledName := stWhite.Render(name)
				if strings.TrimSpace(snap.LocalSearchQuery) != "" {
					styledName = highlightMatch(name, strings.ToLower(snap.LocalSearchQuery))
				}
				all = append(all, item{text: fmt.Sprintf(" %s%s %s %s %s", marker, stEmeraldBold.Render(playIcon), stAmberBold.Render(fav), stDim.Render(fmt.Sprintf("%3d", e.GlobalIndex+1)), styledName)})
			}
		}
	}

	spinnerFrames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spin := spinnerFrames[0]
	if !m.noAnimation {
		spin = spinnerFrames[int(m.nowTime().UnixMilli()/125)%len(spinnerFrames)]
	}
	hdrLabel := fmt.Sprintf("   ── 🌐 Scoperte Online (%d) ", len(snap.InlineDiscoveries))
	if snap.InlineLoading {
		hdrLabel = fmt.Sprintf("   ── 🌐 Ricerca online %s ", spin)
	}
	all = append(all, item{
		isHeader: true,
		text:     stCyanBold.Render(hdrLabel) + stDim.Render(strings.Repeat("─", maxInt(2, innerW-lipgloss.Width(hdrLabel)-1))),
	})

	for i, st := range snap.InlineDiscoveries {
		isSel := snap.InlineSelectedIdx == i
		marker := "  "
		if isSel {
			marker = "▸ "
		}
		metaTag := st.Metadata["rb-country"]
		if br := st.Metadata["rb-bitrate"]; br != "" && br != "0" {
			if metaTag != "" {
				metaTag += " • " + br + "k"
			} else {
				metaTag = br + "k"
			}
		}
		tagStr := ""
		if metaTag != "" {
			tagStr = " [" + truncateDisplay(metaTag, 18) + "]"
		}
		nameBudget := maxInt(10, innerW-lipgloss.Width(tagStr)-8)
		name := truncateDisplay(st.Name, nameBudget)
		if isSel {
			plain := fmt.Sprintf(" %s🌐 %s%s", marker, name, tagStr)
			all = append(all, item{selected: true, text: stSelectRow.Render(padRightTo(plain, innerW))})
		} else {
			styledName := stWhite.Render(name)
			if q := strings.ToLower(strings.TrimSpace(snap.LocalSearchQuery)); q != "" {
				styledName = highlightMatch(name, q)
			}
			all = append(all, item{text: " " + marker + "🌐 " + styledName + stDim.Render(tagStr)})
		}
	}

	selItemIdx := 0
	for i, it := range all {
		if it.selected {
			selItemIdx = i
			break
		}
	}

	start := maxInt(0, selItemIdx-visibleRows/2)
	if start+visibleRows > len(all) {
		start = maxInt(0, len(all)-visibleRows)
	}
	end := minInt(len(all), start+visibleRows)

	var lines []string
	for i := start; i < end; i++ {
		lines = append(lines, ansi.Truncate(all[i].text, innerW, "…"))
	}

	title := stCyanBold.Render("🔍 Ricerca") + " " + stVioletBold.Render("/"+snap.LocalSearchQuery) + " " +
		stMuted.Render(fmt.Sprintf("(%d locali • %d online)", len(snap.VisibleEntries), len(snap.InlineDiscoveries)))
	if len(all) > visibleRows {
		title += " " + stDim.Render(fmt.Sprintf("[%d–%d di %d]", start+1, end, len(all)))
	}
	return renderTitledBox(title, strings.Join(lines, "\n"), colViolet, boxWidth, boxHeight)
}

func inspectorFeedHeights(boxHeight int) (inspectorH, feedH int) {
	inspectorH = minInt(maxInt(5, boxHeight/2), 13)
	if boxHeight < 7 {
		inspectorH = boxHeight
	}
	feedH = boxHeight - inspectorH
	if boxHeight >= 7 && feedH < 3 {
		feedH = 3
		inspectorH = boxHeight - feedH
	}
	return inspectorH, feedH
}

func (m Model) renderInspectorAndFeed(snap player.Snapshot, boxWidth, boxHeight int) string {
	inspectorH, feedH := inspectorFeedHeights(boxHeight)

	innerW := maxInt(16, boxWidth-4)
	var detLines []string

	if snap.LocalSearchMode && snap.InlineSelectedIdx >= 0 && snap.InlineSelectedIdx < len(snap.InlineDiscoveries) {
		st := snap.InlineDiscoveries[snap.InlineSelectedIdx]
		detLines = append(detLines, stWhiteBold.Render(truncateDisplay(st.Name, innerW)))
		country := st.Metadata["rb-country"]
		if country == "" {
			country = "Online"
		}
		detLines = append(detLines, stTagBadge.Render(country)+"  "+stCyan.Render("🌐 RadioBrowser"))
		if tags := st.Metadata["rb-tags"]; tags != "" {
			detLines = append(detLines, stDim.Render(truncateDisplay("Tag: "+tags, innerW)))
		} else {
			detLines = append(detLines, stDim.Render(truncateDisplay(st.URL, innerW)))
		}
	} else if snap.State.SelectedStationIndex >= 0 && snap.State.SelectedStationIndex < len(snap.Stations) {
		st := snap.Stations[snap.State.SelectedStationIndex]
		favBadge := stDim.Render("☆ Non preferita")
		if snap.Favorites[st.URL] {
			favBadge = stAmberBold.Render("★ Preferita")
		}
		detLines = append(detLines, stWhiteBold.Render(truncateDisplay(st.Name, innerW)))
		detLines = append(detLines, stTagBadge.Render(st.Group())+"  "+favBadge)
		detLines = append(detLines, stDim.Render(truncateDisplay(st.URL, innerW)))
	} else {
		detLines = append(detLines, stDimItalic.Render("Nessuna stazione selezionata"))
	}

	detLines = append(detLines, stDim.Render(strings.Repeat("─", minInt(innerW, 36))))

	eqLabel := stMuted.Render(snap.EqPresetName)
	if snap.EqPresetIdx != 0 {
		eqLabel = stVioletBold.Render(snap.EqPresetName)
	}
	reconnLabel := stRose.Render("OFF")
	if snap.AutoReconnect {
		reconnLabel = stEmerald.Render("ON")
	}
	sleepLabel := stDim.Render("OFF")
	if snap.SleepRemaining > 0 {
		sleepLabel = stVioletBold.Render(fmt.Sprintf("%02d:%02d", int(snap.SleepRemaining.Minutes()), int(snap.SleepRemaining.Seconds())%60))
	}

	detLines = append(detLines, fmt.Sprintf("%s %s   %s %s",
		stDim.Render("EQ:"), eqLabel,
		stDim.Render("Riconn. auto:"), reconnLabel,
	))
	detLines = append(detLines, fmt.Sprintf("%s %s   %s %s",
		stDim.Render("Sleep:"), sleepLabel,
		stDim.Render("Tema:"), stCyan.Render(snap.Theme),
	))

	if snap.State.IsPlaying {
		si := snap.State.StreamInfo
		uptime := si.GetUptime(snap.State.IsPlaying, snap.State.IsPaused)
		br := si.AudioBitrate
		if br == "" {
			br = si.Bitrate
		}
		if br == "" {
			br = "—"
		}
		codec := si.Codec
		if codec == "" {
			codec = "—"
		}
		detLines = append(detLines, fmt.Sprintf("%s %s   %s %s   %s %s",
			stDim.Render("Codec:"), stCyan.Render(codec),
			stDim.Render("Bitrate:"), stCyan.Render(br),
			stDim.Render("Ascolto:"), stAmber.Render(uptime),
		))
	}

	for i := range detLines {
		detLines[i] = ansi.Truncate(detLines[i], innerW, "…")
	}

	inspectorBox := renderTitledBox(stVioletBold.Render("✨ Dettagli selezione"), strings.Join(detLines, "\n"), colBorder, boxWidth, inspectorH)
	if feedH < 3 {
		return inspectorBox
	}

	maxItems := maxInt(1, feedH-2)
	var feedLines []string
	recent := snap.RecentHistory
	if len(recent) == 0 {
		feedLines = append(feedLines, ansi.Truncate(stDimItalic.Render("Nessun brano recente registrato"), innerW, "…"))
	} else {
		shown := 0
		selected := m.recentIndex
		if selected < 0 {
			selected = 0
		}
		if selected >= maxItems {
			selected = maxItems - 1
		}
		if selected >= len(recent) {
			selected = len(recent) - 1
		}
		for i := len(recent) - 1; i >= 0 && shown < maxItems; i-- {
			e := recent[i]
			ts := "     "
			if len(e.Timestamp) >= 16 {
				ts = e.Timestamp[11:16]
			}
			label := e.Song
			if e.Artist != "" {
				label = e.Artist + " - " + e.Song
			}
			label = truncateDisplay(label, maxInt(8, innerW-8))
			marker := " "
			if m.recentFocus && shown == selected {
				marker = "▸"
				feedLines = append(feedLines, stSelectRow.Render(padRightTo(marker+ts+" "+label, innerW)))
			} else {
				feedLines = append(feedLines, stDim.Render(marker+ts)+" "+stWhite.Render(label))
			}
			shown++
		}
	}

	feedTitle := stCyanBold.Render("📜 Brani Recenti")
	if m.recentFocus {
		feedTitle += "  " + stAmber.Render("[↑/↓ ↵]")
	}
	feedBox := renderTitledBox(feedTitle, strings.Join(feedLines, "\n"), colBorder, boxWidth, feedH)
	return inspectorBox + "\n" + feedBox
}

func (m Model) buildActionLines(snap player.Snapshot) ([]string, lipgloss.Color) {
	cursor := "_"
	if !m.noAnimation {
		cursor = " "
		if (m.nowTime().UnixMilli()/320)%2 == 0 {
			cursor = "_"
		}
	}

	innerW := maxInt(10, m.width-4)
	var promptLines []string
	borderColor := colBorder

	switch {
	case snap.LocalSearchMode:
		borderColor = colViolet
		promptLines = append(promptLines, ansi.Truncate(" "+stVioletBold.Render("🔍 CERCA (Stile/Paese/Nome): ")+stWhiteBold.Render("/"+snap.LocalSearchQuery+cursor)+stDim.Render("   (↑/↓ naviga • ↵ ascolta • Tab aggiungi • Ctrl+U pulisci • Esc chiudi)"), innerW, "…"))
	case snap.NumberInputMode:
		borderColor = colAmber
		promptLines = append(promptLines, ansi.Truncate(" "+stAmberBold.Render("🔢 VAI A STAZIONE #: ")+stWhiteBold.Render(snap.NumberBuffer+cursor)+stDim.Render("   (Invio conferma • Esc annulla)"), innerW, "…"))
	case snap.JumpInputMode:
		borderColor = colCyan
		promptLines = append(promptLines, ansi.Truncate(" "+stCyanBold.Render("🔤 SALTA A LETTERA: ")+stWhiteBold.Render(cursor)+stDim.Render("   (premi una lettera A-Z)"), innerW, "…"))
	case snap.PendingDelete:
		borderColor = colRose
		promptLines = append(promptLines, ansi.Truncate(" "+stRoseBold.Render("⚠️  CONFERMA RIMOZIONE: ")+stWhite.Render("Premi ancora 'd' per eliminare, oppure Esc per annullare"), innerW, "…"))
	case snap.UpdateAvailable:
		borderColor = colAmber
		promptLines = append(promptLines, ansi.Truncate(" "+stAmberBold.Render("⬆️  NUOVA VERSIONE "+snap.UpdateVersion+" DISPONIBILE: ")+stWhite.Render("premi U per scaricarla e installarla"), innerW, "…"))
	}

	wrapped := strings.Split(memoize(fmt.Sprintf("act|%v|%d|%v", snap.Color, innerW, snap.UpdateAvailable), func() string {
		return strings.Join(wrapActionGroups(actionItems(snap.Color, snap.UpdateAvailable), innerW), "\n")
	}), "\n")

	lines := make([]string, 0, len(promptLines)+len(wrapped))
	lines = append(lines, promptLines...)
	lines = append(lines, wrapped...)
	return lines, borderColor
}

func (m Model) renderActionBar(snap player.Snapshot, lines []string, borderColor lipgloss.Color, boxHeight int) string {
	maxContent := maxInt(1, boxHeight-2)
	if len(lines) > maxContent {
		lines = lines[:maxContent]
	}
	return renderTitledBox("", strings.Join(lines, "\n"), borderColor, m.width, boxHeight)
}

func (m Model) renderFooter() string {
	return " " + stDim.Render("v"+models.Version+" • GPL v3")
}

func (m Model) mainGeometry(snap player.Snapshot) (headerH, nowH, actionH, stationsH, footerH, leftW int, isSplit bool) {
	headerH = 3
	nowH = 5
	footerH = 1
	actionLines, _ := m.buildActionLines(snap)
	actionH = len(actionLines) + 2
	if m.height < 22 {
		footerH = 0
		if actionH > 4 {
			actionH = 4
		}
	} else {
		maxActionH := maxInt(4, m.height-(headerH+nowH+footerH+6))
		if actionH > maxActionH {
			actionH = maxActionH
		}
	}
	stationsH = maxInt(3, m.height-(headerH+nowH+actionH+footerH))
	isSplit = m.width >= 88 && m.height >= 22
	if isSplit {
		leftW = int(float64(m.width) * 0.58)
	} else {
		leftW = m.width
	}
	return
}

func (m Model) renderMain(snap player.Snapshot) string {
	if m.width < minCols || m.height < minRows {
		msg := fmt.Sprintf(
			"Terminale troppo piccolo (%d×%d)\nRidimensiona almeno a %d×%d (consigliato %d×%d)\nPremi 'q' per uscire",
			m.width, m.height, minCols, minRows, minPreferredCols, minPreferredRows,
		)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg)
	}

	_, _, actionH, bodyH, footerH, leftW, isSplit := m.mainGeometry(snap)
	actionLines, actionBorder := m.buildActionLines(snap)

	var body string
	if isSplit {
		rightW := m.width - leftW
		leftPane := m.renderStations(snap, leftW, bodyH)
		rightPane := m.renderInspectorAndFeed(snap, rightW, bodyH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
	} else {
		body = m.renderStations(snap, m.width, bodyH)
	}

	sections := []string{
		m.renderHeader(snap),
		m.renderNowPlaying(snap),
		body,
		m.renderActionBar(snap, actionLines, actionBorder, actionH),
	}
	if footerH > 0 {
		sections = append(sections, m.renderFooter())
	}
	return strings.Join(sections, "\n")
}

func (m Model) renderSearch(snap player.Snapshot) string {
	spinnerFrames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spinner := spinnerFrames[0]
	if !m.noAnimation {
		spinner = spinnerFrames[int(m.nowTime().UnixMilli()/125)%len(spinnerFrames)]
	}
	cursor := "_"
	if !m.noAnimation {
		cursor = " "
		if (m.nowTime().UnixMilli()/400)%2 == 0 {
			cursor = "_"
		}
	}

	var inputTitle, resTitle, resBody string
	var inputBorder, resBorder lipgloss.Color

	switch {
	case snap.SearchLoading:
		inputTitle = "🔍 RadioBrowser.info  " + stAmberBold.Render(spinner+" RICERCA IN CORSO...")
		inputBorder = colAmber
		resTitle = stAmberBold.Render(spinner + " Ricerca in corso...")
		resBorder = colAmber
		resBody = fmt.Sprintf("\n %s\n\n %s",
			stAmberBold.Render(spinner+"  Interrogazione RadioBrowser.info..."),
			stDim.Render(fmt.Sprintf(`Cerca: "%s"`, snap.SearchQuery)),
		)
	case len(snap.SearchResults) > 0:
		inputTitle = "🔍 RadioBrowser.info  " + stEmeraldBold.Render(fmt.Sprintf("✅ %d stazioni trovate", len(snap.SearchResults)))
		inputBorder = colEmerald
		resTitle = stEmeraldBold.Render(fmt.Sprintf("Risultati (%d)", len(snap.SearchResults)))
		resBorder = colEmerald
	case snap.SearchError != "":
		inputTitle = "🔍 RadioBrowser.info  " + stRoseBold.Render("❌ Errore di connessione")
		inputBorder = colRose
		resTitle = "Risultati"
		resBorder = colRose
		resBody = " " + stRoseBold.Render("❌  "+snap.SearchError) + "\n\n " +
			stDim.Render("Controlla la connessione e riprova; la ricerca riparte digitando.")
	case snap.LastSearchedQuery != "":
		inputTitle = "🔍 RadioBrowser.info  " + stRoseBold.Render(fmt.Sprintf(`❌ Nessun risultato per "%s"`, snap.LastSearchedQuery))
		inputBorder = colRose
		resTitle = "Risultati"
		resBorder = colRose
		resBody = " " + stRoseBold.Render(fmt.Sprintf(`❌  Nessuna stazione trovata per "%s"`, snap.LastSearchedQuery)) + "\n\n " +
			stDim.Render("Prova con termini diversi, oppure usa #tag (es. #jazz) o @paese (es. @Italy)")
	default:
		inputTitle = "🔍 RadioBrowser.info — sfoglia 40.000+ stazioni"
		inputBorder = colViolet
		resTitle = "Risultati"
		resBorder = colViolet
		resBody = " " + stDimItalic.Render("Digita il nome o l'URL (oppure #tag es. #rock, o @paese es. @Italy)...")
	}

	resultsHeight := maxInt(5, m.height-9)
	inputPanel := renderTitledBox(inputTitle, " "+stWhiteBold.Render(snap.SearchQuery+cursor), inputBorder, m.width, 3)

	if len(snap.SearchResults) > 0 && !snap.SearchLoading {
		existingURLs := make(map[string]bool, len(snap.Stations))
		for _, s := range snap.Stations {
			existingURLs[strings.TrimRight(s.URL, "/")] = true
		}
		nVisible := maxInt(1, resultsHeight-4)
		start := maxInt(0, snap.SearchSelectedIdx-nVisible/2)
		if start+nVisible > len(snap.SearchResults) {
			start = maxInt(0, len(snap.SearchResults)-nVisible)
		}
		end := minInt(len(snap.SearchResults), start+nVisible)

		innerW := maxInt(16, m.width-4)
		showKbps := innerW >= 56
		showCodec := innerW >= 70
		showVotes := innerW >= 84
		reserved := 15
		if showKbps {
			reserved += 8
		}
		if showCodec {
			reserved += 8
		}
		if showVotes {
			reserved += 10
		}
		nameW := maxInt(10, innerW-reserved)
		makeRow := func(marker, status, name, country, kbps, codec, votes string) string {
			line := " " + marker + status + " " + padRightTo(truncateDisplay(name, nameW), nameW) +
				"  " + padRightTo(truncateDisplay(country, 8), 8)
			if showKbps {
				line += "  " + fmt.Sprintf("%6s", truncateDisplay(kbps, 6))
			}
			if showCodec {
				line += "  " + padRightTo(truncateDisplay(codec, 6), 6)
			}
			if showVotes {
				line += "  " + fmt.Sprintf("%8s", truncateDisplay(votes, 8))
			}
			return ansi.Truncate(line, innerW, "…")
		}
		var rows []string
		rows = append(rows, stDim.Render(makeRow("  ", " ", "Nome", "Paese", "kbps", "Codec", "★ Voti")))
		for i := start; i < end; i++ {
			s := snap.SearchResults[i]
			marker := "  "
			if i == snap.SearchSelectedIdx {
				marker = "▸ "
			}
			already := existingURLs[strings.TrimRight(s.URL, "/")]
			status := " "
			if already {
				status = "✓"
			}
			bitrate := s.Metadata["rb-bitrate"]
			if bitrate == "" {
				bitrate = "0"
			}
			codec := s.Metadata["rb-codec"]
			if codec == "" {
				codec = "-"
			}
			votes := s.Metadata["rb-votes"]
			if votes == "" {
				votes = "0"
			}
			line := makeRow(marker, status, s.Name, s.Metadata["rb-country"], bitrate, codec, votes)
			if i == snap.SearchSelectedIdx {
				rows = append(rows, stSelectRow.Render(line))
			} else if already {
				rows = append(rows, stDim.Render(line))
			} else {
				rows = append(rows, line)
			}
		}
		if snap.SearchSelectedIdx >= 0 && snap.SearchSelectedIdx < len(snap.SearchResults) {
			selURL := snap.SearchResults[snap.SearchSelectedIdx].URL
			rows = append(rows, " "+stDim.Render("URL:")+" "+stCyan.Render(truncateDisplay(selURL, maxInt(1, innerW-6))))
		}
		resTitle += "  " + stDim.Render("Ordina: "+searchOrderLabel(snap.SearchOrder))
		if len(snap.SearchResults) > nVisible {
			resTitle += "  " + stDim.Render(fmt.Sprintf("[%d–%d]", start+1, end))
		}
		if snap.SearchLoadingMore {
			resTitle += "  " + stAmber.Render("caricamento...")
		}
		resBody = strings.Join(rows, "\n")
	}

	previewing := snap.PreviewStation != nil && snap.State.IsPlaying
	previewHint := stCyanBold.Render("Ctrl+P") + " Ascolta anteprima"
	if previewing {
		previewHint = stCyanBold.Render("Ctrl+P") + " Ferma anteprima"
	}
	tabHint := ""
	if snap.SearchHasMore || snap.SearchLoadingMore {
		tabHint = stCyanBold.Render("Tab") + " Altri 20  "
	}
	ctrl := ansi.Truncate(" "+stCyanBold.Render("↑/↓")+" Naviga  "+
		stCyanBold.Render("F1/F2/F3")+" Voti/Click/Trend  "+
		tabHint+
		stCyanBold.Render("↵")+" Aggiungi  "+
		previewHint+"  "+
		stCyanBold.Render("E")+" Modifica M3U  "+
		stCyanBold.Render("Ctrl+U")+" Pulisci  "+stCyanBold.Render("Esc")+" Torna", maxInt(16, m.width-4), "…")

	return strings.Join([]string{
		m.renderHeader(snap),
		inputPanel,
		renderTitledBox(resTitle, resBody, resBorder, m.width, resultsHeight),
		renderTitledBox("🎮 Comandi ricerca", ctrl, colBorder, m.width, 3),
	}, "\n")
}

func (m Model) renderGroups(snap player.Snapshot) string {
	counts := make(map[string]int)
	for _, st := range snap.Stations {
		counts[st.Group()]++
	}
	total := len(snap.Stations)
	choices := make([]*string, 0, 1+len(snap.AvailableGroups))
	choices = append(choices, nil)
	for i := range snap.AvailableGroups {
		g := snap.AvailableGroups[i]
		choices = append(choices, &g)
	}

	bodyH := maxInt(5, m.height-4)
	nVisible := maxInt(1, bodyH-2)
	start := maxInt(0, snap.GroupOverlayIdx-nVisible/2)
	if start+nVisible > len(choices) {
		start = maxInt(0, len(choices)-nVisible)
	}
	end := minInt(len(choices), start+nVisible)

	innerW := maxInt(16, m.width-4)
	labelW := maxInt(12, innerW-18)
	var rows []string
	for i := start; i < end; i++ {
		grp := choices[i]
		marker := "  "
		if i == snap.GroupOverlayIdx {
			marker = "▸ "
		}
		label := "Tutti i gruppi"
		count := total
		if grp != nil {
			label = *grp
			count = counts[*grp]
		}
		line := fmt.Sprintf(" %s %-*s  %5d stazioni", marker, labelW, truncateDisplay(label, labelW), count)
		line = ansi.Truncate(line, innerW, "…")
		if i == snap.GroupOverlayIdx {
			rows = append(rows, stSelectRow.Render(line))
		} else {
			rows = append(rows, stCyan.Render(line))
		}
	}

	title := stVioletBold.Render("📋 Gruppi") + "  " + stDim.Render("(↑/↓, Click, Invio, Esc)")
	if len(choices) > nVisible {
		title += "  " + stDim.Render(fmt.Sprintf("[%d–%d di %d]", start+1, end, len(choices)))
	}
	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(title, strings.Join(rows, "\n"), colViolet, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

func (m Model) renderHistory(snap player.Snapshot) string {
	bodyH := maxInt(5, m.height-4)
	nVisible := maxInt(1, bodyH-3)
	entries := snap.HistoryEntries

	start := maxInt(0, snap.HistorySelectedIdx-nVisible/2)
	if start+nVisible > len(entries) {
		start = maxInt(0, len(entries)-nVisible)
	}
	end := minInt(len(entries), start+nVisible)

	innerW := maxInt(24, m.width-4)
	avail := maxInt(15, innerW-19)
	artistW := maxInt(6, avail*28/100)
	songW := maxInt(8, avail*44/100)
	stationW := maxInt(6, avail-artistW-songW)

	var rows []string
	rows = append(rows, ansi.Truncate(" "+stDim.Render(fmt.Sprintf("  %3s  %-*s  %-*s  %-*s  %5s", "#", artistW, "Artista", songW, "Brano", stationW, "Stazione", "Orario")), innerW, "…"))
	if len(entries) == 0 {
		rows = append(rows, "    "+stDimItalic.Render("Nessun brano corrispondente"))
	} else {
		for i := start; i < end; i++ {
			e := entries[i]
			orario := ""
			if len(e.Timestamp) >= 16 {
				orario = e.Timestamp[11:16]
			}
			marker := "  "
			if i == snap.HistorySelectedIdx {
				marker = "▸ "
			}
			if i == snap.HistorySelectedIdx {
				plain := fmt.Sprintf(" %s%3d  %-*s  %-*s  %-*s  %5s",
					marker, i+1,
					artistW, truncateDisplay(e.Artist, artistW),
					songW, truncateDisplay(e.Song, songW),
					stationW, truncateDisplay(e.Station, stationW),
					orario,
				)
				rows = append(rows, stSelectRow.Render(ansi.Truncate(plain, innerW, "…")))
			} else {
				row := fmt.Sprintf(" %s%3d  %s  %s  %s  %s",
					marker, i+1,
					stCyan.Render(padRightTo(truncateDisplay(e.Artist, artistW), artistW)),
					stWhite.Render(padRightTo(truncateDisplay(e.Song, songW), songW)),
					stEmerald.Render(padRightTo(truncateDisplay(e.Station, stationW), stationW)),
					stDim.Render(orario),
				)
				rows = append(rows, ansi.Truncate(row, innerW, "…"))
			}
		}
	}

	title := stVioletBold.Render("📜 Cronologia brani")
	if snap.HistorySearchMode {
		title += "  " + stAmberBold.Render("/"+snap.HistorySearchQuery+"_")
	} else {
		title += "  " + stDim.Render("(↑/↓, Click, / filtra, ↵ sintonizza stazione, Esc chiudi)")
	}
	if len(entries) > nVisible {
		title += "  " + stDim.Render(fmt.Sprintf("[%d–%d di %d]", start+1, end, len(entries)))
	}
	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(title, strings.Join(rows, "\n"), colViolet, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

type helpRow struct {
	key  string
	desc string
}

type helpSection struct {
	title string
	rows  []helpRow
}

var helpSections = []helpSection{
	{"Riproduzione", []helpRow{
		{"p / Spazio / ↵", "Play/Pausa"},
		{"x", "Stop"},
		{"n / N", "Stazione succ./prec."},
		{"+ / -", "Volume ± 5%"},
		{"m", "Muto / riattiva audio"},
		{"e", "Preset equalizzatore"},
		{"r", "Registra stream (+ .cue)"},
		{"z / A", "Sleep / Riconnessione auto"},
	}},
	{"Navigazione", []helpRow{
		{"↑ / ↓ / rotella", "Seleziona stazione"},
		{"PgUp / PgDn", "Salta 5 stazioni"},
		{"Home / End", "Prima / ultima stazione"},
		{"Shift+↑ / ↓", "Riordina stazione"},
		{"1-9 + ↵", "Vai alla stazione numero"},
		{"j + a-z", "Salta per iniziale"},
		{"g / G", "Scegli / cicla gruppo"},
		{"f / *", "Solo preferiti / aggiungi"},
		{"Click / doppio click", "Seleziona / Play-Pausa"},
		{"Tab / Shift+Tab", "Brani recenti: ↵ cerca"},
	}},
	{"Playlist e ricerca", []helpRow{
		{"/", "Cerca playlist/RadioBrowser"},
		{"a / E", "Aggiungi / modifica"},
		{"d / u", "Rimuovi / annulla"},
		{"o / O", "Cambia M3U / output audio"},
		{"b", "Ricerca RadioBrowser.info"},
		{"b: F1/F2/F3", "Ordina voti/click/trend"},
		{"b: ↵ Ctrl+P Tab", "Aggiungi / anteprima / +20"},
		{"b: ↑/↓ PgUp/PgDn", "Naviga i risultati"},
		{"b: E", "Apri il file M3U nell'editor"},
		{"Esc", "Chiudi overlay / filtri"},
	}},
	{"Vista e strumenti", []helpRow{
		{"h / s", "Cronologia / esporta JSON"},
		{"T", "Cambia tema colori"},
		{"t / l", "Notifiche / log su file"},
		{"C", "Verifica stato stream"},
		{"U", "Aggiorna all'ultima release"},
		{"?", "Questo aiuto"},
		{"q", "Esci"},
	}},
}

func buildHelpLines(sections []helpSection, keyW, maxW int) []string {
	var out []string
	for i, sec := range sections {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, ansi.Truncate(" "+stAmberBold.Render("▸ "+sec.title), maxW, "…"))
		for _, r := range sec.rows {
			line := "   " + stCyanBold.Render(padRightTo(r.key, keyW)) + " " + r.desc
			out = append(out, ansi.Truncate(line, maxW, "…"))
		}
	}
	return out
}

func (m Model) helpTwoColumns() bool {
	return m.width >= 108
}

func (m Model) helpTotalLines() int {
	if m.helpTwoColumns() {
		left := buildHelpLines(helpSections[:2], 19, 10)
		right := buildHelpLines(helpSections[2:], 19, 10)
		return maxInt(len(left), len(right))
	}
	return len(buildHelpLines(helpSections, 20, 10))
}

func (m Model) helpVisibleLines() int {
	bodyH := maxInt(5, m.height-4)
	return maxInt(1, bodyH-2)
}

func (m Model) renderHelp(snap player.Snapshot) string {
	innerW := maxInt(20, m.width-4)
	bodyH := maxInt(5, m.height-4)
	visible := m.helpVisibleLines()
	total := m.helpTotalLines()
	scroll := m.helpScroll
	if scroll > maxInt(0, total-visible) {
		scroll = maxInt(0, total-visible)
	}
	if scroll < 0 {
		scroll = 0
	}

	var lines []string
	if m.helpTwoColumns() {
		colW := maxInt(16, (innerW-3)/2)
		left := buildHelpLines(helpSections[:2], 19, colW)
		right := buildHelpLines(helpSections[2:], 19, colW)
		end := minInt(total, scroll+visible)
		for i := scroll; i < end; i++ {
			l, r := "", ""
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			lines = append(lines, padRightTo(l, colW)+" "+stDim.Render("│")+" "+r)
		}
	} else {
		allLines := buildHelpLines(helpSections, 20, innerW)
		end := minInt(total, scroll+visible)
		for i := scroll; i < end; i++ {
			lines = append(lines, allLines[i])
		}
	}

	title := stAmberBold.Render("💡 Aiuto & Scorciatoie") + "  " +
		stDim.Render("(↑/↓ PgUp/PgDn scorre • Esc o ? chiude)")
	if total > visible {
		title += " " + stDim.Render(fmt.Sprintf("[%d–%d/%d]", scroll+1, minInt(total, scroll+visible), total))
	}

	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(title, strings.Join(lines, "\n"), colAmber, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func padRightTo(s string, target int) string {
	w := lipgloss.Width(s)
	if w >= target {
		return s
	}
	return s + strings.Repeat(" ", target-w)
}

func truncateDisplay(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	return ansi.Truncate(s, maxWidth, "…")
}

func searchOrderLabel(order string) string {
	switch order {
	case "clickcount":
		return "Click"
	case "clicktrend":
		return "Trend"
	default:
		return "Voti"
	}
}

// highlightMatch evidenzia la prima occorrenza di query in name. Usa le rune
// (non i byte) e rinuncia all'evidenziazione se il lowercase cambia lunghezza.
func highlightMatch(name, query string) string {
	if query == "" {
		return stWhite.Render(name)
	}
	nameR := []rune(name)
	lowerR := []rune(strings.ToLower(name))
	queryR := []rune(strings.ToLower(query))
	if len(nameR) != len(lowerR) || len(queryR) == 0 || len(queryR) > len(lowerR) {
		return stWhite.Render(name)
	}
	idx := -1
	for i := 0; i+len(queryR) <= len(lowerR); i++ {
		match := true
		for j := range queryR {
			if lowerR[i+j] != queryR[j] {
				match = false
				break
			}
		}
		if match {
			idx = i
			break
		}
	}
	if idx < 0 {
		return stWhite.Render(name)
	}
	return stWhite.Render(string(nameR[:idx])) +
		stAmberBold.Render(string(nameR[idx:idx+len(queryR)])) +
		stWhite.Render(string(nameR[idx+len(queryR):]))
}

// wrapActionGroups dispone i gruppi di suggerimenti su più righe entro innerW,
// separando i gruppi con una barra verticale e senza spezzare le voci.
func wrapActionGroups(groups [][]string, innerW int) []string {
	var wrapped []string
	var cur strings.Builder
	cur.WriteByte(' ')
	curW := 1
	flush := func() {
		if curW > 1 {
			wrapped = append(wrapped, cur.String())
		}
		cur.Reset()
		cur.WriteByte(' ')
		curW = 1
	}
	itemWidth := func(s string) int { return lipgloss.Width(s) }

	for gi, group := range groups {
		if len(group) == 0 {
			continue
		}
		if gi > 0 && curW > 1 {
			firstW := itemWidth(group[0])
			sepW := 3 // "  │"
			if curW+sepW+2+firstW > innerW {
				flush()
			} else {
				cur.WriteString("  ")
				cur.WriteString(stDim.Render("│"))
				curW += sepW
			}
		}
		for _, item := range group {
			w := itemWidth(item)
			sep := ""
			sepW := 0
			if curW > 1 {
				sep = "  "
				sepW = 2
			}
			if curW+sepW+w > innerW && curW > 1 {
				flush()
				sep = ""
				sepW = 0
			}
			cur.WriteString(sep)
			cur.WriteString(item)
			curW += sepW + w
		}
	}
	flush()
	return wrapped
}

// actionItems elenca tutti i suggerimenti dei tasti, ordinati per gruppi logici.
func actionItems(color, hasUpdate bool) [][]string {
	kc := func(k, label string) string {
		if color {
			return stKeyCap.Render(k) + " " + stMuted.Render(label)
		}
		return "[" + k + "] " + label
	}

	playback := []string{
		kc("Spazio", "Play/Pausa"),
		kc("x", "Stop"),
		kc("n/N", "Succ/Prec"),
		kc("+/-", "Volume"),
		kc("m", "Muto"),
	}
	search := []string{
		kc("/", "Cerca"),
		kc("b", "Browser"),
		kc("g", "Gruppi"),
		kc("h", "Cronologia"),
		kc("Tab", "Brani recenti"),
	}
	playlist := []string{
		kc("a/E", "Aggiungi/Mod"),
		kc("o/O", "M3U/Audio"),
		kc("*", "Preferito"),
		kc("f", "Solo preferiti"),
		kc("d/u", "Rimuovi/Annulla"),
		kc("C", "Verifica"),
	}
	tools := []string{
		kc("e", "EQ"),
		kc("r", "Registra"),
		kc("z", "Sleep"),
		kc("T", "Tema"),
		kc("A", "Riconn."),
	}
	if hasUpdate {
		tools = append(tools, kc("U", "Aggiorna"))
	}
	tools = append(tools, kc("?", "Aiuto"), kc("q", "Esci"))
	return [][]string{playback, search, playlist, tools}
}
