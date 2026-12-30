package geocode_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/geocode"
	"github.com/marcusdavis12/marianmap/api/internal/geocode/geocodetest"
)

func newClient(srv *geocodetest.Server, interval time.Duration) *geocode.Nominatim {
	return geocode.NewNominatim(geocode.NominatimConfig{BaseURL: srv.URL, Interval: interval, Client: srv.Client()})
}

func TestQueries(t *testing.T) {
	tests := []struct {
		loc  geocode.Location
		want []string
	}{
		{geocode.Location{Place: "Lourdes", Region: "Hautes-Pyrénées", Country: "France"},
			[]string{"Lourdes, Hautes-Pyrénées, France", "Lourdes, France", "Hautes-Pyrénées, France", "France"}},
		{geocode.Location{Place: "Knock", Country: "Ireland"}, []string{"Knock, Ireland", "Ireland"}},
		{geocode.Location{Country: "Egypt"}, []string{"Egypt"}},
		{geocode.Location{Place: "Italy", Country: "Italy"}, []string{"Italy"}},
		{geocode.Location{Place: "Raheny / Dublin", Country: "Ireland"},
			[]string{"Raheny, Ireland", "Dublin, Ireland", "Ireland"}},
		{geocode.Location{Place: "Yardville/Marlboro", Region: "NJ", Country: "United States"},
			[]string{"Yardville, NJ, United States", "Marlboro, NJ, United States",
				"Yardville, United States", "Marlboro, United States",
				"NJ, United States", "United States"}},
		{geocode.Location{Place: "Robinsonville now Champion", Country: "United States"},
			[]string{"Champion, United States", "Robinsonville, United States", "United States"}},
		{geocode.Location{Place: "Pleskop near Vannes", Country: "France"},
			[]string{"Pleskop, France", "Vannes, France", "France"}},
		{geocode.Location{}, nil},
		{geocode.Location{Place: "Mozul", Country: "Iraq"}, []string{"Mosul, Iraq", "Iraq"}},
		{geocode.Location{Place: "Liguria", Region: "Liguria", Country: "Italy"}, []string{"Liguria, Italy", "Italy"}},
	}
	for _, tt := range tests {
		if got := geocode.Queries(tt.loc); !slices.Equal(got, tt.want) {
			t.Errorf("Queries(%+v) = %q, want %q", tt.loc, got, tt.want)
		}
	}
}

func TestIsCoarse(t *testing.T) {
	loc := geocode.Location{Place: "Lourdes", Region: "Hautes-Pyrénées", Country: "France"}
	for query, want := range map[string]bool{
		"Lourdes, Hautes-Pyrénées, France": false,
		"Lourdes, France":                  false,
		"Hautes-Pyrénées, France":          true,
		"France":                           true,
	} {
		if got := geocode.IsCoarse(query, loc); got != want {
			t.Errorf("IsCoarse(%q) = %v, want %v", query, got, want)
		}
	}
}

func TestNominatimSearch(t *testing.T) {
	srv := geocodetest.New(t, map[string]geocode.Place{
		"Lourdes, France": {Lat: 43.09, Lon: -0.05, DisplayName: "Lourdes, Occitanie, France"},
	})
	n := newClient(srv, time.Millisecond)

	p, found, err := n.Search(context.Background(), "Lourdes, France", "FR")
	if err != nil || !found {
		t.Fatalf("Search: %v, found %v", err, found)
	}
	if p.Lat != 43.09 || p.Lon != -0.05 || p.DisplayName != "Lourdes, Occitanie, France" {
		t.Errorf("place = %+v", p)
	}
	if _, found, err := n.Search(context.Background(), "Atlantis", ""); err != nil || found {
		t.Errorf("unknown place: found %v, err %v", found, err)
	}

	reqs := srv.Requests()
	if reqs[0].CountryCodes != "fr" || reqs[1].CountryCodes != "" {
		t.Errorf("countrycodes = %q, %q", reqs[0].CountryCodes, reqs[1].CountryCodes)
	}
	if !strings.HasPrefix(reqs[0].UserAgent, "marianmap-ingest/") {
		t.Errorf("user agent = %q", reqs[0].UserAgent)
	}
}

