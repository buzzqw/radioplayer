package radiobrowser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchSuccessAndCache(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"name":         "Radio Test",
				"url_resolved": "http://stream.example.com/live",
				"country":      "Italy",
				"votes":        42,
				"bitrate":      128,
				"codec":        "MP3",
			},
			{
				"name": "Invalid Station",
				"url":  "invalid-url",
			},
		})
	}))
	defer srv.Close()

	origBases := baseURLs
	baseURLs = []string{srv.URL}
	t.Cleanup(func() { baseURLs = origBases })

	api := NewAPI(true)
	res1 := api.Search("test", 20, 0)
	if len(res1) != 1 || res1[0].Name != "Radio Test" || res1[0].Group() != "Italy" {
		t.Fatalf("unexpected search results: %+v (err=%s)", res1, api.LastError())
	}

	res2 := api.Search("TEST", 20, 0)
	if len(res2) != 1 || calls != 1 {
		t.Fatalf("expected cached search with 1 HTTP call, got len=%d calls=%d", len(res2), calls)
	}
}

func TestParseAndSmartSearch(t *testing.T) {
	pq := ParseSmartQuery("italia anni 60 rock")
	if pq.Country != "Italy" {
		t.Fatalf("expected country Italy, got %q", pq.Country)
	}
	if len(pq.Tags) != 2 || pq.Tags[0] != "60s" || pq.Tags[1] != "rock" {
		t.Fatalf("unexpected tags: %+v", pq.Tags)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		country := q.Get("country")
		items := []map[string]any{
			{
				"name":         "Virgin Rock 60",
				"url_resolved": "http://it.example.com/60rock",
				"country":      "Italy",
				"tags":         "rock,60s,classic rock",
				"votes":        100,
			},
			{
				"name":         "UK Sixties Rock",
				"url_resolved": "http://uk.example.com/60rock",
				"country":      "United Kingdom",
				"tags":         "rock,60s",
				"votes":        200,
			},
		}
		if country == "Italy" {
			items = items[:1]
		}
		_ = json.NewEncoder(w).Encode(items)
	}))
	defer srv.Close()

	origBases := baseURLs
	baseURLs = []string{srv.URL}
	t.Cleanup(func() { baseURLs = origBases })

	api := NewAPI(true)
	narrow := api.SmartSearch(context.Background(), "italia anni 60 rock", 20)
	if len(narrow) != 1 || narrow[0].Name != "Virgin Rock 60" {
		t.Fatalf("expected 1 Italian 60s rock station, got %+v", narrow)
	}

	// Removing "italia" widens to both Italian and UK 60s rock stations
	wide := api.SmartSearch(context.Background(), "anni 60 rock", 20)
	if len(wide) != 2 {
		t.Fatalf("expected 2 stations after deleting 'italia', got %d (%+v)", len(wide), wide)
	}
}
