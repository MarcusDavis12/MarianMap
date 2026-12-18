package api

// Integration tests: the real router against PostGIS in a testcontainer,
// loaded with the seed data. They skip with -short or when Docker is not
// available.

import (
	"context"
	"flag"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/db/seed"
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

// setupDB skips the test when no database is available; otherwise it reloads
// the seed data and returns a router backed by the real database.
func setupDB(t *testing.T) http.Handler {
	t.Helper()
	if testPool == nil {
		t.Skip(skipMessage)
	}
	ctx := t.Context()
	if _, err := testPool.Exec(ctx, "TRUNCATE apparitions, geocode_cache RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := seed.Load(ctx, db.New(testPool)); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return NewRouter(Config{
		Store:  db.New(testPool),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Ping:   testPool.Ping,
	})
}

// insertUngeocoded adds a site without coordinates, which the map endpoints
// must leave out.
func insertUngeocoded(t *testing.T) {
	t.Helper()
	_, err := db.New(testPool).UpsertApparition(t.Context(), db.UpsertApparitionParams{
		Slug: "nowhere-1900", Title: "Our Lady of Nowhere", StartYear: 1900,
		Place: "Nowhere", Country: "France", CountryCode: ptr("FR"),
		Visionaries: []string{}, ApprovalStatus: "faith_expression",
		SourceUrl: "https://example.com/nowhere",
	})
	if err != nil {
		t.Fatalf("insert ungeocoded: %v", err)
	}
}

func featureSlugs(fc featureCollection) []string {
	out := make([]string, len(fc.Features))
	for i, f := range fc.Features {
		out[i] = f.ID
	}
	return out
}

func TestIntegrationHealthz(t *testing.T) {
	h := setupDB(t)
	body := decode[map[string]string](t, get(t, h, "/healthz"), http.StatusOK, contentTypeJSON)
	if body["database"] != "ok" {
		t.Errorf("database = %q, want ok", body["database"])
	}
}

