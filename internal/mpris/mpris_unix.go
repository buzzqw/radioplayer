//go:build linux || freebsd || openbsd || netbsd

package mpris

import (
	"fmt"
	"sync"

	"github.com/buzzqw/radioplayer/internal/logging"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	busName    = "org.mpris.MediaPlayer2.radioplayer"
	objectPath = "/org/mpris/MediaPlayer2"
	ifaceRoot  = "org.mpris.MediaPlayer2"
	ifacePlay  = "org.mpris.MediaPlayer2.Player"
)

// Actions defines callbacks invoked by external MPRIS2 controllers (media keys, playerctl, DE widgets).
type Actions struct {
	PlayPause func()
	Play      func()
	Pause     func()
	Stop      func()
	Next      func()
	Prev      func()
	SetVolume func(vol int)
	Quit      func()
}

// State represents the playback state exposed over MPRIS2.
type State struct {
	Status  string // "Playing", "Paused", "Stopped"
	Title   string
	Artist  string
	Station string
	Volume  int // 0..100
}

// Service exposes Radio Player over D-Bus MPRIS2.
type Service struct {
	mu      sync.Mutex
	conn    *dbus.Conn
	props   *prop.Properties
	actions Actions
	stopped bool
	last    State
}

// New starts the MPRIS2 D-Bus service if a session bus is available.
// If D-Bus is unavailable, it returns a no-op Service without error.
func New(actions Actions) *Service {
	s := &Service{actions: actions}
	conn, err := dbus.SessionBus()
	if err != nil {
		logging.Default().Debug("MPRIS2 non disponibile: %v", err)
		return s
	}

	root := &mediaPlayerRoot{svc: s}
	player := &mediaPlayerPlayer{svc: s}

	if err := conn.Export(root, objectPath, ifaceRoot); err != nil {
		logging.Default().Warn("MPRIS2 export root fallito: %v", err)
		return s
	}
	if err := conn.ExportWithMap(player, map[string]string{"MPRISSeek": "Seek"}, objectPath, ifacePlay); err != nil {
		logging.Default().Warn("MPRIS2 export player fallito: %v", err)
		return s
	}

	propSpec := map[string]map[string]*prop.Prop{
		ifaceRoot: {
			"CanQuit":             {Value: true, Writable: false, Emit: prop.EmitTrue},
			"CanRaise":            {Value: false, Writable: false, Emit: prop.EmitTrue},
			"HasTrackList":        {Value: false, Writable: false, Emit: prop.EmitTrue},
			"Identity":            {Value: "Radio Player M3U", Writable: false, Emit: prop.EmitTrue},
			"SupportedUriSchemes": {Value: []string{"http", "https"}, Writable: false, Emit: prop.EmitConst},
			"SupportedMimeTypes":  {Value: []string{"audio/mpeg", "audio/aac", "audio/ogg"}, Writable: false, Emit: prop.EmitConst},
		},
		ifacePlay: {
			"PlaybackStatus": {Value: "Stopped", Writable: false, Emit: prop.EmitTrue},
			"Rate":           {Value: 1.0, Writable: true, Emit: prop.EmitTrue},
			"Metadata":       {Value: buildMetadata(State{}), Writable: false, Emit: prop.EmitTrue},
			"Volume": {
				Value:    0.5,
				Writable: true,
				Emit:     prop.EmitTrue,
				Callback: func(c *prop.Change) *dbus.Error {
					if v, ok := c.Value.(float64); ok && s.actions.SetVolume != nil {
						if v < 0 {
							v = 0
						} else if v > 1 {
							v = 1
						}
						go s.actions.SetVolume(int(v*100 + 0.5))
					}
					return nil
				},
			},
			"MinimumRate":   {Value: 1.0, Writable: false, Emit: prop.EmitConst},
			"MaximumRate":   {Value: 1.0, Writable: false, Emit: prop.EmitConst},
			"CanGoNext":     {Value: true, Writable: false, Emit: prop.EmitTrue},
			"CanGoPrevious": {Value: true, Writable: false, Emit: prop.EmitTrue},
			"CanPlay":       {Value: true, Writable: false, Emit: prop.EmitTrue},
			"CanPause":      {Value: true, Writable: false, Emit: prop.EmitTrue},
			"CanSeek":       {Value: false, Writable: false, Emit: prop.EmitConst},
			"CanControl":    {Value: true, Writable: false, Emit: prop.EmitConst},
		},
	}

	props, err := prop.Export(conn, objectPath, propSpec)
	if err != nil {
		logging.Default().Warn("MPRIS2 export props fallito: %v", err)
		return s
	}

	node := &introspect.Node{
		Name: objectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name:    ifaceRoot,
				Methods: introspect.Methods(root),
			},
			{
				Name:    ifacePlay,
				Methods: introspect.Methods(player),
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(node), objectPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		logging.Default().Warn("MPRIS2 export introspect fallito: %v", err)
		return s
	}

	reply, err := conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		// Another instance may own the primary name; try PID-qualified name.
		pidName := fmt.Sprintf("%s.instance%d", busName, getPID())
		_, _ = conn.RequestName(pidName, dbus.NameFlagDoNotQueue)
	}

	s.conn = conn
	s.props = props
	logging.Default().Info("MPRIS2 D-Bus registrato")
	return s
}

