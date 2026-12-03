package ui

import (
	"testing"
	"time"

	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/player"
)

// La memoizzazione dei frammenti di UI non deve alterare il risultato.
func TestMemoDoesNotChangeOutput(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &player.RadioPlayer{
		State:    models.PlayerState{Volume: 65, IsPlaying: true, PlayingStationIndex: 1, StreamInfo: models.StreamInfo{Artist: "A", Song: "B"}},
		Stations: []models.RadioStation{{Name: "Uno", URL: "u1"}, {Name: "Due", URL: "u2"}, {Name: "Tre", URL: "u3"}},
		Theme:    "cyber", Favorites: map[string]bool{"u2": true}, SessionStartTime: time.Now(), Options: player.Options{Color: true},
	}
	m := NewModel(p)
	m.width, m.height = 120, 38
	resetMemo()
	cold := m.View()
	warm := m.View()
	resetMemo()
	cold2 := m.View()
	if cold != warm || cold != cold2 {
		t.Fatal("output cambia con la cache")
	}
}