func TestNominatimSkipsBusinesses(t *testing.T) {
	srv := geocodetest.New(t, map[string]geocode.Place{"Raheny, Ireland": {Lat: 53.38, Lon: -6.17}})
	srv.Businesses = map[string]geocode.Place{
		"Raheny, Ireland": {Lat: 1, Lon: 1},
		"Rye, Argentina":  {Lat: 2, Lon: 2},
	}
	n := newClient(srv, time.Millisecond)
	p, found, err := n.Search(context.Background(), "Raheny, Ireland", "IE")
	if err != nil || !found || p.Lat != 53.38 {
		t.Errorf("Search = %+v, %v, %v; want the place after the business", p, found, err)
	}
	if _, found, err := n.Search(context.Background(), "Rye, Argentina", "AR"); err != nil || found {
		t.Errorf("only a business matched: found %v, err %v; want not found", found, err)
	}
}

func TestNominatimPuertoRicoHasNoCountryFilter(t *testing.T) {
	srv := geocodetest.New(t, nil)
	if _, _, err := newClient(srv, time.Millisecond).Search(context.Background(), "San Juan, Puerto Rico", "PR"); err != nil {
		t.Fatal(err)
	}
	if got := srv.Requests()[0].CountryCodes; got != "" {
		t.Errorf("countrycodes = %q, want none", got)
	}
}

func TestNominatimHTTPErrorIsReturned(t *testing.T) {
	srv := geocodetest.New(t, nil)
	srv.FailWith = 503
	if _, _, err := newClient(srv, time.Millisecond).Search(context.Background(), "x", ""); err == nil {
		t.Fatal("want error")
	}
}

func TestNominatimIsRateLimited(t *testing.T) {
	srv := geocodetest.New(t, nil)
	n := newClient(srv, 40*time.Millisecond)
	for range 3 {
		if _, _, err := n.Search(context.Background(), "x", ""); err != nil {
			t.Fatal(err)
		}
	}
	reqs := srv.Requests()
	for i := 1; i < len(reqs); i++ {
		if gap := reqs[i].At.Sub(reqs[i-1].At); gap < 35*time.Millisecond {
			t.Errorf("gap %d = %v, want >= 40ms", i, gap)
		}
	}
}

func TestGeocoderFallsBackAndCachesHitsAndMisses(t *testing.T) {
	srv := geocodetest.New(t, map[string]geocode.Place{
		"Necedah, United States": {Lat: 44.02, Lon: -90.07},
		"Spain":                  {Lat: 40.0, Lon: -4.0},
	})
	cache := geocodetest.MemoryCache{}
	g := geocode.New(newClient(srv, time.Millisecond), cache)
	ctx := context.Background()

	// Region query misses, place+country hits.
	res, err := g.Geocode(ctx, geocode.Location{Place: "Necedah", Region: "Wisconsin", Country: "United States", CountryCode: "US"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found || res.Query != "Necedah, United States" || res.Lat != 44.02 {
		t.Errorf("result = %+v", res)
	}

	// Only the country is known: a coarse result, marked by its query.
	res, err = g.Geocode(ctx, geocode.Location{Place: "Atlantis", Country: "Spain", CountryCode: "ES"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found || res.Query != "Spain" {
		t.Errorf("coarse result = %+v", res)
	}

	// Nothing at all: not found, query is the most precise one.
	res, err = g.Geocode(ctx, geocode.Location{Place: "Nowhere", Country: "Narnia"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Found || res.Query != "Nowhere, Narnia" {
		t.Errorf("miss = %+v", res)
	}
	if e, ok := cache["Narnia"]; !ok || e.Found {
		t.Errorf("miss not cached: %+v, %v", e, ok)
	}

	// Repeating every lookup is answered from the cache.
	before := len(srv.Requests())
	for _, loc := range []geocode.Location{
		{Place: "Necedah", Region: "Wisconsin", Country: "United States", CountryCode: "US"},
		{Place: "Atlantis", Country: "Spain", CountryCode: "ES"},
		{Place: "Nowhere", Country: "Narnia"},
	} {
		if _, err := g.Geocode(ctx, loc); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(srv.Requests()) - before; n != 0 {
		t.Errorf("%d requests on cached lookups, want 0", n)
	}
}

func TestGeocoderDoesNotCacheErrors(t *testing.T) {
	srv := geocodetest.New(t, nil)
	srv.FailWith = 500
	cache := geocodetest.MemoryCache{}
	g := geocode.New(newClient(srv, time.Millisecond), cache)
	if _, err := g.Geocode(context.Background(), geocode.Location{Place: "A", Country: "France"}); err == nil {
		t.Fatal("want error")
	}
	if len(cache) != 0 {
		t.Errorf("cache = %v, want empty after an error", cache)
	}
}