// Update publishes changed playback state and metadata over MPRIS2.
func (s *Service) Update(st State) {
	s.mu.Lock()
	if s.stopped || s.props == nil {
		s.mu.Unlock()
		return
	}
	prev := s.last
	s.last = st
	props := s.props
	s.mu.Unlock()

	if st.Status == "" {
		st.Status = "Stopped"
	}
	if prev.Status != st.Status {
		_ = props.Set(ifacePlay, "PlaybackStatus", dbus.MakeVariant(st.Status))
	}
	if prev.Volume != st.Volume {
		_ = props.Set(ifacePlay, "Volume", dbus.MakeVariant(float64(st.Volume)/100.0))
	}
	if prev.Title != st.Title || prev.Artist != st.Artist || prev.Station != st.Station {
		_ = props.Set(ifacePlay, "Metadata", dbus.MakeVariant(buildMetadata(st)))
	}
}

// Close releases the D-Bus MPRIS2 name.
func (s *Service) Close() {
	s.mu.Lock()
	s.stopped = true
	conn := s.conn
	s.props = nil
	s.mu.Unlock()

	if conn != nil {
		_, _ = conn.ReleaseName(busName)
	}
}

func buildMetadata(st State) map[string]dbus.Variant {
	meta := map[string]dbus.Variant{
		"mpris:trackid": dbus.MakeVariant(dbus.ObjectPath("/org/mpris/MediaPlayer2/Track/1")),
	}
	title := st.Title
	if title == "" {
		title = st.Station
	}
	if title != "" {
		meta["xesam:title"] = dbus.MakeVariant(title)
	}
	if st.Artist != "" {
		meta["xesam:artist"] = dbus.MakeVariant([]string{st.Artist})
	}
	if st.Station != "" {
		meta["xesam:album"] = dbus.MakeVariant(st.Station)
	}
	return meta
}

type mediaPlayerRoot struct{ svc *Service }

func (r *mediaPlayerRoot) Raise() *dbus.Error { return nil }
func (r *mediaPlayerRoot) Quit() *dbus.Error {
	if r.svc.actions.Quit != nil {
		go r.svc.actions.Quit()
	}
	return nil
}

type mediaPlayerPlayer struct{ svc *Service }

func (p *mediaPlayerPlayer) Next() *dbus.Error {
	if p.svc.actions.Next != nil {
		go p.svc.actions.Next()
	}
	return nil
}
func (p *mediaPlayerPlayer) Previous() *dbus.Error {
	if p.svc.actions.Prev != nil {
		go p.svc.actions.Prev()
	}
	return nil
}
func (p *mediaPlayerPlayer) Pause() *dbus.Error {
	if p.svc.actions.Pause != nil {
		go p.svc.actions.Pause()
	}
	return nil
}
func (p *mediaPlayerPlayer) PlayPause() *dbus.Error {
	if p.svc.actions.PlayPause != nil {
		go p.svc.actions.PlayPause()
	}
	return nil
}
func (p *mediaPlayerPlayer) Stop() *dbus.Error {
	if p.svc.actions.Stop != nil {
		go p.svc.actions.Stop()
	}
	return nil
}
func (p *mediaPlayerPlayer) Play() *dbus.Error {
	if p.svc.actions.Play != nil {
		go p.svc.actions.Play()
	}
	return nil
}
func (p *mediaPlayerPlayer) MPRISSeek(_ int64) *dbus.Error                      { return nil }
func (p *mediaPlayerPlayer) SetPosition(_ dbus.ObjectPath, _ int64) *dbus.Error { return nil }
func (p *mediaPlayerPlayer) OpenUri(_ string) *dbus.Error                       { return nil }
