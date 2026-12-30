package ingest

// Integration test: the full load pipeline, from fixture pages through the
// parser into PostGIS, geocoded by a fake Nominatim. It skips with -short or
// when Docker is not available.

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/db/seed"
	"github.com/marcusdavis12/marianmap/api/internal/geocode"
	"github.com/marcusdavis12/marianmap/api/internal/geocode/geocodetest"
	"github.com/marcusdavis12/marianmap/api/internal/scrape"
	"github.com/marcusdavis12/marianmap/api/internal/scrape/scrapetest"
)

// postgisImage matches the image in docker-compose.yml.
const postgisImage = "postgis/postgis:17-3.5"

var (
	testPool    *pgxpool.Pool
	skipMessage string
)

func TestMain(m *testing.M) {
	flag.Parse() // testing.Short needs parsed flags.
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()
	if testing.Short() {
		skipMessage = "integration test skipped in -short mode"
		return m.Run()
	}
	if !dockerAvailable(ctx) {
		skipMessage = "Docker is not available; skipping PostGIS integration tests"
		return m.Run()
	}

	container, err := postgres.Run(ctx, postgisImage,
		postgres.WithDatabase("marianmap_test"),
		postgres.WithUsername("marianmap"),
		postgres.WithPassword("marianmap"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Printf("start postgis container: %v", err)
		return 1
	}
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			log.Printf("terminate postgis container: %v", err)
		}
	}()

	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Printf("container connection string: %v", err)
		return 1
	}
	testPool, err = db.Connect(ctx, url)
	if err != nil {
		log.Printf("connect: %v", err)
		return 1
	}
	defer testPool.Close()

	if err := db.Migrate(ctx, testPool); err != nil {
		log.Printf("migrate: %v", err)
		return 1
	}
	return m.Run()
}

// dockerAvailable reports whether a Docker daemon answers, without panicking
// the way testcontainers does when none is found.
func dockerAvailable(ctx context.Context) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		return false
	}
	defer func() { _ = provider.Close() }()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return provider.Health(ctx) == nil
}

// fakePlaces answers a few of the fixture locations at different
// precisions; everything else is "not found".
var fakePlaces = map[string]geocode.Place{
	"Lourdes, Hautes-Pyrénées, France": {Lat: 43.0947, Lon: -0.0458},
	"Fátima, Portugal":                 {Lat: 39.6317, Lon: -8.6728},
	"Knock, Ireland":                   {Lat: 53.7922, Lon: -8.9186},
	"Medjugorje, Bosnia and Herzegovina": {
		Lat: 43.1897, Lon: 17.6764,
	},
	"Garabandal, Spain": {Lat: 43.2963, Lon: -4.4806},  // the region query misses
	"Japan":             {Lat: 36.5748, Lon: 139.2394}, // only the country: a coarse result
}