func TestIntegrationListApparitions(t *testing.T) {
	h := setupDB(t)
	insertUngeocoded(t)

	all := decode[featureCollection](t, get(t, h, "/api/apparitions"), http.StatusOK, contentTypeGeoJSON)
	seedRows, err := seed.Apparitions()
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Features) != len(seedRows) {
		t.Errorf("got %d features, want %d (the ungeocoded site must be excluded)", len(all.Features), len(seedRows))
	}
	if slices.Contains(featureSlugs(all), "nowhere-1900") {
		t.Error("ungeocoded site returned")
	}

	tests := []struct {
		name  string
		query string
		want  []string // in API order: start year, then title
	}{
		{"single country, lower case", "country=pt", []string{"fatima-1917"}},
		{"several countries", "country=BE&country=IE",
			[]string{"knock-1879", "beauraing-1932", "banneux-1933"}},
		{"status", "status=negative", []string{"necedah-1949"}},
		{"several statuses", "status=coptic&status=no_decision",
			[]string{"zeitoun-1968", "medjugorje-1981"}},
		{"year overlap catches multi-year sites", "from=1700&to=1720", []string{"laus-1664"}},
		{"from only", "from=1981", []string{"akita-1973", "kibeho-1981", "medjugorje-1981"}},
		{"to only", "to=1100", []string{"zaragoza-40", "walsingham-1061"}},
		{"bbox around Ireland and Britain", "bbox=-11,50,2,56", []string{"walsingham-1061", "knock-1879"}},
		{"q matches title case-insensitively", "q=LOURDES", []string{"lourdes-1858"}},
		{"q matches region", "q=Akita", []string{"akita-1973"}},
		{"q matches country", "q=rwanda", []string{"kibeho-1981"}},
		{"q with LIKE wildcards is literal", "q=%25", []string{}},
		{"combined filters", "country=FR&status=vatican&from=1840&to=1860",
			[]string{"la-salette-1846", "lourdes-1858"}},
		{"no match", "country=AQ", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fc := decode[featureCollection](t, get(t, h, "/api/apparitions?"+tt.query), http.StatusOK, contentTypeGeoJSON)
			if got := featureSlugs(fc); !slices.Equal(got, tt.want) {
				t.Errorf("slugs = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntegrationListApparitionsRejectsBadQuery(t *testing.T) {
	h := setupDB(t)
	for _, q := range []string{"bbox=1,2,3", "from=x", "from=1900&to=1800", "status=approved", "country=FRA"} {
		decode[errorBody](t, get(t, h, "/api/apparitions?"+q), http.StatusBadRequest, contentTypeJSON)
	}
}

func TestIntegrationGetApparition(t *testing.T) {
	h := setupDB(t)
	insertUngeocoded(t)

	got := decode[apparitionDetail](t, get(t, h, "/api/apparitions/lourdes-1858"), http.StatusOK, contentTypeJSON)
	if got.Title != "Our Lady of Lourdes" || got.CountryCode == nil || *got.CountryCode != "FR" {
		t.Errorf("unexpected detail: %+v", got)
	}
	if got.ApprovalStatusLabel != "Vatican approved" {
		t.Errorf("label = %q", got.ApprovalStatusLabel)
	}
	if got.Lat == nil || got.Lon == nil || *got.Lat < 43 || *got.Lat > 43.2 {
		t.Errorf("coordinates = %v, %v", got.Lat, got.Lon)
	}
	if !slices.Equal(got.Visionaries, []string{"Bernadette Soubirous"}) {
		t.Errorf("visionaries = %v", got.Visionaries)
	}

	ungeocoded := decode[apparitionDetail](t, get(t, h, "/api/apparitions/nowhere-1900"), http.StatusOK, contentTypeJSON)
	if ungeocoded.Lat != nil || ungeocoded.Lon != nil {
		t.Errorf("ungeocoded coordinates = %v, %v, want null", ungeocoded.Lat, ungeocoded.Lon)
	}

	decode[errorBody](t, get(t, h, "/api/apparitions/does-not-exist"), http.StatusNotFound, contentTypeJSON)
}

func TestIntegrationFilters(t *testing.T) {
	h := setupDB(t)
	insertUngeocoded(t)

	got := decode[filterOptions](t, get(t, h, "/api/filters"), http.StatusOK, contentTypeJSON)

	if got.YearRange == nil || *got.YearRange != (yearRange{Min: 40, Max: 1989}) {
		t.Errorf("yearRange = %+v, want {40 1989}", got.YearRange)
	}
	france := slices.IndexFunc(got.Countries, func(c countryOption) bool { return c.Code == "FR" })
	if france < 0 || got.Countries[france] != (countryOption{Code: "FR", Name: "France", Count: 5}) {
		t.Errorf("countries = %+v, want France with its 5 geocoded sites", got.Countries)
	}
	var values []string
	for _, s := range got.Statuses {
		values = append(values, s.Value)
	}
	// Display order; faith_expression only has the ungeocoded site, so it
	// is left out.
	want := []string{"vatican", "bishop", "coptic", "traditional", "negative", "no_decision"}
	if !slices.Equal(values, want) {
		t.Errorf("statuses = %v, want %v", values, want)
	}
}

func TestIntegrationFiltersWithNothingGeocoded(t *testing.T) {
	h := setupDB(t)
	if _, err := testPool.Exec(t.Context(), "TRUNCATE apparitions"); err != nil {
		t.Fatal(err)
	}
	insertUngeocoded(t)

	got := decode[filterOptions](t, get(t, h, "/api/filters"), http.StatusOK, contentTypeJSON)
	want := filterOptions{Countries: []countryOption{}, Statuses: []statusCount{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("filters = %+v, want empty lists and a null yearRange", got)
	}
}

func TestIntegrationStats(t *testing.T) {
	h := setupDB(t)
	insertUngeocoded(t)

	got := decode[stats](t, get(t, h, "/api/stats"), http.StatusOK, contentTypeJSON)

	// Stats cover the whole dataset, geocoded or not: 19 seed sites + 1.
	if got.Total != 20 {
		t.Errorf("total = %d, want 20", got.Total)
	}
	var sum int64
	for _, c := range got.ByCentury {
		sum += c.Count
	}
	if sum != got.Total {
		t.Errorf("byCentury sums to %d, want %d", sum, got.Total)
	}
	if got.ByCentury[0] != (centuryCount{Century: 1, Count: 1}) {
		t.Errorf("first century = %+v, want Zaragoza alone in century 1", got.ByCentury[0])
	}
	if got.ByStatus[0].Value != "vatican" || got.ByStatus[0].Label != "Vatican approved" {
		t.Errorf("first status = %+v, want vatican first", got.ByStatus[0])
	}
	faith := slices.IndexFunc(got.ByStatus, func(s statusCount) bool { return s.Value == "faith_expression" })
	if faith < 0 || got.ByStatus[faith].Count != 1 {
		t.Errorf("byStatus = %+v, want faith_expression counted once", got.ByStatus)
	}
}
