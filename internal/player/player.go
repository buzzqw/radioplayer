package player

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/config"
	"github.com/buzzqw/radioplayer/internal/fileutil"
	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/buzzqw/radioplayer/internal/m3u"
	"github.com/buzzqw/radioplayer/internal/metadata"
	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/mpris"
	"github.com/buzzqw/radioplayer/internal/mpv"
	"github.com/buzzqw/radioplayer/internal/notify"
	"github.com/buzzqw/radioplayer/internal/radiobrowser"
	"github.com/buzzqw/radioplayer/internal/tray"
)

// Options configures RadioPlayer at startup.
type Options struct {
	AudioDevice   string
	Color         bool
	NoEmoji       bool
	NoMouse       bool
	NoAnimation   bool
	UseTray       bool
	StrictTLS     bool
	InitialVolume *int
	Debug         bool
	NoUpdateCheck bool
}

// VisibleEntry pairs a global station index with its RadioStation.
type VisibleEntry struct {
	GlobalIndex int
	Station     models.RadioStation
}

type pendingDelete struct {
	index int
	at    time.Time
}

type deletedStation struct {
	station models.RadioStation
	index   int
	at      time.Time
}

var (
	eqPresets = []string{
		"",
		"equalizer=f=100:width=200:g=3,equalizer=f=200:width=200:g=3",
		"equalizer=f=3000:width=1000:g=-2",
		"equalizer=f=100:width=200:g=6,equalizer=f=10000:width=2000:g=-3",
		"equalizer=f=400:width=400:g=4,equalizer=f=2500:width=1000:g=2",
	}
	eqNames      = []string{"Flat", "Bass Boost", "Voice", "Classical", "Rock"}
	sanitizeFile = regexp.MustCompile(`[^\w -]`)
)

// EditorState holds the modal form state for adding or editing a station.
type EditorState struct {
	Active     bool
	IsEdit     bool
	EditIndex  int
	FocusField int // 0=Name, 1=URL, 2=Group
	Cursor     int // rune offset in the focused field
	Name       string
	URL        string
	Group      string
	Error      string
}

type cueTrack struct {
	Artist string
	Title  string
	Offset time.Duration
}

// Snapshot is an immutable view of RadioPlayer state used for rendering.
type Snapshot struct {
	Stations            []models.RadioStation
	VisibleEntries      []VisibleEntry
	FilteredPositions   map[int]int
	State               models.PlayerState
	PreviewStation      *models.RadioStation
	IsRecording         bool
	LoggingEnabled      bool
	TempMessage         string
	ShowHistoryOverlay  bool
	HistorySelectedIdx  int
	HistorySearchMode   bool
	HistorySearchQuery  string
	ShowGroupOverlay    bool
	GroupOverlayIdx     int
	ShowHelpOverlay     bool
	ShowPlaylistOverlay bool
	PlaylistChoices     []string
	PlaylistOverlayIdx  int
	ShowAudioDevOverlay bool
	AudioDeviceChoices  []mpv.AudioDeviceOption
	AudioDevOverlayIdx  int
	AudioOutputDev      string
	Editor              EditorState
	SearchMode          bool
	SearchQuery         string
	SearchOrder         string
	SearchResults       []models.RadioStation
	SearchSelectedIdx   int
	SearchLoading       bool
	SearchError         string
	SearchHasMore       bool
	SearchLoadingMore   bool
	LastSearchedQuery   string
	LocalSearchMode     bool
	LocalSearchQuery    string
	InlineDiscoveries   []models.RadioStation
	InlineSelectedIdx   int
	InlineLoading       bool
	InlineError         string
	NumberInputMode     bool
	NumberBuffer        string
	JumpInputMode       bool
	GroupFilter         *string
	AvailableGroups     []string
	Favorites           map[string]bool
	ShowFavoritesOnly   bool
	EqPresetIdx         int
	EqPresetName        string
	Theme               string
	AutoReconnect       bool
	UpdateAvailable     bool
	UpdateVersion       string
	ShowUpdateOverlay   bool
	UpdateSelectedIdx   int
	UpdateBusy          bool
	UpdateProgress      int
	UpdateStatus        string
	UpdateError         string
	UpdateDone          bool
	SleepRemaining      time.Duration
	PendingDelete       bool
	HealthStatus        map[string]string
	HealthChecking      bool
	SessionStartTime    time.Time
	HistoryEntries      []models.HistoryEntry
	RecentHistory       []models.HistoryEntry
	Color               bool
}

// RadioPlayer holds all playback, playlist, metadata, and UI state.
type RadioPlayer struct {
	mu sync.RWMutex

	Options Options

	Stations []models.RadioStation
	State    models.PlayerState

	mpvController   *mpv.Controller
	metadataMonitor *metadata.Monitor
	History         *metadata.History
	historyFile     string
	radioBrowser    *radiobrowser.API
	Tray            *tray.Manager
	mprisSvc        *mpris.Service

	running           bool
	lastNotifiedTitle string
	playGeneration    uint64
	statsStopCh       chan struct{}
	icyFallbackSent   bool
	playStartedAt     time.Time

	NumberInputMode bool
	NumberBuffer    string
	JumpInputMode   bool

	AutoReconnect     bool
	reconnectAttempts int

	IsRecording     bool
	recordingCmd    *exec.Cmd
	recordingStdin  io.WriteCloser
	recordingWaitCh chan error
	recordingFile   string
	recordingViaMPV bool
	recStartTime    time.Time
	recCueTracks    []cueTrack

	LoggingEnabled bool

	TempMessage     string
	tempMessageTime time.Time

	ShowHistoryOverlay bool
	HistorySelectedIdx int
	HistorySearchMode  bool
	HistorySearchQuery string

	SearchMode        bool
	SearchQuery       string
	SearchOrder       string
	SearchResults     []models.RadioStation
	SearchSelectedIdx int
	SearchLoading     bool
	SearchError       string
	searchOffset      int
	SearchHasMore     bool
	SearchLoadingMore bool
	searchTimer       *time.Timer
	LastSearchedQuery string
	PreviewStation    *models.RadioStation

	M3UFilePath    string
	lastM3U        string
	lastStationURL string

	GroupFilter     *string
	AvailableGroups []string

	Favorites         map[string]bool
	ShowFavoritesOnly bool

	LocalSearchMode   bool
	LocalSearchQuery  string
	inlineDiscoveries []models.RadioStation
	InlineSelectedIdx int
	inlineLoading     bool
	inlineError       string
	inlineTimer       *time.Timer
	inlineCancel      context.CancelFunc

	filteredCache     []VisibleEntry
	filteredPositions map[int]int
	filteredDirty     bool

	collectionsVer       uint64
	cachedCollectionsVer uint64
	cachedStations       []models.RadioStation
	cachedFavorites      map[string]bool
	cachedHealth         map[string]string
	cachedGroups         []string

	pendingDelete *pendingDelete
	lastDeleted   *deletedStation

	ShowGroupOverlay bool
	GroupOverlayIdx  int

	configSaveTimer *time.Timer
	configMu        sync.Mutex
	fileMu          sync.Mutex

	EqPresetIdx     int
	ShowHelpOverlay bool
	Theme           string

	CheckUpdates    bool
	LastUpdateCheck int64
	SkippedVersion  string

	UpdateAvailable   bool
	UpdateVersion     string
	UpdateURL         string
	updateAssetURL    string
	updateSumsURL     string
	ShowUpdateOverlay bool
	UpdateSelectedIdx int
	UpdateBusy        bool
	UpdateProgress    int
	UpdateStatus      string
	UpdateError       string
	UpdateDone        bool

	showPlaylistOverlay bool
	playlistChoices     []string
	playlistOverlayIdx  int

	showAudioDevOverlay bool
	audioDevChoices     []mpv.AudioDeviceOption
	audioDevOverlayIdx  int

	editor EditorState

	healthStatus   map[string]string
	healthChecking bool
	healthCancel   context.CancelFunc

	sleepDeadline *time.Time
	sleepMinutes  int
	sleepOrigVol  *int

	SessionStartTime time.Time

	onRefresh func()
	onQuit    func()
}

// New creates and initializes a RadioPlayer, checking that MPV is available.
func New(opts Options) (*RadioPlayer, error) {
	if !mpv.CheckMPV() {
		return nil, mpv.ErrMPVNotFound
	}

	p := &RadioPlayer{
		Options:          opts,
		State:            models.NewPlayerState(),
		mpvController:    mpv.NewController("", opts.AudioDevice),
		History:          metadata.NewHistory(100),
		historyFile:      filepath.Join(config.GetConfigDir(), "history.json"),
		radioBrowser:     radiobrowser.NewAPI(opts.StrictTLS),
		running:          true,
		AutoReconnect:    true,
		SearchOrder:      "votes",
		Theme:            "cyber",
		Favorites:        make(map[string]bool),
		healthStatus:     make(map[string]string),
		filteredDirty:    true,
		SessionStartTime: time.Now(),
	}

	p.History.Load(p.historyFile)
	p.metadataMonitor = metadata.NewMonitor(p.onMetadataUpdate)

	p.Tray = tray.New(tray.Actions{
		GetState:        p.traySnapshot,
		TogglePlayPause: p.TogglePlayPause,
		Stop:            p.Stop,
		NextStation: func() {
			p.ChangeSelection(1)
			p.PlaySelected()
		},
		PrevStation: func() {
			p.ChangeSelection(-1)
			p.PlaySelected()
		},
		ToggleMute:   p.ToggleMute,
		ChangeVolume: p.ChangeVolume,
		SetVolume: func(value int) {
			if value < 0 {
				value = 0
			} else if value > 100 {
				value = 100
			}
			p.mu.RLock()
			cur := p.State.Volume
			p.mu.RUnlock()
			p.ChangeVolume(value - cur)
		},
		Quit: p.RequestQuit,
	})

	p.mprisSvc = mpris.New(mpris.Actions{
		PlayPause: p.TogglePlayPause,
		Play: func() {
			p.mu.RLock()
			playing := p.State.IsPlaying
			paused := p.State.IsPaused
			p.mu.RUnlock()
			if !playing || paused {
				p.TogglePlayPause()
			}
		},
		Pause: func() {
			p.mu.RLock()
			playing := p.State.IsPlaying
			paused := p.State.IsPaused
			p.mu.RUnlock()
			if playing && !paused {
				p.TogglePlayPause()
			}
		},
		Stop: p.Stop,
		Next: func() { p.NextStation(1) },
		Prev: func() { p.NextStation(-1) },
		SetVolume: func(vol int) {
			p.mu.RLock()
			cur := p.State.Volume
			p.mu.RUnlock()
			p.ChangeVolume(vol - cur)
		},
		Quit: p.RequestQuit,
	})

	p.loadUserConfig()
	if opts.InitialVolume != nil {
		v := *opts.InitialVolume
		if v < 0 {
			v = 0
		} else if v > 100 {
			v = 100
		}
		p.State.Volume = v
	}
	if opts.Debug {
		p.LoggingEnabled = true
		logging.Default().EnableFileLogging()
	}

	logging.Default().Info("Inizializzato RadioPlayer (Go BubbleTea UI)")
	p.maybeCheckUpdates()
	return p, nil
}