func TestLoadFixturesEndToEndIsIdempotent(t *testing.T) {
	if testPool == nil {
		t.Skip(skipMessage)
	}
	ctx := t.Context()
	if _, err := testPool.Exec(ctx, "TRUNCATE apparitions, geocode_cache RESTART IDENTITY"); err != nil {
		t.Fatal(err)
	}
	q := db.New(testPool)
	// Seed rows share slugs with some fixtures (lourdes-1858, akita-1973);
	// their hand-checked coordinates must survive the load.
	if _, err := seed.Load(ctx, q); err != nil {
		t.Fatal(err)
	}
	seedAkita, err := q.GetApparitionBySlug(ctx, "akita-1973")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	sources := scrapetest.Install(t, dir)
	res, err := scrape.ParseCache(dir, scrape.DefaultBaseURL, sources, 2026)
	if err != nil {
		t.Fatal(err)
	}

	nominatim := geocodetest.New(t, fakePlaces)
	logger := slog.New(slog.DiscardHandler)
	newGeocoder := func() *geocode.Geocoder {
		client := geocode.NewNominatim(geocode.NominatimConfig{
			BaseURL: nominatim.URL, Interval: time.Millisecond, Client: nominatim.Client(),
		})
		return geocode.New(client, geocode.DBCache{Queries: q})
	}

	first, err := Load(ctx, testPool, res.Apparitions, newGeocoder(), logger)
	if err != nil {
		t.Fatalf("first load: %v", err)
	}
	requestsAfterFirst := len(nominatim.Requests())
	if requestsAfterFirst == 0 {
		t.Fatal("first load made no geocoding requests")
	}
	snapshot := snapshotLocations(ctx, t)

	second, err := Load(ctx, testPool, res.Apparitions, newGeocoder(), logger)
	if err != nil {
		t.Fatalf("second load: %v", err)
	}

	// Idempotency: no new rows, the same locations, and every lookup
	// answered from geocode_cache.
	if second.Inserted != 0 || second.Updated != len(res.Apparitions) {
		t.Errorf("second load: %+v, want 0 inserted and %d updated", second, len(res.Apparitions))
	}
	if first.Inserted+first.Updated != len(res.Apparitions) {
		t.Errorf("first load: %+v for %d apparitions", first, len(res.Apparitions))
	}
	if n := len(nominatim.Requests()) - requestsAfterFirst; n != 0 {
		t.Errorf("second load made %d geocoding requests, want 0", n)
	}
	if after := snapshotLocations(ctx, t); !equalSnapshots(snapshot, after) {
		t.Errorf("locations changed between loads:\nfirst  %v\nsecond %v", snapshot, after)
	}

	seedCount, err := seed.Apparitions()
	if err != nil {
		t.Fatal(err)
	}
	total, err := q.CountApparitions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := int64(len(seedCount) + first.Inserted); total != want {
		t.Errorf("rows = %d, want %d", total, want)
	}

	// Spot checks of what landed in the database.
	garabandal, err := q.GetApparitionBySlug(ctx, "garabandal-1961")
	if err != nil {
		t.Fatal(err)
	}
	if garabandal.Lat == nil || *garabandal.Lat != 43.2963 || deref(garabandal.GeocodeQuery) != "Garabandal, Spain" {
		t.Errorf("garabandal location = %v, query %q", garabandal.Lat, deref(garabandal.GeocodeQuery))
	}
	if garabandal.Approximate {
		t.Error("a place-level location should not be marked approximate")
	}
	if garabandal.Summary != nil || garabandal.ApprovalStatus != scrape.StatusNegative {
		t.Errorf("garabandal = %+v", garabandal)
	}

	akita, err := q.GetApparitionBySlug(ctx, "akita-1973")
	if err != nil {
		t.Fatal(err)
	}
	if akita.Lat == nil || *akita.Lat != *seedAkita.Lat || akita.GeocodeQuery != nil {
		t.Errorf("seed coordinates for akita not kept: %v (query %v)", akita.Lat, akita.GeocodeQuery)
	}
	if akita.ApprovalNote == nil || *akita.ApprovalNote != "Approved by local bishop (1984)" {
		t.Errorf("akita note = %v", akita.ApprovalNote)
	}

	zeitoun, err := q.GetApparitionBySlug(ctx, "zeitoun-1968")
	if err != nil {
		t.Fatal(err)
	}
	if zeitoun.ApprovalStatus != scrape.StatusCoptic || zeitoun.EndYear == nil || *zeitoun.EndYear != 1971 {
		t.Errorf("zeitoun = %+v", zeitoun)
	}

	ungeocoded, err := q.ListUngeocoded(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ungeocoded) == 0 {
		t.Error("expected some fixtures to stay ungeocoded (fake geocoder knows few places)")
	}

	// The geocode subcommand's path finds nothing new to do: misses are cached.
	before := len(nominatim.Requests())
	stats, err := GeocodeMissing(ctx, q, newGeocoder(), logger)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Located != 0 || stats.NotFound != len(ungeocoded) || len(nominatim.Requests()) != before {
		t.Errorf("geocode rerun: %+v, %d requests", stats, len(nominatim.Requests())-before)
	}
}

func TestLoadWithoutGeocoderKeepsLocations(t *testing.T) {
	if testPool == nil {
		t.Skip(skipMessage)
	}
	ctx := t.Context()
	if _, err := testPool.Exec(ctx, "TRUNCATE apparitions, geocode_cache RESTART IDENTITY"); err != nil {
		t.Fatal(err)
	}
	q := db.New(testPool)
	dir := t.TempDir()
	res, err := scrape.ParseCache(dir, scrape.DefaultBaseURL, scrapetest.Install(t, dir), 2026)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.DiscardHandler)

	nominatim := geocodetest.New(t, fakePlaces)
	g := geocode.New(geocode.NewNominatim(geocode.NominatimConfig{
		BaseURL: nominatim.URL, Interval: time.Millisecond, Client: nominatim.Client(),
	}), geocode.DBCache{Queries: q})
	if _, err := Load(ctx, testPool, res.Apparitions, g, logger); err != nil {
		t.Fatal(err)
	}
	before := snapshotLocations(ctx, t)

	// --no-geocode: a reload must not clear any stored location.
	if _, err := Load(ctx, testPool, res.Apparitions, nil, logger); err != nil {
		t.Fatal(err)
	}
	if after := snapshotLocations(ctx, t); !equalSnapshots(before, after) {
		t.Errorf("locations changed on a reload without geocoding")
	}
	japan, err := q.GetApparitionBySlug(ctx, "akita-1973")
	if err != nil {
		t.Fatal(err)
	}
	if deref(japan.GeocodeQuery) != "Japan" || japan.Lat == nil {
		t.Errorf("coarse result not stored with its query: %q %v", deref(japan.GeocodeQuery), japan.Lat)
	}
	if !japan.Approximate {
		t.Error("a country-level location should be marked approximate")
	}
}

type point struct{ lat, lon float64 }

func snapshotLocations(ctx context.Context, t *testing.T) map[string]point {
	t.Helper()
	rows, err := testPool.Query(ctx, "SELECT slug, lat, lon FROM apparitions WHERE location IS NOT NULL")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]point{}
	for rows.Next() {
		var slug string
		var p point
		if err := rows.Scan(&slug, &p.lat, &p.lon); err != nil {
			t.Fatal(err)
		}
		out[slug] = p
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func equalSnapshots(a, b map[string]point) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
