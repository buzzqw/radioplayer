package tray

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/buzzqw/radioplayer/internal/logging"
)

// StateSnapshot holds the current player info needed to render the tray menu & icon.
type StateSnapshot struct {
	IsPlaying   bool
	IsPaused    bool
	IsMuted     bool
	Volume      int
	StationName string
	Song        string
}

// Actions defines callbacks invoked from the tray menu.
type Actions struct {
	GetState        func() StateSnapshot
	TogglePlayPause func()
	Stop            func()
	NextStation     func()
	PrevStation     func()
	ToggleMute      func()
	ChangeVolume    func(delta int)
	SetVolume       func(value int)
	Quit            func()
}

// Manager manages the cross-platform system tray icon and menu.
type Manager struct {
	actions Actions

	mu         sync.Mutex
	started    bool
	ready      bool
	stopped    bool
	startError string
	lastUpdate time.Time
	timer      *time.Timer

	lastRendered *renderedTrayState

	stopCh chan struct{}

	itemStation *systray.MenuItem
	itemSong    *systray.MenuItem
	itemPlay    *systray.MenuItem
	itemStop    *systray.MenuItem
	itemNext    *systray.MenuItem
	itemPrev    *systray.MenuItem
	itemMute    *systray.MenuItem
	itemVolRoot *systray.MenuItem
	itemVolUp   *systray.MenuItem
	itemVolDown *systray.MenuItem
	itemVolLvls map[int]*systray.MenuItem
	itemQuit    *systray.MenuItem
}

// New creates a new tray Manager.
func New(actions Actions) *Manager {
	return &Manager{
		actions:     actions,
		stopCh:      make(chan struct{}),
		itemVolLvls: make(map[int]*systray.MenuItem),
	}
}

// ErrorMessage returns a descriptive error if the tray could not be started.
func (m *Manager) ErrorMessage() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.startError
}

// Start launches the system tray icon in a background goroutine.
func (m *Manager) Start() bool {
	if err := checkTrayAvailable(); err != nil {
		m.mu.Lock()
		m.startError = fmt.Sprintf("System tray non disponibile (%v)", err)
		m.mu.Unlock()
		logging.Default().Warn("%s", m.startError)
		return false
	}

	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return true
	}
	m.started = true
	m.mu.Unlock()

	go systray.Run(m.onReady, m.onExit)
	logging.Default().Info("Icona tray avviata")
	return true
}

// Stop tears down the system tray icon if started.
func (m *Manager) Stop() {
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return
	}
	m.stopped = true
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	wasStarted := m.started
	close(m.stopCh)
	m.mu.Unlock()

	if wasStarted {
		systray.Quit()
	}
	logging.Default().Info("Icona tray fermata")
}

// Update refreshes the tray icon, tooltip, and menu, throttled to once per 200ms.
func (m *Manager) Update() {
	m.mu.Lock()
	if !m.ready || m.stopped {
		m.mu.Unlock()
		return
	}
	now := time.Now()
	elapsed := now.Sub(m.lastUpdate)
	if elapsed >= 200*time.Millisecond {
		m.lastUpdate = now
		m.mu.Unlock()
		m.refresh()
		return
	}
	if m.timer == nil {
		delay := 200*time.Millisecond - elapsed
		if delay < 50*time.Millisecond {
			delay = 50 * time.Millisecond
		}
		m.timer = time.AfterFunc(delay, func() {
			m.mu.Lock()
			m.timer = nil
			m.lastUpdate = time.Now()
			ready := m.ready && !m.stopped
			m.mu.Unlock()
			if ready {
				m.refresh()
			}
		})
	}
	m.mu.Unlock()
}

func (m *Manager) onReady() {
	systray.SetIcon(makeIconBytes(false, false))
	systray.SetTitle("Radio Player")
	systray.SetTooltip("Radio Player")

	m.itemStation = systray.AddMenuItem("📻 Radio Player", "")
	m.itemStation.Disable()
	m.itemSong = systray.AddMenuItem("🎵 Nessuna traccia", "")
	m.itemSong.Disable()
	systray.AddSeparator()
	m.itemPlay = systray.AddMenuItem("▶  Play", "")
	m.itemStop = systray.AddMenuItem("⏹  Stop", "")
	systray.AddSeparator()
	m.itemNext = systray.AddMenuItem("⏭  Stazione successiva", "")
	m.itemPrev = systray.AddMenuItem("⏮  Stazione precedente", "")
	systray.AddSeparator()
	m.itemMute = systray.AddMenuItemCheckbox("🔇 Muto", "", false)
	m.itemVolRoot = systray.AddMenuItem("🔊 Volume: 50%", "")
	m.itemVolUp = m.itemVolRoot.AddSubMenuItem("🔊 Volume +5%", "")
	m.itemVolDown = m.itemVolRoot.AddSubMenuItem("🔉 Volume -5%", "")
	m.itemVolRoot.AddSeparator()
	for _, lvl := range []int{0, 25, 50, 75, 100} {
		prefix := "  "
		if lvl == 50 {
			prefix = "✓"
		}
		m.itemVolLvls[lvl] = m.itemVolRoot.AddSubMenuItem(fmt.Sprintf("%s  %d%%", prefix, lvl), "")
	}
	systray.AddSeparator()
	m.itemQuit = systray.AddMenuItem("❌ Esci", "")

	m.mu.Lock()
	m.ready = true
	m.mu.Unlock()

	m.refresh()
	go m.handleClicks()
}

