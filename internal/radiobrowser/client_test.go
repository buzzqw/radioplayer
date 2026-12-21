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

func TestSearchTopByURL(t *testing.T) {
	byURLCalls := 0
	nameCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stations/byurl":
			byURLCalls++
			u := r.URL.Query().Get("url")
			items := []map[string]any{}
			if u == "https://stream.example.com/live" || u == "http://stream.example.com/live" {
				items = append(items, map[string]any{
					"name":         "URL Radio",
					"url_resolved": "https://stream.example.com/live",
					"country":      "Italy",
					"votes":        7,
				})
			}
			_ = json.NewEncoder(w).Encode(items)
		case "/stations/search":
			nameCalls++
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"name": "Name Radio", "url_resolved": "http://name.example.com/live"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origBases := baseURLs
	baseURLs = []string{srv.URL}
	t.Cleanup(func() { baseURLs = origBases })

	api := NewAPI(true)
	exact := api.SearchTop("https://stream.example.com/live", "votes", 20, 0)
	if len(exact) != 1 || exact[0].Name != "URL Radio" {
		t.Fatalf("expected exact URL match, got %+v (err=%s)", exact, api.LastError())
	}
	if byURLCalls != 1 || nameCalls != 0 {
		t.Fatalf("expected only byurl call, got byurl=%d name=%d", byURLCalls, nameCalls)
	}

	// A scheme-less URL is retried with http and https variants.
	schemeless := api.SearchTop("stream.example.com/live", "votes", 20, 0)
	if len(schemeless) != 1 || schemeless[0].Name != "URL Radio" {
		t.Fatalf("expected scheme-less URL match, got %+v (err=%s)", schemeless, api.LastError())
	}

	// Non-URL queries keep searching by name.
	byName := api.SearchTop("name", "votes", 20, 0)
	if len(byName) != 1 || byName[0].Name != "Name Radio" {
		t.Fatalf("expected name search fallback, got %+v (err=%s)", byName, api.LastError())
	}
	if nameCalls != 1 {
		t.Fatalf("expected one name search call, got %d", nameCalls)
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
