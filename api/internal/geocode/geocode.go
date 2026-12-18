// Package geocode turns apparition locations into coordinates using
// Nominatim, with every lookup (including the ones that find nothing)
// cached in the geocode_cache table so a query is only ever sent once.
package geocode

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// Place is a geocoded point.
type Place struct {
	Lat, Lon    float64
	DisplayName string
}

// Location is what we know about where an apparition happened.
type Location struct {
	Place       string
	Region      string
	Country     string
	CountryCode string // ISO 3166-1 alpha-2, may be empty
}

// Result is the outcome of geocoding a Location.
type Result struct {
	Place
	Found bool
	// Query is the query that produced the result. It is stored as the
	// apparition's geocode_query, so a result from a fallback query
	// ("France" instead of "Lourdes, France") is recognisable as coarse.
	Query string
}

// Searcher looks up a free-form query. *Nominatim implements it.
type Searcher interface {
	Search(ctx context.Context, query, countryCode string) (Place, bool, error)
}

// Cache stores lookups by query. cached=false with a nil error means the
// query has never been looked up; a cached miss is returned as an entry
// whose Found is false.
type Cache interface {
	Get(ctx context.Context, query string) (entry CacheEntry, cached bool, err error)
	Put(ctx context.Context, query string, entry CacheEntry) error
}

// CacheEntry is a cached lookup: a place, or a recorded miss.
type CacheEntry struct {
	Place
	Found bool
}

// Queries returns the queries to try for loc, most precise first:
// "place, region, country", then "place, country", then "country". Empty
// parts and duplicates are left out.
func Queries(loc Location) []string {
	join := func(parts ...string) string {
		var kept []string
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				kept = append(kept, p)
			}
		}
		return strings.Join(kept, ", ")
	}
	candidates := []string{
		join(loc.Place, loc.Region, loc.Country),
		join(loc.Place, loc.Country),
		join(loc.Country),
	}
	var out []string
	for _, q := range candidates {
		if q != "" && (len(out) == 0 || out[len(out)-1] != q) {
			out = append(out, q)
		}
	}
	return out
}

// Geocoder resolves locations through a cache in front of a Searcher.
type Geocoder struct {
	searcher Searcher
	cache    Cache
}

// New returns a Geocoder.
func New(searcher Searcher, cache Cache) *Geocoder {
	return &Geocoder{searcher: searcher, cache: cache}
}

// Geocode tries each of Queries(loc) in turn and returns the first hit.
// Cached answers are used without contacting the searcher; fresh answers,
// hits and misses alike, are cached. If nothing is found, Result.Found is
// false and Result.Query is the most precise query. An error means a lookup
// failed (network, HTTP error) and nothing was cached for it, so a later
// run will retry.
func (g *Geocoder) Geocode(ctx context.Context, loc Location) (Result, error) {
	queries := Queries(loc)
	if len(queries) == 0 {
		return Result{}, errors.New("geocode: empty location")
	}
	for _, q := range queries {
		entry, err := g.lookup(ctx, q, loc.CountryCode)
		if err != nil {
			return Result{}, err
		}
		if entry.Found {
			return Result{Place: entry.Place, Found: true, Query: q}, nil
		}
	}
	return Result{Query: queries[0]}, nil
}

func (g *Geocoder) lookup(ctx context.Context, query, countryCode string) (CacheEntry, error) {
	entry, cached, err := g.cache.Get(ctx, query)
	if err != nil {
		return CacheEntry{}, fmt.Errorf("geocode: read cache for %q: %w", query, err)
	}
	if cached {
		return entry, nil
	}
	place, found, err := g.searcher.Search(ctx, query, countryCode)
	if err != nil {
		return CacheEntry{}, err
	}
	entry = CacheEntry{Place: place, Found: found}
	if err := g.cache.Put(ctx, query, entry); err != nil {
		return CacheEntry{}, fmt.Errorf("geocode: write cache for %q: %w", query, err)
	}
	return entry, nil
}

// DBCache is a Cache backed by the geocode_cache table.
type DBCache struct {
	Queries *db.Queries
}

// Get implements Cache.
func (c DBCache) Get(ctx context.Context, query string) (CacheEntry, bool, error) {
	row, err := c.Queries.GetGeocodeCache(ctx, query)
	if errors.Is(err, pgx.ErrNoRows) {
		return CacheEntry{}, false, nil
	}
	if err != nil {
		return CacheEntry{}, false, err
	}
	if row.Lat == nil || row.Lon == nil {
		return CacheEntry{}, true, nil // a recorded miss
	}
	entry := CacheEntry{Place: Place{Lat: *row.Lat, Lon: *row.Lon}, Found: true}
	if row.DisplayName != nil {
		entry.DisplayName = *row.DisplayName
	}
	return entry, true, nil
}

// Put implements Cache.
func (c DBCache) Put(ctx context.Context, query string, entry CacheEntry) error {
	params := db.PutGeocodeCacheParams{Query: query}
	if entry.Found {
		params.Lat, params.Lon = &entry.Lat, &entry.Lon
		if entry.DisplayName != "" {
			params.DisplayName = &entry.DisplayName
		}
	}
	return c.Queries.PutGeocodeCache(ctx, params)
}

// MemoryCache is an in-process Cache, for dry runs and tests.
type MemoryCache map[string]CacheEntry

// Get implements Cache.
func (m MemoryCache) Get(_ context.Context, query string) (CacheEntry, bool, error) {
	e, ok := m[query]
	return e, ok, nil
}

// Put implements Cache.
func (m MemoryCache) Put(_ context.Context, query string, entry CacheEntry) error {
	m[query] = entry
	return nil
}