// SetCallbacks wires UI refresh and quit callbacks (typically BubbleTea Program.Send / Quit).
func (p *RadioPlayer) SetCallbacks(onRefresh, onQuit func()) {
	p.mu.Lock()
	p.onRefresh = onRefresh
	p.onQuit = onQuit
	p.mu.Unlock()
}

func (p *RadioPlayer) notifyUI() {
	p.mu.RLock()
	cb := p.onRefresh
	p.mu.RUnlock()
	if cb != nil {
		cb()
	}
}

// RequestQuit triggers a clean shutdown of the player and UI.
func (p *RadioPlayer) RequestQuit() {
	p.mu.Lock()
	p.running = false
	quit := p.onQuit
	p.mu.Unlock()
	if quit != nil {
		quit()
	}
}

func (p *RadioPlayer) traySnapshot() tray.StateSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var stationName string
	if p.State.PlayingStationIndex >= 0 && p.State.PlayingStationIndex < len(p.Stations) {
		stationName = p.Stations[p.State.PlayingStationIndex].Name
	} else if p.PreviewStation != nil {
		stationName = p.PreviewStation.Name
	}
	return tray.StateSnapshot{
		IsPlaying:   p.State.IsPlaying,
		IsPaused:    p.State.IsPaused,
		IsMuted:     p.State.IsMuted,
		Volume:      p.State.Volume,
		StationName: stationName,
		Song:        p.State.StreamInfo.Song,
	}
}

func (p *RadioPlayer) loadUserConfig() {
	cfg := config.LoadConfig()
	p.State.Volume = cfg.Volume
	p.State.ShowSongPopups = cfg.ShowSongPopups
	p.AutoReconnect = cfg.AutoReconnect
	if cfg.LoggingEnabled {
		p.LoggingEnabled = true
		logging.Default().EnableFileLogging()
	}
	for _, fav := range cfg.Favorites {
		if fav != "" {
			p.Favorites[fav] = true
		}
	}
	p.ShowFavoritesOnly = cfg.FavoritesOnly
	p.GroupFilter = cfg.GroupFilter
	if cfg.EqPresetIdx >= 0 && cfg.EqPresetIdx < len(eqPresets) {
		p.EqPresetIdx = cfg.EqPresetIdx
	}
	if cfg.LastM3U != nil && *cfg.LastM3U != "" {
		if info, err := os.Stat(*cfg.LastM3U); err == nil && !info.IsDir() {
			p.lastM3U = *cfg.LastM3U
		}
	}
	if cfg.LastStation != nil && *cfg.LastStation != "" {
		p.lastStationURL = *cfg.LastStation
	}
	if cfg.Theme != "" {
		p.Theme = cfg.Theme
	}
	p.CheckUpdates = cfg.CheckUpdates
	p.LastUpdateCheck = cfg.LastUpdateCheck
	p.SkippedVersion = cfg.SkippedVersion
}

func (p *RadioPlayer) SaveUserConfig() {
	p.mu.RLock()
	m3uPath := p.M3UFilePath
	if m3uPath == "" {
		m3uPath = p.lastM3U
	}
	var m3uPtr *string
	if m3uPath != "" {
		s := m3uPath
		m3uPtr = &s
	}
	selectedURL := p.lastStationURL
	if p.State.SelectedStationIndex >= 0 && p.State.SelectedStationIndex < len(p.Stations) {
		selectedURL = p.Stations[p.State.SelectedStationIndex].URL
	}
	var lastStPtr *string
	if selectedURL != "" {
		s := selectedURL
		lastStPtr = &s
	}
	favs := make([]string, 0, len(p.Favorites))
	for url := range p.Favorites {
		favs = append(favs, url)
	}
	sort.Strings(favs)
	var groupPtr *string
	if p.GroupFilter != nil {
		s := *p.GroupFilter
		groupPtr = &s
	}
	cfg := config.Config{
		Volume:          p.State.Volume,
		ShowSongPopups:  p.State.ShowSongPopups,
		LoggingEnabled:  p.LoggingEnabled,
		AutoReconnect:   p.AutoReconnect,
		LastM3U:         m3uPtr,
		LastStation:     lastStPtr,
		Favorites:       favs,
		FavoritesOnly:   p.ShowFavoritesOnly,
		GroupFilter:     groupPtr,
		EqPresetIdx:     p.EqPresetIdx,
		Theme:           p.Theme,
		CheckUpdates:    p.CheckUpdates,
		LastUpdateCheck: p.LastUpdateCheck,
		SkippedVersion:  p.SkippedVersion,
		// Not owned by the player: keep whatever the CLI stored.
		ShortcutPrompt: config.LoadConfig().ShortcutPrompt,
	}
	p.mu.RUnlock()

	p.configMu.Lock()
	defer p.configMu.Unlock()
	if err := config.SaveConfig(cfg); err != nil {
		logging.Default().Error("Errore salvataggio config: %v", err)
	}
}

func (p *RadioPlayer) scheduleConfigSave() {
	p.mu.Lock()
	if p.configSaveTimer != nil {
		p.configSaveTimer.Stop()
	}
	p.configSaveTimer = time.AfterFunc(1*time.Second, p.SaveUserConfig)
	p.mu.Unlock()
}

func (p *RadioPlayer) cancelConfigSave() {
	p.mu.Lock()
	if p.configSaveTimer != nil {
		p.configSaveTimer.Stop()
		p.configSaveTimer = nil
	}
	p.mu.Unlock()
}

// Cleanup shuts down playback, recording, tray, config, and history cleanly.
func (p *RadioPlayer) Cleanup() {
	p.mu.Lock()
	p.running = false
	if p.searchTimer != nil {
		p.searchTimer.Stop()
		p.searchTimer = nil
	}
	if p.inlineTimer != nil {
		p.inlineTimer.Stop()
		p.inlineTimer = nil
	}
	if p.inlineCancel != nil {
		p.inlineCancel()
		p.inlineCancel = nil
	}
	p.mu.Unlock()

	p.cancelConfigSave()
	p.StopHealthCheck()
	p.Stop()
	p.metadataMonitor.Stop()
	p.mpvController.CleanupSocketDir()
	if p.mprisSvc != nil {
		p.mprisSvc.Close()
	}
	if p.Options.UseTray {
		p.Tray.Stop()
	}
	p.SaveUserConfig()
	_ = p.History.Export(p.historyFile)
}

// IsAnimating returns true if the UI needs fast animation ticks (playing, searching, or health checking).
func (p *RadioPlayer) IsAnimating() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return (p.State.IsPlaying && !p.State.IsPaused) || p.SearchLoading || p.SearchLoadingMore || p.healthChecking || p.inlineLoading
}

func (p *RadioPlayer) invalidateFilteredLocked() {
	p.filteredDirty = true
	p.filteredCache = nil
	p.filteredPositions = nil
	p.collectionsVer++
}

func (p *RadioPlayer) getVisibleEntriesLocked() ([]VisibleEntry, map[int]int) {
	if !p.filteredDirty && p.filteredCache != nil {
		return p.filteredCache, p.filteredPositions
	}

	var pq radiobrowser.ParsedQuery
	hasQuery := p.LocalSearchMode && strings.TrimSpace(p.LocalSearchQuery) != ""
	if hasQuery {
		pq = radiobrowser.ParseSmartQuery(p.LocalSearchQuery)
	}

	entries := make([]VisibleEntry, 0, len(p.Stations))
	positions := make(map[int]int, len(p.Stations))

	for i, st := range p.Stations {
		if p.GroupFilter != nil && st.Group() != *p.GroupFilter {
			continue
		}
		if p.ShowFavoritesOnly && !p.Favorites[st.URL] {
			continue
		}
		if hasQuery {
			if ok, _ := pq.MatchStationText(radiobrowser.StationSearchHaystack(st)); !ok {
				continue
			}
		}
		positions[i] = len(entries)
		entries = append(entries, VisibleEntry{GlobalIndex: i, Station: st})
	}

	p.filteredCache = entries
	p.filteredPositions = positions
	p.filteredDirty = false
	return entries, positions
}

func (p *RadioPlayer) ensureSelectionVisibleLocked() {
	entries, positions := p.getVisibleEntriesLocked()
	if len(entries) == 0 {
		return
	}
	if _, ok := positions[p.State.SelectedStationIndex]; !ok {
		p.State.SelectedStationIndex = entries[0].GlobalIndex
	}
}

func (p *RadioPlayer) refreshGroupsLocked() {
	set := make(map[string]struct{})
	for _, st := range p.Stations {
		set[st.Group()] = struct{}{}
	}
	groups := make([]string, 0, len(set))
	for g := range set {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	p.AvailableGroups = groups
}

// LoadM3U parses and activates an M3U playlist file.
func (p *RadioPlayer) LoadM3U(filePath string) bool {
	stations, err := m3u.ParseFile(filePath)
	if err != nil {
		logging.Default().Error("Errore caricamento M3U: %v", err)
		return false
	}
	if len(stations) == 0 {
		logging.Default().Warn("Nessuna stazione trovata nel file M3U")
		return false
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}

	p.mu.Lock()
	p.Stations = stations
	p.M3UFilePath = absPath
	p.lastM3U = absPath
	p.invalidateFilteredLocked()
	p.refreshGroupsLocked()
	if p.GroupFilter != nil {
		found := false
		for _, g := range p.AvailableGroups {
			if g == *p.GroupFilter {
				found = true
				break
			}
		}
		if !found {
			p.GroupFilter = nil
		}
	}
	if p.State.SelectedStationIndex < 0 {
		p.State.SelectedStationIndex = 0
	} else if p.State.SelectedStationIndex >= len(p.Stations) {
		p.State.SelectedStationIndex = len(p.Stations) - 1
	}
	if p.lastStationURL != "" {
		for i, st := range p.Stations {
			if st.URL == p.lastStationURL {
				p.State.SelectedStationIndex = i
				break
			}
		}
	}
	p.ensureSelectionVisibleLocked()
	p.mu.Unlock()

	logging.Default().Info("Caricate %d stazioni da %s", len(stations), filePath)
	p.SaveUserConfig()
	p.notifyUI()
	return true
}

func (p *RadioPlayer) showTempMessageLocked(msg string) {
	p.TempMessage = msg
	p.tempMessageTime = time.Now()
}

// ShowTempMessage sets a temporary status banner visible for 2 seconds.
func (p *RadioPlayer) ShowTempMessage(msg string) {
	p.mu.Lock()
	p.showTempMessageLocked(msg)
	p.mu.Unlock()
	p.notifyUI()
}

// ExpireTempMessage clears TempMessage if older than 2 seconds. Returns true if cleared.
func (p *RadioPlayer) ExpireTempMessage() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.TempMessage != "" && time.Since(p.tempMessageTime) >= 2*time.Second {
		p.TempMessage = ""
		return true
	}
	return false
}

