//go:build !linux && !freebsd && !openbsd && !netbsd

package mpris

// Actions defines callbacks invoked by external media controllers.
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

// State represents the playback state exposed to the OS.
type State struct {
	Status  string
	Title   string
	Artist  string
	Station string
	Volume  int
}

// Service is a no-op stub on platforms without MPRIS2 D-Bus.
type Service struct{}

func New(_ Actions) *Service      { return &Service{} }
func (s *Service) Update(_ State) {}
func (s *Service) Close()         {}