func (m *Manager) onExit() {
	m.mu.Lock()
	m.ready = false
	m.mu.Unlock()
}

func (m *Manager) handleClicks() {
	for {
		select {
		case <-m.stopCh:
			return
		case <-m.itemPlay.ClickedCh:
			if m.actions.TogglePlayPause != nil {
				m.actions.TogglePlayPause()
			}
		case <-m.itemStop.ClickedCh:
			if m.actions.Stop != nil {
				m.actions.Stop()
			}
		case <-m.itemNext.ClickedCh:
			if m.actions.NextStation != nil {
				m.actions.NextStation()
			}
		case <-m.itemPrev.ClickedCh:
			if m.actions.PrevStation != nil {
				m.actions.PrevStation()
			}
		case <-m.itemMute.ClickedCh:
			if m.actions.ToggleMute != nil {
				m.actions.ToggleMute()
			}
		case <-m.itemVolUp.ClickedCh:
			if m.actions.ChangeVolume != nil {
				m.actions.ChangeVolume(5)
			}
		case <-m.itemVolDown.ClickedCh:
			if m.actions.ChangeVolume != nil {
				m.actions.ChangeVolume(-5)
			}
		case <-m.itemVolLvls[0].ClickedCh:
			if m.actions.SetVolume != nil {
				m.actions.SetVolume(0)
			}
		case <-m.itemVolLvls[25].ClickedCh:
			if m.actions.SetVolume != nil {
				m.actions.SetVolume(25)
			}
		case <-m.itemVolLvls[50].ClickedCh:
			if m.actions.SetVolume != nil {
				m.actions.SetVolume(50)
			}
		case <-m.itemVolLvls[75].ClickedCh:
			if m.actions.SetVolume != nil {
				m.actions.SetVolume(75)
			}
		case <-m.itemVolLvls[100].ClickedCh:
			if m.actions.SetVolume != nil {
				m.actions.SetVolume(100)
			}
		case <-m.itemQuit.ClickedCh:
			if m.actions.Quit != nil {
				m.actions.Quit()
			}
			return
		}
	}
}

type renderedTrayState struct {
	iconKey     uint8
	tooltip     string
	station     string
	song        string
	playTitle   string
	muted       bool
	volume      int
}

func (m *Manager) refresh() {
	if m.actions.GetState == nil {
		return
	}
	st := m.actions.GetState()

	active := st.IsPlaying && !st.IsPaused
	var iconKey uint8
	if st.IsMuted {
		iconKey = 2
	} else if active {
		iconKey = 1
	}

	tooltip := makeTooltip(st)

	stationLabel := "📻 Radio Player"
	if st.StationName != "" {
		stationLabel = "📻 " + truncateRunes(st.StationName, 50)
	}

	songLabel := "🎵 Nessuna traccia"
	if st.Song != "" {
		songLabel = "🎵 " + truncateRunes(st.Song, 60)
	} else if st.IsPlaying {
		songLabel = "🎵 Titolo non disponibile"
	}

	playLabel := "▶  Play"
	if active {
		playLabel = "⏸  Pausa"
	}

	m.mu.Lock()
	prev := m.lastRendered
	m.lastRendered = &renderedTrayState{
		iconKey:   iconKey,
		tooltip:   tooltip,
		station:   stationLabel,
		song:      songLabel,
		playTitle: playLabel,
		muted:     st.IsMuted,
		volume:    st.Volume,
	}
	m.mu.Unlock()

	if prev == nil || prev.iconKey != iconKey {
		systray.SetIcon(makeIconBytes(active, st.IsMuted))
	}
	if prev == nil || prev.tooltip != tooltip {
		systray.SetTooltip(tooltip)
	}
	if prev == nil || prev.station != stationLabel {
		m.itemStation.SetTitle(stationLabel)
	}
	if prev == nil || prev.song != songLabel {
		m.itemSong.SetTitle(songLabel)
	}
	if prev == nil || prev.playTitle != playLabel {
		m.itemPlay.SetTitle(playLabel)
	}
	if prev == nil || prev.muted != st.IsMuted {
		if st.IsMuted {
			m.itemMute.SetTitle("🔊 Riattiva audio")
			m.itemMute.Check()
		} else {
			m.itemMute.SetTitle("🔇 Muto")
			m.itemMute.Uncheck()
		}
	}
	if prev == nil || prev.volume != st.Volume {
		m.itemVolRoot.SetTitle(fmt.Sprintf("🔊 Volume: %d%%", st.Volume))
		for _, lvl := range []int{0, 25, 50, 75, 100} {
			check := "  "
			if lvl == st.Volume {
				check = "✓"
			}
			m.itemVolLvls[lvl].SetTitle(fmt.Sprintf("%s  %d%%", check, lvl))
		}
	}
}

func makeTooltip(st StateSnapshot) string {
	var parts []string
	if st.StationName != "" {
		parts = append(parts, st.StationName)
	}
	if st.Song != "" {
		parts = append(parts, st.Song)
	}
	var status string
	switch {
	case st.IsPlaying && !st.IsPaused:
		status = "▶ In riproduzione"
	case st.IsPaused:
		status = "⏸ In pausa"
	default:
		status = "⏹ Fermo"
	}
	if st.IsMuted {
		status += " 🔇"
	}
	parts = append(parts, status)
	parts = append(parts, fmt.Sprintf("🔊 %d%%", st.Volume))
	if len(parts) == 0 {
		return "Radio Player"
	}
	return strings.Join(parts, " | ")
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}
