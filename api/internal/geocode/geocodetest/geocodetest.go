// Package geocodetest provides a fake Nominatim server for tests, so no
// test ever calls the real service.
package geocodetest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/geocode"
)

// Request is one /search call received by the fake server.
type Request struct {
	Query        string
	CountryCodes string
	UserAgent    string
	At           time.Time
}

// Server is a fake Nominatim /search endpoint answering from Places.
type Server struct {
	*httptest.Server
	// Places maps a query to its answer; queries not in the map get an
	// empty result (not found). Set it before making requests.
	Places map[string]geocode.Place
	// Businesses maps a query to a shop listed ahead of any Places answer.
	Businesses map[string]geocode.Place
	// FailWith, when non-zero, makes every request fail with that status.
	FailWith int

	mu       sync.Mutex
	requests []Request
}

// New starts a fake server that is closed when the test ends.
func New(t testing.TB, places map[string]geocode.Place) *Server {
	s := &Server{Places: places}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// Requests returns a copy of the requests received so far.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	s.mu.Lock()
	s.requests = append(s.requests, Request{
		Query: q.Get("q"), CountryCodes: q.Get("countrycodes"), UserAgent: r.UserAgent(), At: time.Now(),
	})
	s.mu.Unlock()

	if r.URL.Path != "/search" || q.Get("format") != "jsonv2" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if s.FailWith != 0 {
		http.Error(w, "fail", s.FailWith)
		return
	}
	results := []map[string]string{}
	if p, ok := s.Businesses[q.Get("q")]; ok {
		results = append(results, map[string]string{
			"lat": fmt.Sprint(p.Lat), "lon": fmt.Sprint(p.Lon), "category": "shop", "type": "books",
		})
	}
	if p, ok := s.Places[q.Get("q")]; ok {
		results = append(results, map[string]string{
			"lat":          fmt.Sprint(p.Lat),
			"lon":          fmt.Sprint(p.Lon),
			"display_name": p.DisplayName,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(results)
}

// MemoryCache is an in-memory geocode.Cache, for tests.
type MemoryCache map[string]geocode.CacheEntry

// Get implements geocode.Cache.
func (m MemoryCache) Get(_ context.Context, query string) (geocode.CacheEntry, bool, error) {
	e, ok := m[query]
	return e, ok, nil
}

// Put implements geocode.Cache.
func (m MemoryCache) Put(_ context.Context, query string, entry geocode.CacheEntry) error {
	m[query] = entry
	return nil
}