func (p *RadioPlayer) playingStationNameLocked() string {
	if p.PreviewStation != nil {
		return p.PreviewStation.Name
	}
	idx := p.State.PlayingStationIndex
	if idx >= 0 && idx < len(p.Stations) {
		return p.Stations[idx].Name
	}
	return ""
}

func (p *RadioPlayer) currentStreamURLLocked() string {
	if p.PreviewStation != nil {
		return p.PreviewStation.URL
	}
	idx := p.State.PlayingStationIndex
	if idx >= 0 && idx < len(p.Stations) {
		return p.Stations[idx].URL
	}
	return ""
}

func (p *RadioPlayer) onMetadataUpdate(key, value string) {
	p.mu.Lock()
	if !p.State.IsPlaying {
		p.mu.Unlock()
		return
	}
	logging.Default().Info("Metadata update: %s = %s", key, value)

	switch key {
	case "bitrate":
		if p.State.StreamInfo.Bitrate == "" {
			p.State.StreamInfo.Bitrate = value
		}
		p.mu.Unlock()
		p.notifyUI()
		return

	case "stream_title":
		oldTitle := p.State.StreamInfo.Title
		if value == "" && oldTitle != "" {
			p.mu.Unlock()
			return
		}

		stationName := p.playingStationNameLocked()
		if strings.Contains(value, " - ") {
			if stationName != "" && strings.HasPrefix(strings.ToLower(value), strings.ToLower(stationName)+" - ") {
				value = strings.TrimSpace(value[len(stationName)+3:])
				if value == "" {
					p.mu.Unlock()
					return
				}
			}
			parts := strings.SplitN(value, " - ", 2)
			artist := strings.TrimSpace(parts[0])
			song := strings.TrimSpace(parts[1])

			if artist != p.State.StreamInfo.Artist || song != p.State.StreamInfo.Song {
				now := time.Now()
				p.State.StreamInfo.Artist = artist
				p.State.StreamInfo.Song = song
				p.State.StreamInfo.Title = value
				p.State.StreamInfo.SongStartTime = &now
				p.State.StreamInfo.PauseStartTime = nil
				p.State.StreamInfo.TotalPauseTime = 0

				if p.State.PlayingStationIndex >= 0 || p.PreviewStation != nil {
					histStation := stationName
					if histStation == "" {
						histStation = "Anteprima"
					}
					p.History.Add(artist, song, histStation)
				}
				if p.IsRecording {
					p.recCueTracks = append(p.recCueTracks, cueTrack{
						Artist: artist,
						Title:  song,
						Offset: time.Since(p.recStartTime),
					})
				}

				shouldNotify := p.State.ShowSongPopups && oldTitle != "" && value != p.lastNotifiedTitle
				if shouldNotify {
					p.lastNotifiedTitle = value
				}
				p.showTempMessageLocked("🎵 " + artist + " - " + song)
				p.mu.Unlock()

				if shouldNotify {
					notify.Show(artist + " - " + song)
				}
				logging.Default().Info("Nuovo brano: %s - %s", artist, song)
				p.Tray.Update()
				p.updateMPRIS()
				p.notifyUI()
				return
			}
		} else if value != p.State.StreamInfo.Song {
			now := time.Now()
			p.State.StreamInfo.Artist = ""
			p.State.StreamInfo.Song = value
			p.State.StreamInfo.Title = value
			p.State.StreamInfo.SongStartTime = &now
			p.State.StreamInfo.PauseStartTime = nil
			p.State.StreamInfo.TotalPauseTime = 0

			if p.State.PlayingStationIndex >= 0 || p.PreviewStation != nil {
				histStation := stationName
				if histStation == "" {
					histStation = "Anteprima"
				}
				p.History.Add("", value, histStation)
			}
			if p.IsRecording {
				p.recCueTracks = append(p.recCueTracks, cueTrack{
					Title:  value,
					Offset: time.Since(p.recStartTime),
				})
			}

			shouldNotify := p.State.ShowSongPopups && oldTitle != "" && value != p.lastNotifiedTitle
			if shouldNotify {
				p.lastNotifiedTitle = value
			}
			p.showTempMessageLocked("🎵 " + value)
			p.mu.Unlock()

			if shouldNotify {
				notify.Show(value)
			}
			logging.Default().Info("Nuovo brano: %s", value)
			p.Tray.Update()
			p.updateMPRIS()
			p.notifyUI()
			return
		}
	}
	p.mu.Unlock()
}

func (p *RadioPlayer) applyEQPreset(eqIdx int) {
	if eqIdx > 0 && eqIdx < len(eqPresets) {
		p.mpvController.IPC.SendCommand("af", "set", eqPresets[eqIdx])
	}
}

