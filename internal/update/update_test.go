package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, cur string
		want        bool
	}{
		{"v4.0.5", "4.0.4", true},
		{"v4.1.0", "4.0.9", true},
		{"v5.0.0", "4.9.9", true},
		{"v4.0.4", "4.0.4", false},
		{"v4.0.3", "4.0.4", false},
		{"v4.0.4", "4.0.4-3-gabcdef", false}, // dev build after the tag
		{"v4.0.5", "4.0.4-3-gabcdef", true},
		{"v4.0.5", "dev", false},
		{"garbage", "4.0.4", false},
	}
	for _, c := range cases {
		if got := Newer(c.latest, c.cur); got != c.want {
			t.Errorf("Newer(%q,%q) = %v, want %v", c.latest, c.cur, got, c.want)
		}
	}
}

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v4.2.0","html_url":"https://example/rel"}`))
	}))
	defer srv.Close()
	r, err := Latest(context.Background(), srv.URL)
	if err != nil || r.Tag != "v4.2.0" || r.URL != "https://example/rel" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
}

func TestLatestErrors(t *testing.T) {
	notFound := httptest.NewServer(http.NotFoundHandler())
	defer notFound.Close()
	if _, err := Latest(context.Background(), notFound.URL); err == nil {
		t.Fatal("expected HTTP error")
	}
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer empty.Close()
	if _, err := Latest(context.Background(), empty.URL); err == nil {
		t.Fatal("expected error for missing tag")
	}
}
