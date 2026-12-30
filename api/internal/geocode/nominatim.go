package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/ratelimit"
)

// DefaultNominatimURL is the public OpenStreetMap Nominatim instance. Its
// usage policy (https://operations.osmfoundation.org/policies/nominatim/)
// allows at most one request per second, requires an identifying
// User-Agent, and asks clients to cache results, all of which this package
// does.
const DefaultNominatimURL = "https://nominatim.openstreetmap.org"

// DefaultUserAgent identifies the client without personal details.
const DefaultUserAgent = "marianmap-ingest/1.0 (MarianMap open-source capstone project; results cached)"

// NominatimConfig configures a Nominatim client. Zero values get defaults.
type NominatimConfig struct {
	BaseURL   string        // default DefaultNominatimURL
	UserAgent string        // default DefaultUserAgent
	Interval  time.Duration // minimum gap between requests; default 1s
	Client    *http.Client  // default: 20s timeout
}

// Nominatim is a minimal client for Nominatim's /search endpoint.
type Nominatim struct {
	base      string
	userAgent string
	client    *http.Client
	limiter   *ratelimit.Limiter
}

// NewNominatim returns a client for cfg.
func NewNominatim(cfg NominatimConfig) *Nominatim {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultNominatimURL
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent
	}
	if cfg.Interval <= 0 {
		cfg.Interval = time.Second
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 20 * time.Second}
	}
	return &Nominatim{
		base:      strings.TrimRight(cfg.BaseURL, "/"),
		userAgent: cfg.UserAgent,
		client:    cfg.Client,
		limiter:   ratelimit.New(cfg.Interval),
	}
}

// searchResult is the subset of a Nominatim jsonv2 result we use.
// Coordinates arrive as strings.
type searchResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
	Category    string `json:"category"`
	Type        string `json:"type"`
}

// isBusiness reports whether r is a shop, office or similar listing, which
// matches a place name only by coincidence ("Bank of Ireland, Raheny").
func (r searchResult) isBusiness() bool {
	switch r.Category {
	case "shop", "office", "craft":
		return true
	case "amenity":
		switch r.Type {
		case "place_of_worship", "monastery", "grave_yard":
			return false
		}
		return true
	}
	return false
}

// Search looks up query and returns the best match that is not a business.
// found is false when there is none. countryCode (ISO 3166-1 alpha-2), when not
// empty, restricts results to that country.
func (n *Nominatim) Search(ctx context.Context, query, countryCode string) (place Place, found bool, err error) {
	params := url.Values{
		"q":      {query},
		"format": {"jsonv2"},
		"limit":  {"5"},
	}
	// OpenStreetMap files Puerto Rico under the US, so its own code matches
	// nothing.
	if countryCode != "" && countryCode != "PR" {
		params.Set("countrycodes", strings.ToLower(countryCode))
	}
	if err := n.limiter.Wait(ctx); err != nil {
		return Place{}, false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, n.base+"/search?"+params.Encode(), nil)
	if err != nil {
		return Place{}, false, err
	}
	req.Header.Set("User-Agent", n.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return Place{}, false, fmt.Errorf("nominatim: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return Place{}, false, fmt.Errorf("nominatim: HTTP %d for %q", resp.StatusCode, query)
	}

	var results []searchResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&results); err != nil {
		return Place{}, false, fmt.Errorf("nominatim: decode response for %q: %w", query, err)
	}
	results = slices.DeleteFunc(results, searchResult.isBusiness)
	if len(results) == 0 {
		return Place{}, false, nil
	}
	lat, errLat := strconv.ParseFloat(results[0].Lat, 64)
	lon, errLon := strconv.ParseFloat(results[0].Lon, 64)
	if errLat != nil || errLon != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return Place{}, false, fmt.Errorf("nominatim: bad coordinates %q,%q for %q", results[0].Lat, results[0].Lon, query)
	}
	return Place{Lat: lat, Lon: lon, DisplayName: results[0].DisplayName}, true, nil
}