// PlaySelected starts playback of the currently selected visible station.
func (p *RadioPlayer) PlaySelected() {
	p.mu.Lock()
	if len(p.Stations) == 0 {
		p.mu.Unlock()
		return
	}
	entries, positions := p.getVisibleEntriesLocked()
	if len(entries) == 0 {
		p.showTempMessageLocked("📻 Nessuna stazione visibile con i filtri attivi")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	idx := p.State.SelectedStationIndex
	if idx < 0 || idx >= len(p.Stations) {
		p.showTempMessageLocked("📻 Seleziona una stazione visibile")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	if _, ok := positions[idx]; !ok {
		p.showTempMessageLocked("📻 Seleziona una stazione visibile")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	station := p.Stations[idx]
	vol := p.State.Volume
	p.mu.Unlock()

	logging.Default().Info("Play stazione: %s", station.Name)
	p.Stop()

	if !p.mpvController.Start(station.URL, vol) {
		p.ShowTempMessage("❌ Impossibile riprodurre " + station.Name)
		logging.Default().Error("Impossibile avviare riproduzione")
		return
	}

	now := time.Now()
	stopCh := make(chan struct{})
	p.mu.Lock()
	p.playGeneration++
	gen := p.playGeneration
	if p.statsStopCh != nil {
		close(p.statsStopCh)
	}
	p.statsStopCh = stopCh
	p.icyFallbackSent = false
	p.metadataMonitor.ResetReceived()
	p.playStartedAt = now
	p.State.IsPlaying = true
	p.State.IsPaused = false
	p.State.PlayingStationIndex = idx
	p.State.StreamInfo = models.StreamInfo{
		StartTime:     &now,
		SongStartTime: &now,
	}
	muted := p.State.IsMuted
	eqIdx := p.EqPresetIdx
	p.mu.Unlock()

	p.applyEQPreset(eqIdx)
	p.mpvController.SetMute(muted)
	go p.statsMonitorLoop(gen, stopCh)

	logging.Default().Info("Riproduzione avviata")
	p.Tray.Update()
	p.updateMPRIS()
	p.notifyUI()
}

// Stop halts playback and stops recording/metadata/MPV.
func (p *RadioPlayer) Stop() {
	p.mu.Lock()
	p.playGeneration++
	if p.statsStopCh != nil {
		close(p.statsStopCh)
		p.statsStopCh = nil
	}
	p.icyFallbackSent = false
	isRec := p.IsRecording
	p.mu.Unlock()

	p.metadataMonitor.ResetReceived()
	if isRec {
		p.StopRecording()
	}
	p.metadataMonitor.Stop()
	p.mpvController.Stop()

	p.mu.Lock()
	p.State.IsPlaying = false
	p.State.IsPaused = false
	p.State.PlayingStationIndex = -1
	p.State.StreamInfo = models.StreamInfo{}
	p.PreviewStation = nil
	p.mu.Unlock()

	p.Tray.Update()
	p.updateMPRIS()
	p.notifyUI()
}

// StopPlayback handles explicit user stop with UI feedback.
func (p *RadioPlayer) StopPlayback() {
	p.mu.RLock()
	playing := p.State.IsPlaying
	p.mu.RUnlock()
	if !playing {
		p.ShowTempMessage("⏹ Nessuna riproduzione attiva")
		return
	}
	p.Stop()
	p.ShowTempMessage("⏹ Riproduzione fermata")
}

// NextStation moves selection by delta and starts playing if already playing.
func (p *RadioPlayer) NextStation(delta int) {
	p.mu.RLock()
	hasStations := len(p.Stations) > 0
	wasPlaying := p.State.IsPlaying
	p.mu.RUnlock()
	if !hasStations {
		return
	}
	p.ChangeSelection(delta)
	if wasPlaying {
		p.PlaySelected()
	}
}

// TogglePlayPause toggles play/pause or switches to the selected station.
func (p *RadioPlayer) TogglePlayPause() {
	p.mu.Lock()
	if len(p.Stations) == 0 {
		p.mu.Unlock()
		return
	}
	isPlaying := p.State.IsPlaying
	playingIdx := p.State.PlayingStationIndex
	selectedIdx := p.State.SelectedStationIndex
	isPaused := p.State.IsPaused
	p.mu.Unlock()

	if !isPlaying || playingIdx != selectedIdx {
		p.PlaySelected()
		return
	}

	if isPaused {
		if !p.mpvController.SetPause(false) {
			p.ShowTempMessage("❌ Impossibile riprendere lo stream")
			return
		}
		p.mu.Lock()
		p.State.IsPaused = false
		if p.State.StreamInfo.PauseStartTime != nil {
			p.State.StreamInfo.TotalPauseTime += time.Since(*p.State.StreamInfo.PauseStartTime)
			p.State.StreamInfo.PauseStartTime = nil
		}
		p.mu.Unlock()
		logging.Default().Info("Riproduzione ripresa")
	} else {
		if !p.mpvController.SetPause(true) {
			p.ShowTempMessage("❌ Impossibile mettere in pausa")
			return
		}
		now := time.Now()
		p.mu.Lock()
		p.State.IsPaused = true
		p.State.StreamInfo.PauseStartTime = &now
		p.mu.Unlock()
		logging.Default().Info("Riproduzione in pausa")
	}
	p.Tray.Update()
	p.updateMPRIS()
	p.notifyUI()
}

// ChangeVolume adjusts volume by delta (clamped 0..100).
func (p *RadioPlayer) ChangeVolume(delta int) {
	p.mu.Lock()
	vol := p.State.Volume + delta
	if vol < 0 {
		vol = 0
	} else if vol > 100 {
		vol = 100
	}
	p.State.Volume = vol
	isPlaying := p.State.IsPlaying
	p.mu.Unlock()

	if isPlaying {
		p.mpvController.SetVolume(vol)
	}
	p.Tray.Update()
	p.updateMPRIS()
	p.scheduleConfigSave()
	p.notifyUI()
}

// ToggleMute toggles mute state.
func (p *RadioPlayer) ToggleMute() {
	p.mu.Lock()
	p.State.IsMuted = !p.State.IsMuted
	muted := p.State.IsMuted
	isPlaying := p.State.IsPlaying
	p.mu.Unlock()

	if isPlaying {
		p.mpvController.SetMute(muted)
	}
	p.Tray.Update()
	p.notifyUI()
}

// ChangeSelection moves selection within visible entries by delta (wrapping around).
func (p *RadioPlayer) ChangeSelection(delta int) {
	p.mu.Lock()
	if len(p.Stations) == 0 {
		p.mu.Unlock()
		return
	}
	entries, positions := p.getVisibleEntriesLocked()
	if len(entries) == 0 {
		p.mu.Unlock()
		return
	}
	pos, ok := positions[p.State.SelectedStationIndex]
	var newIdx int
	if !ok {
		if delta >= 0 {
			newIdx = entries[0].GlobalIndex
		} else {
			newIdx = entries[len(entries)-1].GlobalIndex
		}
	} else {
		n := len(entries)
		nextPos := ((pos+delta)%n + n) % n
		newIdx = entries[nextPos].GlobalIndex
	}
	p.State.SelectedStationIndex = newIdx
	p.mu.Unlock()
	p.notifyUI()
}

// SelectFirstOrLast selects the first (first=true) or last (first=false) visible station.
func (p *RadioPlayer) SelectFirstOrLast(first bool) {
	p.mu.Lock()
	entries, _ := p.getVisibleEntriesLocked()
	if len(entries) > 0 {
		if first {
			p.State.SelectedStationIndex = entries[0].GlobalIndex
		} else {
			p.State.SelectedStationIndex = entries[len(entries)-1].GlobalIndex
		}
	}
	p.mu.Unlock()
	p.notifyUI()
}

// SelectByNumber jumps to a 1-based global station number, clearing filters if hidden.
func (p *RadioPlayer) SelectByNumber(number int) {
	p.mu.Lock()
	if number < 1 || number > len(p.Stations) {
		p.mu.Unlock()
		return
	}
	p.State.SelectedStationIndex = number - 1
	_, positions := p.getVisibleEntriesLocked()
	if _, ok := positions[p.State.SelectedStationIndex]; !ok {
		p.GroupFilter = nil
		p.ShowFavoritesOnly = false
		if p.LocalSearchMode {
			p.LocalSearchMode = false
			p.LocalSearchQuery = ""
		}
		p.invalidateFilteredLocked()
		p.showTempMessageLocked("📋 Filtri rimossi per mostrare la stazione")
	}
	p.mu.Unlock()
	p.notifyUI()
}

// ToggleNotifications toggles song change desktop notifications.
func (p *RadioPlayer) ToggleNotifications() {
	p.mu.Lock()
	p.State.ShowSongPopups = !p.State.ShowSongPopups
	status := "OFF"
	if p.State.ShowSongPopups {
		status = "ON"
	}
	p.showTempMessageLocked("🔔 Notifiche: " + status)
	p.mu.Unlock()

	p.SaveUserConfig()
	p.notifyUI()
}

// ToggleLogging toggles rotating file logging.
func (p *RadioPlayer) ToggleLogging() {
	p.mu.Lock()
	p.LoggingEnabled = !p.LoggingEnabled
	enabled := p.LoggingEnabled
	status := "OFF"
	if enabled {
		status = "ON"
	}
	p.showTempMessageLocked("📝 Logging: " + status)
	p.mu.Unlock()

	if enabled {
		logging.Default().EnableFileLogging()
		logging.Default().Info("Logging abilitato dall'utente")
	} else {
		logging.Default().DisableFileLogging()
	}
	p.SaveUserConfig()
	p.notifyUI()
}

// ToggleRecording starts or stops recording the current stream.
func (p *RadioPlayer) ToggleRecording() {
	p.mu.RLock()
	playing := p.State.IsPlaying
	rec := p.IsRecording
	p.mu.RUnlock()

	if !playing {
		p.ShowTempMessage("❌ Avvia prima una stazione")
		return
	}
	if rec {
		p.StopRecording()
	} else {
		p.StartRecording()
	}
}

// StartRecording starts stream recording via ffmpeg, falling back to mpv stream-record.
func (p *RadioPlayer) StartRecording() {
	p.mu.Lock()
	if p.IsRecording || !p.State.IsPlaying {
		p.mu.Unlock()
		return
	}
	streamURL := p.currentStreamURLLocked()
	if streamURL == "" {
		p.showTempMessageLocked("❌ Nessuno stream da registrare")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	displayName := p.playingStationNameLocked()
	if displayName == "" {
		displayName = "stream"
	}
	codec := strings.ToLower(p.State.StreamInfo.Codec)
	p.mu.Unlock()

	ts := time.Now().Format("20060102_150405")
	clean := strings.TrimSpace(sanitizeFile.ReplaceAllString(displayName, ""))
	if len(clean) > 30 {
		clean = strings.TrimSpace(clean[:30])
	}
	if clean == "" {
		clean = "stream"
	}

	ext := ".mka"
	if strings.Contains(strings.ToLower(streamURL), ".m3u8") {
		ext = ".ts"
	} else {
		switch codec {
		case "mp3":
			ext = ".mp3"
		case "aac":
			ext = ".aac"
		case "opus":
			ext = ".opus"
		case "vorbis":
			ext = ".ogg"
		}
	}
	recFile := fmt.Sprintf("recording_%s_%s%s", clean, ts, ext)

	cmd := exec.Command("ffmpeg", ffmpegRecordArgs(streamURL, recFile)...)
	// ffmpeg is stopped by sending "q" on stdin: unlike a signal this also
	// works on Windows and lets ffmpeg finalize the file.
	stdin, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		if !p.startMPVRecording(recFile) {
			p.ShowTempMessage("❌ ffmpeg non installato")
			logging.Default().Error("ffmpeg non disponibile per registrazione: %v", err)
		}
		return
	}

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
		close(waitCh)
	}()

	// Wait 300ms to check if ffmpeg exits immediately (invalid URL/TLS).
	select {
	case <-waitCh:
		logging.Default().Warn("ffmpeg terminato subito, provo stream-record di mpv")
		if p.startMPVRecording(recFile) {
			return
		}
		p.ShowTempMessage("❌ Registrazione non avviata (ffmpeg/mpv)")
		return
	case <-time.After(300 * time.Millisecond):
	}

	p.mu.Lock()
	p.recordingCmd = cmd
	p.recordingStdin = stdin
	p.recordingWaitCh = waitCh
	p.recordingFile = recFile
	p.recordingViaMPV = false
	p.IsRecording = true
	p.recStartTime = time.Now()
	p.recCueTracks = nil
	if p.State.StreamInfo.Song != "" {
		p.recCueTracks = append(p.recCueTracks, cueTrack{
			Artist: p.State.StreamInfo.Artist,
			Title:  p.State.StreamInfo.Song,
			Offset: 0,
		})
	}
	p.showTempMessageLocked("🔴 Registrazione avviata: " + filepath.Base(recFile))
	p.mu.Unlock()
	logging.Default().Info("Registrazione avviata via ffmpeg: %s", recFile)
	p.notifyUI()
}

func (p *RadioPlayer) startMPVRecording(recFile string) bool {
	if !p.mpvController.IsRunning() {
		return false
	}
	if !p.mpvController.IPC.SetProperty("stream-record", recFile) {
		return false
	}
	p.mu.Lock()
	p.recordingFile = recFile
	p.recordingViaMPV = true
	p.IsRecording = true
	p.recStartTime = time.Now()
	p.recCueTracks = nil
	if p.State.StreamInfo.Song != "" {
		p.recCueTracks = append(p.recCueTracks, cueTrack{
			Artist: p.State.StreamInfo.Artist,
			Title:  p.State.StreamInfo.Song,
			Offset: 0,
		})
	}
	p.showTempMessageLocked("🔴 Registrazione avviata: " + filepath.Base(recFile))
	p.mu.Unlock()
	logging.Default().Info("Registrazione avviata via mpv: %s", recFile)
	p.notifyUI()
	return true
}

// StopRecording stops the active recording.
func (p *RadioPlayer) StopRecording() {
	p.mu.Lock()
	if !p.IsRecording {
		p.mu.Unlock()
		return
	}
	viaMPV := p.recordingViaMPV
	cmd := p.recordingCmd
	stdin := p.recordingStdin
	waitCh := p.recordingWaitCh
	recFile := p.recordingFile
	stationName := p.playingStationNameLocked()
	cueTracks := make([]cueTrack, len(p.recCueTracks))
	copy(cueTracks, p.recCueTracks)
	p.recordingViaMPV = false
	p.recordingCmd = nil
	p.recordingStdin = nil
	p.recordingWaitCh = nil
	p.IsRecording = false
	p.recordingFile = ""
	p.recCueTracks = nil
	p.mu.Unlock()

	if viaMPV {
		p.mpvController.IPC.SetProperty("stream-record", "")
		time.Sleep(500 * time.Millisecond)
	} else if cmd != nil && cmd.Process != nil {
		if stdin != nil {
			_, _ = io.WriteString(stdin, "q")
			_ = stdin.Close()
		} else {
			_ = cmd.Process.Signal(os.Interrupt)
		}
		if waitCh != nil {
			select {
			case <-waitCh:
			case <-time.After(5 * time.Second):
				_ = cmd.Process.Kill()
				<-waitCh
			}
		}
	}

	if recFile != "" {
		cueMsg := ""
		if len(cueTracks) > 0 && writeCueSheet(recFile, stationName, cueTracks) == nil {
			cueMsg = " + .cue"
		}
		if info, err := os.Stat(recFile); err == nil {
			sizeMB := float64(info.Size()) / (1024 * 1024)
			p.ShowTempMessage(fmt.Sprintf("⏹️ Registrazione salvata: %s (%.1f MB)%s", filepath.Base(recFile), sizeMB, cueMsg))
			logging.Default().Info("Registrazione salvata: %s (%.1f MB)%s", recFile, sizeMB, cueMsg)
			return
		}
	}
	p.ShowTempMessage("⏹️ Registrazione fermata")
}

// ToggleHistory toggles the song history overlay.
func (p *RadioPlayer) ToggleHistory() {
	p.mu.Lock()
	if p.ShowHistoryOverlay {
		p.ShowHistoryOverlay = false
		p.HistorySearchMode = false
		p.HistorySearchQuery = ""
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	if len(p.History.GetLast(10)) == 0 {
		p.showTempMessageLocked("📜 Cronologia vuota")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	p.ShowHistoryOverlay = true
	p.HistorySelectedIdx = 0
	p.HistorySearchMode = false
	p.HistorySearchQuery = ""
	p.mu.Unlock()
	p.notifyUI()
}

// ExportHistory saves history to a timestamped JSON file in cwd.
func (p *RadioPlayer) ExportHistory() {
	name := fmt.Sprintf("radio_history_%s.json", time.Now().Format("20060102_150405"))
	if err := p.History.Export(name); err != nil {
		p.ShowTempMessage(fmt.Sprintf("❌ Errore esportazione: %v", err))
		return
	}
	p.ShowTempMessage("💾 Salvato: " + name)
	logging.Default().Info("Cronologia salvata: %s", name)
}

// Group picker & filter

func (p *RadioPlayer) groupChoicesLocked() []*string {
	choices := make([]*string, 0, 1+len(p.AvailableGroups))
	choices = append(choices, nil)
	for i := range p.AvailableGroups {
		g := p.AvailableGroups[i]
		choices = append(choices, &g)
	}
	return choices
}

func (p *RadioPlayer) OpenGroupPicker() {
	p.mu.Lock()
	p.refreshGroupsLocked()
	if len(p.AvailableGroups) == 0 {
		p.showTempMessageLocked("📋 Nessun gruppo trovato")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	choices := p.groupChoicesLocked()
	p.GroupOverlayIdx = 0
	if p.GroupFilter != nil {
		for i, c := range choices {
			if c != nil && *c == *p.GroupFilter {
				p.GroupOverlayIdx = i
				break
			}
		}
	}
	p.ShowGroupOverlay = true
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) CloseGroupPicker() {
	p.mu.Lock()
	p.ShowGroupOverlay = false
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) MoveGroupSelection(delta int) {
	p.mu.Lock()
	choices := p.groupChoicesLocked()
	if len(choices) > 0 {
		n := len(choices)
		p.GroupOverlayIdx = ((p.GroupOverlayIdx+delta)%n + n) % n
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) applyGroupFilterLocked(group *string) {
	if group != nil {
		g := *group
		p.GroupFilter = &g
	} else {
		p.GroupFilter = nil
	}
	p.ShowGroupOverlay = false
	p.invalidateFilteredLocked()
	p.ensureSelectionVisibleLocked()
	label := "Tutti i gruppi"
	if group != nil {
		label = *group
	}
	p.showTempMessageLocked("📋 Gruppo: " + label)
}

func (p *RadioPlayer) ConfirmGroupSelection() {
	p.mu.Lock()
	choices := p.groupChoicesLocked()
	if len(choices) > 0 {
		p.applyGroupFilterLocked(choices[p.GroupOverlayIdx%len(choices)])
	}
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) CycleGroupFilter() {
	p.mu.Lock()
	p.refreshGroupsLocked()
	choices := p.groupChoicesLocked()
	if len(choices) == 1 {
		p.showTempMessageLocked("📋 Nessun gruppo trovato")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	idx := 0
	if p.GroupFilter != nil {
		for i, c := range choices {
			if c != nil && *c == *p.GroupFilter {
				idx = i
				break
			}
		}
	}
	p.applyGroupFilterLocked(choices[(idx+1)%len(choices)])
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) ToggleFavoritesOnly() {
	p.mu.Lock()
	p.ShowFavoritesOnly = !p.ShowFavoritesOnly
	p.invalidateFilteredLocked()
	p.ensureSelectionVisibleLocked()
	entries, _ := p.getVisibleEntriesLocked()
	if p.ShowFavoritesOnly && len(entries) == 0 {
		p.showTempMessageLocked("⭐ Nessun preferito: usa * per aggiungerne")
	} else if p.ShowFavoritesOnly {
		p.showTempMessageLocked("⭐ Solo preferiti: ON")
	} else {
		p.showTempMessageLocked("⭐ Solo preferiti: OFF")
	}
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) ToggleFavorite() {
	p.mu.Lock()
	idx := p.State.SelectedStationIndex
	if idx < 0 || idx >= len(p.Stations) {
		p.mu.Unlock()
		return
	}
	st := p.Stations[idx]
	if p.Favorites[st.URL] {
		delete(p.Favorites, st.URL)
		p.showTempMessageLocked("⭐ Rimossa: " + st.Name)
	} else {
		p.Favorites[st.URL] = true
		p.showTempMessageLocked("⭐ Preferita: " + st.Name)
	}
	p.invalidateFilteredLocked()
	p.ensureSelectionVisibleLocked()
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) ClearFiltersIfActive() {
	p.mu.Lock()
	if p.GroupFilter != nil || p.ShowFavoritesOnly {
		p.GroupFilter = nil
		p.ShowFavoritesOnly = false
		p.invalidateFilteredLocked()
		p.ensureSelectionVisibleLocked()
		p.showTempMessageLocked("📋 Filtri rimossi")
	}
	p.mu.Unlock()
	p.notifyUI()
}

// Local M3U search

func (p *RadioPlayer) EnterLocalSearchMode() {
	p.mu.Lock()
	p.LocalSearchMode = true
	p.LocalSearchQuery = ""
	p.inlineDiscoveries = nil
	p.InlineSelectedIdx = -1
	p.inlineLoading = false
	p.inlineError = ""
	p.invalidateFilteredLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ExitLocalSearchMode() {
	p.mu.Lock()
	if p.inlineTimer != nil {
		p.inlineTimer.Stop()
		p.inlineTimer = nil
	}
	if p.inlineCancel != nil {
		p.inlineCancel()
		p.inlineCancel = nil
	}
	p.LocalSearchMode = false
	p.LocalSearchQuery = ""
	p.inlineDiscoveries = nil
	p.InlineSelectedIdx = -1
	p.inlineLoading = false
	p.inlineError = ""
	p.invalidateFilteredLocked()
	p.ensureSelectionVisibleLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) AppendLocalSearch(s string) {
	p.mu.Lock()
	p.LocalSearchQuery += s
	p.invalidateFilteredLocked()
	entries, _ := p.getVisibleEntriesLocked()
	if len(entries) > 0 {
		p.State.SelectedStationIndex = entries[0].GlobalIndex
		p.InlineSelectedIdx = -1
	} else if len(p.inlineDiscoveries) > 0 {
		p.InlineSelectedIdx = 0
	} else {
		p.InlineSelectedIdx = -1
	}
	p.triggerInlineSearchLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) BackspaceLocalSearch() {
	p.mu.Lock()
	runes := []rune(p.LocalSearchQuery)
	if len(runes) > 0 {
		p.LocalSearchQuery = string(runes[:len(runes)-1])
		p.invalidateFilteredLocked()
		entries, _ := p.getVisibleEntriesLocked()
		if len(entries) > 0 {
			p.State.SelectedStationIndex = entries[0].GlobalIndex
			p.InlineSelectedIdx = -1
		} else if len(p.inlineDiscoveries) > 0 {
			p.InlineSelectedIdx = 0
		} else {
			p.InlineSelectedIdx = -1
		}
		p.triggerInlineSearchLocked()
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ClearLocalSearch() {
	p.mu.Lock()
	p.LocalSearchQuery = ""
	p.invalidateFilteredLocked()
	entries, _ := p.getVisibleEntriesLocked()
	if len(entries) > 0 {
		p.State.SelectedStationIndex = entries[0].GlobalIndex
	}
	p.InlineSelectedIdx = -1
	p.triggerInlineSearchLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) CycleEQ() {
	p.mu.Lock()
	p.EqPresetIdx = (p.EqPresetIdx + 1) % len(eqPresets)
	preset := eqPresets[p.EqPresetIdx]
	name := eqNames[p.EqPresetIdx]
	playing := p.State.IsPlaying
	p.showTempMessageLocked("🎧 EQ: " + name)
	p.mu.Unlock()

	if playing {
		p.mpvController.IPC.SendCommand("af", "set", preset)
	}
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) ToggleHelp() {
	p.mu.Lock()
	p.ShowHelpOverlay = !p.ShowHelpOverlay
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) JumpToLetter(letter string) {
	p.mu.Lock()
	if len(p.Stations) == 0 {
		p.mu.Unlock()
		return
	}
	entries, positions := p.getVisibleEntriesLocked()
	if len(entries) == 0 {
		p.mu.Unlock()
		return
	}
	lower := strings.ToLower(letter)
	pos := positions[p.State.SelectedStationIndex]
	for offset := 1; offset <= len(entries); offset++ {
		e := entries[(pos+offset)%len(entries)]
		if strings.HasPrefix(strings.ToLower(e.Station.Name), lower) {
			p.State.SelectedStationIndex = e.GlobalIndex
			p.showTempMessageLocked(fmt.Sprintf("🔍 %s: %s", strings.ToUpper(lower), e.Station.Name))
			p.mu.Unlock()
			p.notifyUI()
			return
		}
	}
	p.showTempMessageLocked("🔍 Nessuna stazione con " + strings.ToUpper(lower))
	p.mu.Unlock()
	p.notifyUI()
}

// Station deletion + undo

func (p *RadioPlayer) HasPendingDelete() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pendingDelete != nil
}

func (p *RadioPlayer) CancelPendingDelete(showMsg bool) {
	p.mu.Lock()
	if p.pendingDelete != nil {
		p.pendingDelete = nil
		if showMsg {
			p.showTempMessageLocked("Eliminazione annullata")
		}
	}
	p.mu.Unlock()
	if showMsg {
		p.notifyUI()
	}
}

func (p *RadioPlayer) RemoveSelectedStation() {
	p.mu.Lock()
	if len(p.Stations) == 0 || p.M3UFilePath == "" {
		p.showTempMessageLocked("❌ Nessuna stazione da rimuovere")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	idx := p.State.SelectedStationIndex
	if idx < 0 || idx >= len(p.Stations) {
		p.mu.Unlock()
		return
	}
	if p.pendingDelete != nil && p.pendingDelete.index == idx && time.Since(p.pendingDelete.at) <= 3*time.Second {
		p.pendingDelete = nil
		p.mu.Unlock()
		p.deleteStation(idx)
		return
	}
	p.pendingDelete = &pendingDelete{index: idx, at: time.Now()}
	p.showTempMessageLocked(fmt.Sprintf("⚠️  Premi 'd' di nuovo per eliminare '%s'", p.Stations[idx].Name))
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) deleteStation(idx int) {
	p.mu.RLock()
	if idx < 0 || idx >= len(p.Stations) {
		p.mu.RUnlock()
		return
	}
	needStop := p.State.PlayingStationIndex == idx
	p.mu.RUnlock()

	if needStop {
		p.Stop()
	}

	p.mu.Lock()
	if idx < 0 || idx >= len(p.Stations) {
		p.mu.Unlock()
		return
	}
	st := p.Stations[idx]
	if p.State.PlayingStationIndex > idx {
		p.State.PlayingStationIndex--
	}
	delete(p.Favorites, st.URL)
	p.Stations = append(p.Stations[:idx], p.Stations[idx+1:]...)
	p.lastDeleted = &deletedStation{station: st, index: idx, at: time.Now()}
	p.invalidateFilteredLocked()
	if len(p.Stations) == 0 {
		p.State.SelectedStationIndex = 0
	} else if p.State.SelectedStationIndex >= len(p.Stations) {
		p.State.SelectedStationIndex = len(p.Stations) - 1
	}
	p.ensureSelectionVisibleLocked()
	ok := p.saveM3UFileLocked()
	if ok {
		p.showTempMessageLocked(fmt.Sprintf("🗑️ Rimossa: %s  (u per annullare)", st.Name))
	}
	p.mu.Unlock()

	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) UndoDelete() {
	p.mu.Lock()
	if p.lastDeleted == nil {
		p.showTempMessageLocked("↩️ Nessuna eliminazione da annullare")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	del := p.lastDeleted
	if time.Since(del.at) > 15*time.Second {
		p.lastDeleted = nil
		p.showTempMessageLocked("⌛ Tempo per annullare scaduto")
		p.mu.Unlock()
		p.notifyUI()
		return
	}
	for _, s := range p.Stations {
		if s.URL == del.station.URL {
			p.lastDeleted = nil
			p.showTempMessageLocked("⚠️ La stazione e' gia' presente")
			p.mu.Unlock()
			p.notifyUI()
			return
		}
	}

	idx := del.index
	if idx < 0 {
		idx = 0
	} else if idx > len(p.Stations) {
		idx = len(p.Stations)
	}
	p.Stations = append(p.Stations, models.RadioStation{})
	copy(p.Stations[idx+1:], p.Stations[idx:])
	p.Stations[idx] = del.station
	if p.State.PlayingStationIndex >= idx {
		p.State.PlayingStationIndex++
	}
	p.State.SelectedStationIndex = idx
	p.invalidateFilteredLocked()
	p.refreshGroupsLocked()
	p.lastDeleted = nil
	if p.saveM3UFileLocked() {
		p.showTempMessageLocked("↩️ Ripristinata: " + del.station.Name)
	}
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

func (p *RadioPlayer) saveM3UFileLocked() bool {
	if p.M3UFilePath == "" {
		return false
	}
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	content := m3u.Serialize(p.Stations)
	if err := fileutil.WriteFileAtomic(p.M3UFilePath, []byte(content), 0o644); err != nil {
		logging.Default().Error("Errore salvataggio M3U: %v", err)
		p.showTempMessageLocked(fmt.Sprintf("❌ Errore salvataggio M3U: %v", err))
		return false
	}
	return true
}

// RadioBrowser search mode

func (p *RadioPlayer) EnterSearchMode() {
	p.mu.Lock()
	p.SearchMode = true
	p.SearchQuery = ""
	p.SearchOrder = "votes"
	p.SearchResults = nil
	p.SearchSelectedIdx = 0
	p.SearchLoading = false
	p.SearchError = ""
	p.searchOffset = 0
	p.SearchHasMore = false
	p.SearchLoadingMore = false
	p.LastSearchedQuery = ""
	p.mu.Unlock()
	logging.Default().Info("Entrato in modalita' ricerca RadioBrowser")
	p.notifyUI()
}

func (p *RadioPlayer) ExitSearchMode() {
	p.mu.Lock()
	if p.searchTimer != nil {
		p.searchTimer.Stop()
		p.searchTimer = nil
	}
	p.SearchMode = false
	p.mu.Unlock()
	logging.Default().Info("Uscito dalla modalita' ricerca")
	p.notifyUI()
}

func (p *RadioPlayer) MoveSearchSelection(delta int) {
	p.mu.Lock()
	if len(p.SearchResults) > 0 {
		next := p.SearchSelectedIdx + delta
		if next < 0 {
			next = 0
		} else if next >= len(p.SearchResults) {
			next = len(p.SearchResults) - 1
		}
		p.SearchSelectedIdx = next
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) AppendSearchQuery(s string) {
	p.mu.Lock()
	p.SearchQuery += s
	p.triggerSearchLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) BackspaceSearchQuery() {
	p.mu.Lock()
	runes := []rune(p.SearchQuery)
	if len(runes) > 0 {
		p.SearchQuery = string(runes[:len(runes)-1])
		p.triggerSearchLocked()
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) ClearSearchQuery() {
	p.mu.Lock()
	p.SearchQuery = ""
	p.triggerSearchLocked()
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) triggerSearchLocked() {
	if p.searchTimer != nil {
		p.searchTimer.Stop()
		p.searchTimer = nil
	}
	p.SearchError = ""
	if strings.TrimSpace(p.SearchQuery) == "" {
		p.SearchResults = nil
		p.SearchSelectedIdx = 0
		p.SearchLoading = false
		p.searchOffset = 0
		p.SearchHasMore = false
		p.SearchLoadingMore = false
		return
	}
	p.searchOffset = 0
	p.SearchHasMore = false
	p.SearchLoadingMore = false
	p.SearchLoading = true
	query := p.SearchQuery
	p.searchTimer = time.AfterFunc(300*time.Millisecond, func() {
		p.doSearch(query)
	})
}

func (p *RadioPlayer) doSearch(query string) {
	p.mu.RLock()
	order := p.SearchOrder
	p.mu.RUnlock()
	if strings.TrimSpace(query) == "" && order == "" {
		return
	}
	results := p.radioBrowser.SearchTop(query, order, 20, 0)
	errMsg := p.radioBrowser.LastError()

	p.mu.Lock()
	if query == p.SearchQuery && order == p.SearchOrder && p.SearchMode {
		p.SearchResults = results
		p.SearchSelectedIdx = 0
		p.SearchLoading = false
		if len(results) > 0 {
			p.SearchError = ""
		} else {
			p.SearchError = errMsg
		}
		p.searchOffset = len(results)
		if len(results) >= 20 {
			p.searchOffset = 20
		}
		p.SearchHasMore = len(results) >= 20
		p.LastSearchedQuery = query
	}
	p.mu.Unlock()
	p.notifyUI()
}

// FetchSearchRanking fetches top stations by ranking order ("votes", "clickcount", "clicktrend").
func (p *RadioPlayer) FetchSearchRanking(order string) {
	p.mu.Lock()
	if p.searchTimer != nil {
		p.searchTimer.Stop()
		p.searchTimer = nil
	}
	p.SearchOrder = order
	p.searchOffset = 0
	p.SearchHasMore = false
	p.SearchLoadingMore = false
	p.SearchLoading = true
	p.SearchError = ""
	query := p.SearchQuery
	p.mu.Unlock()
	p.notifyUI()

	go p.doSearch(query)
}

func (p *RadioPlayer) LoadMoreSearch() {
	p.mu.Lock()
	if p.SearchLoading || p.SearchLoadingMore || !p.SearchHasMore {
		p.mu.Unlock()
		return
	}
	p.SearchLoadingMore = true
	query := p.SearchQuery
	order := p.SearchOrder
	offset := p.searchOffset
	p.mu.Unlock()
	p.notifyUI()

	go p.doSearchMore(query, order, offset)
}

func (p *RadioPlayer) doSearchMore(query, order string, offset int) {
	results := p.radioBrowser.SearchTop(query, order, 20, offset)
	errMsg := p.radioBrowser.LastError()

	p.mu.Lock()
	if query != p.SearchQuery || !p.SearchMode {
		p.SearchLoadingMore = false
		p.mu.Unlock()
		return
	}

	existing := make(map[string]bool, len(p.SearchResults))
	for _, s := range p.SearchResults {
		existing[strings.TrimRight(s.URL, "/")] = true
	}
	added := 0
	for _, st := range results {
		key := strings.TrimRight(st.URL, "/")
		if !existing[key] {
			p.SearchResults = append(p.SearchResults, st)
			existing[key] = true
			added++
		}
	}
	p.searchOffset += len(results)
	p.SearchHasMore = len(results) >= 20
	p.SearchLoadingMore = false
	if errMsg != "" && len(results) == 0 {
		p.SearchError = errMsg
	} else if added == 0 && len(results) > 0 {
		p.showTempMessageLocked("ℹ️ Nessun nuovo risultato")
	}
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) PlaySelectedSearchPreview() {
	p.mu.RLock()
	if p.SearchSelectedIdx < 0 || p.SearchSelectedIdx >= len(p.SearchResults) {
		p.mu.RUnlock()
		return
	}
	st := p.SearchResults[p.SearchSelectedIdx]
	p.mu.RUnlock()
	p.PlayPreview(st)
}

func (p *RadioPlayer) AddSelectedSearchStation() {
	p.mu.RLock()
	if p.SearchSelectedIdx < 0 || p.SearchSelectedIdx >= len(p.SearchResults) {
		p.mu.RUnlock()
		return
	}
	st := p.SearchResults[p.SearchSelectedIdx]
	p.mu.RUnlock()
	p.AddStationToM3U(st)
}

// PlayPreview plays a RadioBrowser search result without adding it to the M3U playlist.
func (p *RadioPlayer) PlayPreview(station models.RadioStation) {
	p.mu.RLock()
	samePreview := p.PreviewStation != nil && p.PreviewStation.URL == station.URL && p.State.IsPlaying
	vol := p.State.Volume
	p.mu.RUnlock()

	if samePreview {
		p.Stop()
		p.ShowTempMessage("⏹ Anteprima fermata")
		return
	}

	p.Stop()
	if !p.mpvController.Start(station.URL, vol) {
		p.ShowTempMessage("❌ Impossibile avviare anteprima")
		return
	}

	now := time.Now()
	stCopy := station
	stopCh := make(chan struct{})
	p.mu.Lock()
	p.playGeneration++
	gen := p.playGeneration
	if p.statsStopCh != nil {
		close(p.statsStopCh)
	}
	p.statsStopCh = stopCh
	p.icyFallbackSent = false
	p.metadataMonitor.ResetReceived()
	p.playStartedAt = now
	p.State.IsPlaying = true
	p.State.IsPaused = false
	p.State.PlayingStationIndex = -1
	p.PreviewStation = &stCopy
	p.State.StreamInfo = models.StreamInfo{
		StartTime:     &now,
		SongStartTime: &now,
	}
	muted := p.State.IsMuted
	eqIdx := p.EqPresetIdx
	p.showTempMessageLocked("👂 Anteprima: " + station.Name)
	p.mu.Unlock()

	p.applyEQPreset(eqIdx)
	p.mpvController.SetMute(muted)
	go p.statsMonitorLoop(gen, stopCh)
	logging.Default().Info("Preview: %s", station.Name)
	p.Tray.Update()
	p.notifyUI()
}

// AddStationToM3U appends station to the current M3U playlist if not duplicate.
func (p *RadioPlayer) AddStationToM3U(station models.RadioStation) bool {
	p.fileMu.Lock()
	defer p.fileMu.Unlock()

	p.mu.Lock()
	if p.M3UFilePath == "" {
		p.showTempMessageLocked("❌ Nessun file M3U caricato")
		p.mu.Unlock()
		p.notifyUI()
		return false
	}

	targetURL := strings.TrimRight(station.URL, "/")
	for _, s := range p.Stations {
		if strings.TrimRight(s.URL, "/") == targetURL {
			p.showTempMessageLocked("⚠️  Gia' presente: " + s.Name)
			p.mu.Unlock()
			p.notifyUI()
			return false
		}
	}

	targetName := strings.ToLower(strings.TrimSpace(station.Name))
	for _, s := range p.Stations {
		if strings.ToLower(strings.TrimSpace(s.Name)) == targetName {
			p.showTempMessageLocked("⚠️  Nome gia' presente: " + s.Name)
			p.mu.Unlock()
			p.notifyUI()
			return false
		}
	}

	m3uPath := p.M3UFilePath
	p.mu.Unlock()

	raw, err := os.ReadFile(m3uPath)
	if err != nil {
		p.ShowTempMessage(fmt.Sprintf("❌ Errore salvataggio: %v", err))
		return false
	}

	f, err := os.OpenFile(m3uPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		p.ShowTempMessage(fmt.Sprintf("❌ Errore salvataggio: %v", err))
		return false
	}
	var prefix string
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		prefix = "\n"
	}
	line := prefix + m3u.FormatExtinf(station) + "\n" + station.URL + "\n"
	_, writeErr := f.WriteString(line)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		p.ShowTempMessage("❌ Errore scrittura M3U")
		return false
	}

	p.mu.Lock()
	p.Stations = append(p.Stations, station)
	p.invalidateFilteredLocked()
	p.refreshGroupsLocked()
	p.showTempMessageLocked("✅ Aggiunta: " + station.Name)
	p.mu.Unlock()
	logging.Default().Info("Aggiunta al M3U: %s — %s", station.Name, logging.RedactURL(station.URL))
	p.notifyUI()
	return true
}

func (p *RadioPlayer) reconnectStream(gen uint64) bool {
	p.mu.Lock()
	if !p.AutoReconnect || !p.running || gen != p.playGeneration || p.reconnectAttempts >= 5 {
		p.mu.Unlock()
		return false
	}
	delaySec := int(math.Pow(2, float64(p.reconnectAttempts)))
	if delaySec > 30 {
		delaySec = 30
	}
	p.reconnectAttempts++
	attempt := p.reconnectAttempts
	p.showTempMessageLocked(fmt.Sprintf("🔄 Riconnessione tra %ds (%d/5)", delaySec, attempt))
	p.mu.Unlock()
	p.notifyUI()

	deadline := time.Now().Add(time.Duration(delaySec) * time.Second)
	for time.Now().Before(deadline) {
		p.mu.RLock()
		stillValid := p.running && gen == p.playGeneration
		p.mu.RUnlock()
		if !stillValid {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}

	p.mu.Lock()
	if !p.running || gen != p.playGeneration {
		p.mu.Unlock()
		return false
	}
	preview := p.PreviewStation
	idx := p.State.PlayingStationIndex
	nStations := len(p.Stations)
	if preview == nil && idx >= 0 && idx < nStations {
		p.State.SelectedStationIndex = idx
	}
	p.mu.Unlock()

	if preview != nil {
		p.PlayPreview(*preview)
	} else if idx >= 0 && idx < nStations {
		p.PlaySelected()
	} else {
		return false
	}
	logging.Default().Info("Riconnessione avviata (tentativo %d)", attempt)
	return true
}

func (p *RadioPlayer) statsMonitorLoop(gen uint64, stopCh <-chan struct{}) {
	logging.Default().Info("Avviato monitor statistiche")

	for {
		select {
		case <-stopCh:
			logging.Default().Info("Terminato monitor statistiche")
			return
		default:
		}
		p.mu.RLock()
		active := p.running && p.State.IsPlaying && gen == p.playGeneration
		p.mu.RUnlock()
		if !active || !p.mpvController.IsRunning() {
			break
		}

		stats := p.mpvController.GetAudioStats()

		p.mu.Lock()
		// Check ffmpeg recording process health
		if p.IsRecording && !p.recordingViaMPV && p.recordingWaitCh != nil {
			select {
			case <-p.recordingWaitCh:
				p.IsRecording = false
				p.recordingCmd = nil
				p.recordingStdin = nil
				p.recordingWaitCh = nil
				p.showTempMessageLocked("❌ Registrazione interrotta (ffmpeg)")
			default:
			}
		}

		changed := false
		if stats.Bitrate != "" && p.State.StreamInfo.AudioBitrate != stats.Bitrate {
			p.State.StreamInfo.AudioBitrate = stats.Bitrate
			changed = true
		}
		if stats.Codec != "" && p.State.StreamInfo.Codec != stats.Codec {
			p.State.StreamInfo.Codec = stats.Codec
			changed = true
		}
		if stats.Cache != "" && p.State.StreamInfo.CacheDuration != stats.Cache {
			p.State.StreamInfo.CacheDuration = stats.Cache
		}
		if stats.BufferStatus != "" && p.State.StreamInfo.BufferStatus != stats.BufferStatus {
			p.State.StreamInfo.BufferStatus = stats.BufferStatus
			changed = true
		}

		curTitle := p.State.StreamInfo.Title
		icyFallback := p.icyFallbackSent
		playStarted := p.playStartedAt
		streamURL := p.currentStreamURLLocked()
		if time.Since(playStarted) > 30*time.Second {
			p.reconnectAttempts = 0
		}
		p.mu.Unlock()

		if changed {
			p.notifyUI()
		}

		if !p.metadataMonitor.ReceivedTitle() {
			if rawMeta, ok := p.mpvController.IPC.GetProperty("metadata"); ok {
				if metaMap, ok := rawMeta.(map[string]any); ok {
					var newTitle string
					if v, ok := metaMap["icy-title"].(string); ok && v != "" {
						newTitle = v
					} else {
						var mt string
						if v, ok := metaMap["title"].(string); ok && v != "" {
							mt = v
						} else if v, ok := metaMap["TITLE"].(string); ok && v != "" {
							mt = v
						}
						if strings.Contains(mt, " - ") {
							newTitle = mt
						}
					}
					newTitle = strings.TrimSpace(models.SanitizeText(newTitle))
					if newTitle != "" && newTitle != curTitle {
						p.onMetadataUpdate("stream_title", newTitle)
					}
				}
			}

			if !icyFallback && time.Since(playStarted) >= 10*time.Second && streamURL != "" {
				p.mu.Lock()
				if !p.icyFallbackSent && p.State.IsPlaying && gen == p.playGeneration {
					p.icyFallbackSent = true
					p.mu.Unlock()
					p.metadataMonitor.Start(streamURL)
					logging.Default().Info("Avviato fallback metadata ICY")
				} else {
					p.mu.Unlock()
				}
			}
		}

		timer := time.NewTimer(2 * time.Second)
		select {
		case <-stopCh:
			timer.Stop()
			logging.Default().Info("Terminato monitor statistiche")
			return
		case <-timer.C:
		}
	}

	p.mu.RLock()
	unexpected := p.running && gen == p.playGeneration && p.State.IsPlaying
	p.mu.RUnlock()

	if unexpected && !p.mpvController.IsRunning() {
		logging.Default().Warn("Stream terminato inaspettatamente")
		if p.reconnectStream(gen) {
			return
		}
		p.Stop()
		p.ShowTempMessage("❌ Stream interrotto")
	}
	logging.Default().Info("Terminato monitor statistiche")
}

func (p *RadioPlayer) SetNumberInput(active bool, buf string) {
	p.mu.Lock()
	p.NumberInputMode = active
	p.NumberBuffer = buf
	p.mu.Unlock()
	p.notifyUI()
}

func (p *RadioPlayer) SetJumpInput(active bool) {
	p.mu.Lock()
	p.JumpInputMode = active
	p.mu.Unlock()
	p.notifyUI()
}

// SelectStationByGlobalIndex selects a station directly by its global index (used by mouse clicks).
func (p *RadioPlayer) SelectStationByGlobalIndex(globalIdx int) {
	p.mu.Lock()
	if globalIdx >= 0 && globalIdx < len(p.Stations) {
		p.State.SelectedStationIndex = globalIdx
	}
	p.mu.Unlock()
	p.notifyUI()
}

// SelectGroupByIndex selects a group overlay choice by index.
func (p *RadioPlayer) SelectGroupByIndex(idx int) {
	p.mu.Lock()
	choices := p.groupChoicesLocked()
	if idx >= 0 && idx < len(choices) {
		p.GroupOverlayIdx = idx
	}
	p.mu.Unlock()
	p.notifyUI()
}

// SelectSearchByIndex selects a RadioBrowser search result by index.
func (p *RadioPlayer) SelectSearchByIndex(idx int) {
	p.mu.Lock()
	if idx >= 0 && idx < len(p.SearchResults) {
		p.SearchSelectedIdx = idx
	}
	p.mu.Unlock()
	p.notifyUI()
}

// ToggleAutoReconnect toggles automatic stream reconnection and saves config.
func (p *RadioPlayer) ToggleAutoReconnect() {
	p.mu.Lock()
	p.AutoReconnect = !p.AutoReconnect
	status := "OFF"
	if p.AutoReconnect {
		status = "ON"
	}
	p.showTempMessageLocked("🔄 Auto-reconnect: " + status)
	p.mu.Unlock()
	p.SaveUserConfig()
	p.notifyUI()
}

// CycleSleepTimer cycles the sleep timer (OFF -> 15m -> 30m -> 60m -> 90m -> OFF).
func (p *RadioPlayer) CycleSleepTimer() {
	durations := []int{0, 15, 30, 60, 90}
	p.mu.Lock()
	nextIdx := 0
	for i, d := range durations {
		if d == p.sleepMinutes {
			nextIdx = (i + 1) % len(durations)
			break
		}
	}
	p.sleepMinutes = durations[nextIdx]
	var restoreVol *int
	if p.sleepMinutes == 0 {
		p.sleepDeadline = nil
		if p.sleepOrigVol != nil {
			v := *p.sleepOrigVol
			p.State.Volume = v
			restoreVol = &v
			p.sleepOrigVol = nil
		}
		p.showTempMessageLocked("💤 Sleep timer: OFF")
	} else {
		dl := time.Now().Add(time.Duration(p.sleepMinutes) * time.Minute)
		p.sleepDeadline = &dl
		p.sleepOrigVol = nil
		p.showTempMessageLocked(fmt.Sprintf("💤 Sleep timer: %d minuti", p.sleepMinutes))
	}
	playing := p.State.IsPlaying
	p.mu.Unlock()

	if restoreVol != nil && playing {
		p.mpvController.SetVolume(*restoreVol)
	}
	p.notifyUI()
}

// CheckSleepTimer applies fade-out in the last 20 seconds and stops playback when expired.
func (p *RadioPlayer) CheckSleepTimer() bool {
	p.mu.Lock()
	if p.sleepDeadline == nil {
		p.mu.Unlock()
		return false
	}
	rem := time.Until(*p.sleepDeadline)
	if rem > 0 {
		// Smooth fade-out during the last 20 seconds
		if rem <= 20*time.Second && p.State.IsPlaying && !p.State.IsPaused {
			if p.sleepOrigVol == nil {
				v := p.State.Volume
				p.sleepOrigVol = &v
			}
			faded := int(float64(*p.sleepOrigVol) * rem.Seconds() / 20.0)
			if faded < 0 {
				faded = 0
			}
			if faded != p.State.Volume {
				p.State.Volume = faded
				p.mu.Unlock()
				p.mpvController.SetVolume(faded)
				return false
			}
		}
		p.mu.Unlock()
		return false
	}
	p.sleepDeadline = nil
	p.sleepMinutes = 0
	origVol := p.sleepOrigVol
	p.sleepOrigVol = nil
	if origVol != nil {
		p.State.Volume = *origVol
	}
	p.mu.Unlock()

	p.Stop()
	p.ShowTempMessage("💤 Sleep timer scaduto — riproduzione fermata")
	return true
}

// Snapshot returns a consistent, race-free copy of player state for UI rendering.
func (p *RadioPlayer) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	entries, positions := p.getVisibleEntriesLocked()
	if p.cachedCollectionsVer != p.collectionsVer || p.cachedStations == nil {
		stationsCopy := make([]models.RadioStation, len(p.Stations))
		copy(stationsCopy, p.Stations)

		groupsCopy := make([]string, len(p.AvailableGroups))
		copy(groupsCopy, p.AvailableGroups)

		favCopy := make(map[string]bool, len(p.Favorites))
		for k, v := range p.Favorites {
			favCopy[k] = v
		}

		healthCopy := make(map[string]string, len(p.healthStatus))
		for k, v := range p.healthStatus {
			healthCopy[k] = v
		}

		p.cachedStations = stationsCopy
		p.cachedGroups = groupsCopy
		p.cachedFavorites = favCopy
		p.cachedHealth = healthCopy
		p.cachedCollectionsVer = p.collectionsVer
	}

	stationsCopy := p.cachedStations
	entriesCopy := entries // immutable until invalidateFilteredLocked creates a new slice
	posCopy := positions   // immutable until invalidateFilteredLocked creates a new map
	groupsCopy := p.cachedGroups
	favCopy := p.cachedFavorites
	healthCopy := p.cachedHealth

	var previewCopy *models.RadioStation
	if p.PreviewStation != nil {
		cp := *p.PreviewStation
		previewCopy = &cp
	}

	var searchCopy []models.RadioStation
	if p.SearchMode && len(p.SearchResults) > 0 {
		searchCopy = make([]models.RadioStation, len(p.SearchResults))
		copy(searchCopy, p.SearchResults)
	}

	var inlineCopy []models.RadioStation
	if p.LocalSearchMode && len(p.inlineDiscoveries) > 0 {
		inlineCopy = make([]models.RadioStation, len(p.inlineDiscoveries))
		copy(inlineCopy, p.inlineDiscoveries)
	}

	var plCopy []string
	if p.showPlaylistOverlay && len(p.playlistChoices) > 0 {
		plCopy = make([]string, len(p.playlistChoices))
		copy(plCopy, p.playlistChoices)
	}

	var devCopy []mpv.AudioDeviceOption
	if p.showAudioDevOverlay && len(p.audioDevChoices) > 0 {
		devCopy = make([]mpv.AudioDeviceOption, len(p.audioDevChoices))
		copy(devCopy, p.audioDevChoices)
	}

	var gfCopy *string
	if p.GroupFilter != nil {
		s := *p.GroupFilter
		gfCopy = &s
	}

	tempMsg := p.TempMessage
	if tempMsg != "" && time.Since(p.tempMessageTime) >= 2*time.Second {
		tempMsg = ""
		p.TempMessage = ""
	}

	eqName := "Flat"
	if p.EqPresetIdx >= 0 && p.EqPresetIdx < len(eqNames) {
		eqName = eqNames[p.EqPresetIdx]
	}

	var histEntries []models.HistoryEntry
	var recentHist []models.HistoryEntry
	if p.History != nil {
		if p.ShowHistoryOverlay {
			histEntries = p.filteredHistoryLocked()
		}
		recentHist = p.History.GetLast(6)
	}

	var sleepRem time.Duration
	if p.sleepDeadline != nil {
		sleepRem = time.Until(*p.sleepDeadline)
		if sleepRem < 0 {
			sleepRem = 0
		}
	}

	audioOut := ""
	if p.mpvController != nil {
		audioOut = p.mpvController.AudioOutputDev
	}

	return Snapshot{
		Stations:            stationsCopy,
		VisibleEntries:      entriesCopy,
		FilteredPositions:   posCopy,
		State:               p.State,
		PreviewStation:      previewCopy,
		IsRecording:         p.IsRecording,
		LoggingEnabled:      p.LoggingEnabled,
		TempMessage:         tempMsg,
		ShowHistoryOverlay:  p.ShowHistoryOverlay,
		HistorySelectedIdx:  p.HistorySelectedIdx,
		HistorySearchMode:   p.HistorySearchMode,
		HistorySearchQuery:  p.HistorySearchQuery,
		ShowGroupOverlay:    p.ShowGroupOverlay,
		GroupOverlayIdx:     p.GroupOverlayIdx,
		ShowHelpOverlay:     p.ShowHelpOverlay,
		ShowPlaylistOverlay: p.showPlaylistOverlay,
		PlaylistChoices:     plCopy,
		PlaylistOverlayIdx:  p.playlistOverlayIdx,
		ShowAudioDevOverlay: p.showAudioDevOverlay,
		AudioDeviceChoices:  devCopy,
		AudioDevOverlayIdx:  p.audioDevOverlayIdx,
		AudioOutputDev:      audioOut,
		Editor:              p.editor,
		SearchMode:          p.SearchMode,
		SearchQuery:         p.SearchQuery,
		SearchOrder:         p.SearchOrder,
		SearchResults:       searchCopy,
		SearchSelectedIdx:   p.SearchSelectedIdx,
		SearchLoading:       p.SearchLoading,
		SearchError:         p.SearchError,
		SearchHasMore:       p.SearchHasMore,
		SearchLoadingMore:   p.SearchLoadingMore,
		LastSearchedQuery:   p.LastSearchedQuery,
		LocalSearchMode:     p.LocalSearchMode,
		LocalSearchQuery:    p.LocalSearchQuery,
		InlineDiscoveries:   inlineCopy,
		InlineSelectedIdx:   p.InlineSelectedIdx,
		InlineLoading:       p.inlineLoading,
		InlineError:         p.inlineError,
		NumberInputMode:     p.NumberInputMode,
		NumberBuffer:        p.NumberBuffer,
		JumpInputMode:       p.JumpInputMode,
		GroupFilter:         gfCopy,
		AvailableGroups:     groupsCopy,
		Favorites:           favCopy,
		ShowFavoritesOnly:   p.ShowFavoritesOnly,
		EqPresetIdx:         p.EqPresetIdx,
		EqPresetName:        eqName,
		Theme:               p.Theme,
		AutoReconnect:       p.AutoReconnect,
		UpdateAvailable:     p.UpdateAvailable,
		UpdateVersion:       p.UpdateVersion,
		ShowUpdateOverlay:   p.ShowUpdateOverlay,
		UpdateSelectedIdx:   p.UpdateSelectedIdx,
		UpdateBusy:          p.UpdateBusy,
		UpdateProgress:      p.UpdateProgress,
		UpdateStatus:        p.UpdateStatus,
		UpdateError:         p.UpdateError,
		UpdateDone:          p.UpdateDone,
		SleepRemaining:      sleepRem,
		PendingDelete:       p.pendingDelete != nil,
		HealthStatus:        healthCopy,
		HealthChecking:      p.healthChecking,
		SessionStartTime:    p.SessionStartTime,
		HistoryEntries:      histEntries,
		RecentHistory:       recentHist,
		Color:               p.Options.Color,
	}
}

// ffmpegRecordArgs builds the ffmpeg command line to copy a stream to file.
// For http(s) sources only network protocols are allowed, so a hostile HLS
// playlist cannot make ffmpeg read local files into the recording.
func ffmpegRecordArgs(streamURL, file string) []string {
	args := []string{"-hide_banner", "-loglevel", "error"}
	if low := strings.ToLower(streamURL); strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		args = append(args, "-protocol_whitelist", "http,https,tcp,tls,crypto")
	}
	return append(args, "-i", streamURL, "-c", "copy", "-y", file)
}
