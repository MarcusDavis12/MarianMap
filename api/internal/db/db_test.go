package db_test

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/db/seed"
)

// postgisImage matches the image in docker-compose.yml.
const postgisImage = "postgis/postgis:17-3.5"

// testPool is shared by every test in the package. It is nil when Docker is
// unavailable (or -short is set), in which case the tests skip.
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

// setup skips the test when no database is available, otherwise empties the
// tables and loads the seed data, returning queries bound to the shared pool.
func setup(t *testing.T) (context.Context, *db.Queries) {
	t.Helper()
	if testPool == nil {
		t.Skip(skipMessage)
	}
	ctx := t.Context()
	if _, err := testPool.Exec(ctx, "TRUNCATE apparitions, geocode_cache RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	q := db.New(testPool)
	if _, err := seed.Load(ctx, q); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return ctx, q
}

func ptr[T any](v T) *T { return &v }

func slugs(rows []db.ListApparitionsRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Slug
	}
	return out
}

func seedCount(t *testing.T) int64 {
	t.Helper()
	params, err := seed.Apparitions()
	if err != nil {
		t.Fatalf("seed.Apparitions: %v", err)
	}
	return int64(len(params))
}

func TestMigrateIsIdempotent(t *testing.T) {
	ctx, _ := setup(t)
	if err := db.Migrate(ctx, testPool); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
}

func TestSeedUpsertIsIdempotent(t *testing.T) {
	ctx, q := setup(t)
	want := seedCount(t)

	before, err := q.GetApparitionBySlug(ctx, "lourdes-1858")
	if err != nil {
		t.Fatalf("get lourdes: %v", err)
	}

	if _, err := seed.Load(ctx, q); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	got, err := q.CountApparitions(ctx)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if got != want {
		t.Fatalf("count after reseed = %d, want %d", got, want)
	}

	after, err := q.GetApparitionBySlug(ctx, "lourdes-1858")
	if err != nil {
		t.Fatalf("get lourdes: %v", err)
	}
	if after.ID != before.ID {
		t.Errorf("id changed on upsert: %d -> %d", before.ID, after.ID)
	}
	if !after.UpdatedAt.Time.After(before.UpdatedAt.Time) {
		t.Errorf("updated_at not bumped: %v -> %v", before.UpdatedAt.Time, after.UpdatedAt.Time)
	}
	if !after.CreatedAt.Time.Equal(before.CreatedAt.Time) {
		t.Errorf("created_at changed: %v -> %v", before.CreatedAt.Time, after.CreatedAt.Time)
	}
}

func TestUpsertReportsInsertVersusUpdate(t *testing.T) {
	ctx, q := setup(t)
	p := db.UpsertApparitionParams{
		Slug: "test-2000", Title: "Test", StartYear: 2000, Place: "Testville",
		Country: "Nowhere", Visionaries: []string{}, ApprovalStatus: "no_decision",
		SourceUrl: "https://example.com",
	}
	first, err := q.UpsertApparition(ctx, p)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	second, err := q.UpsertApparition(ctx, p)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if !first.Inserted || second.Inserted {
		t.Errorf("Inserted = %v then %v, want true then false", first.Inserted, second.Inserted)
	}
	if first.ID != second.ID {
		t.Errorf("ids differ: %d vs %d", first.ID, second.ID)
	}
}

func TestUpsertPreservesLocationAndSummary(t *testing.T) {
	ctx, q := setup(t)
	p := db.UpsertApparitionParams{
		Slug: "kibeho-1981", Title: "Our Lady of Kibeho", StartYear: 1981, Place: "Kibeho",
		Country: "Rwanda", CountryCode: ptr("RW"), Visionaries: []string{},
		ApprovalStatus: "vatican", SourceUrl: "https://example.com",
	}
	if _, err := testPool.Exec(ctx, "UPDATE apparitions SET summary = 'hand written' WHERE slug = $1", p.Slug); err != nil {
		t.Fatalf("set summary: %v", err)
	}

	// No coordinates and the same (nil) geocode query: keep the point.
	if _, err := q.UpsertApparition(ctx, p); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, err := q.GetApparitionBySlug(ctx, p.Slug)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Lat == nil || got.Lon == nil {
		t.Fatal("location was cleared by an upsert without coordinates")
	}
	if got.Summary == nil || *got.Summary != "hand written" {
		t.Errorf("summary = %v, want preserved", got.Summary)
	}

	// A different geocode query makes the stored point stale: clear it.
	p.GeocodeQuery = ptr("Kibeho, Rwanda")
	if _, err := q.UpsertApparition(ctx, p); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, err = q.GetApparitionBySlug(ctx, p.Slug)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Lat != nil || got.Lon != nil {
		t.Errorf("location = %v,%v, want cleared after geocode query changed", got.Lat, got.Lon)
	}
}

func TestGetApparitionBySlug(t *testing.T) {
	ctx, q := setup(t)

	got, err := q.GetApparitionBySlug(ctx, "lourdes-1858")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Title != "Our Lady of Lourdes" || got.StartYear != 1858 || got.EndYear != nil {
		t.Errorf("unexpected row: %+v", got)
	}
	if got.Lat == nil || got.Lon == nil || *got.Lat != 43.0947 || *got.Lon != -0.0458 {
		t.Errorf("lat/lon = %v/%v, want 43.0947/-0.0458", got.Lat, got.Lon)
	}
	if !slices.Equal(got.Visionaries, []string{"Bernadette Soubirous"}) {
		t.Errorf("visionaries = %v", got.Visionaries)
	}
	if got.Summary != nil {
		t.Errorf("summary = %q, want nil", *got.Summary)
	}

	_, err = q.GetApparitionBySlug(ctx, "does-not-exist")
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("missing slug err = %v, want pgx.ErrNoRows", err)
	}
}

func TestListApparitionsFilters(t *testing.T) {
	ctx, q := setup(t)
	all := seedCount(t)

	tests := []struct {
		name   string
		params db.ListApparitionsParams
		want   []string // exact slugs in order; nil means check count only
		count  int
	}{
		{name: "no filters", count: int(all)},
		{
			name:   "bbox around Belgium",
			params: db.ListApparitionsParams{MinLon: ptr(2.5), MinLat: ptr(49.5), MaxLon: ptr(6.5), MaxLat: ptr(51.5)},
			want:   []string{"beauraing-1932", "banneux-1933"},
		},
		{
			name:   "year overlap includes multi-year ranges",
			params: db.ListApparitionsParams{YearFrom: ptr[int32](1933), YearTo: ptr[int32](1933)},
			want:   []string{"beauraing-1932", "banneux-1933"},
		},
		{
			name:   "open-ended from",
			params: db.ListApparitionsParams{YearFrom: ptr[int32](1975)},
			want:   []string{"akita-1973", "kibeho-1981", "medjugorje-1981"},
		},
		{
			name:   "open-ended to",
			params: db.ListApparitionsParams{YearTo: ptr[int32](1531)},
			want:   []string{"zaragoza-40", "walsingham-1061", "guadalupe-1531"},
		},
		{
			name:   "countries",
			params: db.ListApparitionsParams{Countries: []string{"PT", "IE"}},
			want:   []string{"knock-1879", "fatima-1917"},
		},
		{
			name:   "statuses",
			params: db.ListApparitionsParams{Statuses: []string{"coptic", "negative"}},
			want:   []string{"necedah-1949", "zeitun-1968"},
		},
		{
			name:   "q matches place case-insensitively",
			params: db.ListApparitionsParams{Q: ptr("LOURDES")},
			want:   []string{"lourdes-1858"},
		},
		{
			name:   "q matches accented title",
			params: db.ListApparitionsParams{Q: ptr("fátima")},
			want:   []string{"fatima-1917"},
		},
		{
			name:   "q matches region and country",
			params: db.ListApparitionsParams{Q: ptr("wisconsin")},
			want:   []string{"robinsonville-1859", "necedah-1949"},
		},
		{
			name:   "q treats LIKE wildcards literally",
			params: db.ListApparitionsParams{Q: ptr("%")},
			want:   []string{},
		},
		{
			name: "combined filters",
			params: db.ListApparitionsParams{
				MinLon: ptr(-10.0), MinLat: ptr(35.0), MaxLon: ptr(10.0), MaxLat: ptr(55.0),
				YearFrom: ptr[int32](1800), YearTo: ptr[int32](1900),
				Countries: []string{"FR"}, Statuses: []string{"vatican"}, Q: ptr("our lady"),
			},
			want: []string{"rue-du-bac-1830", "la-salette-1846", "lourdes-1858", "pontmain-1871"},
		},
		{
			name:   "empty arrays mean no match",
			params: db.ListApparitionsParams{Countries: []string{}},
			want:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := q.ListApparitions(ctx, tt.params)
			if err != nil {
				t.Fatalf("ListApparitions: %v", err)
			}
			if tt.want == nil {
				if len(rows) != tt.count {
					t.Fatalf("got %d rows, want %d", len(rows), tt.count)
				}
				return
			}
			if got := slugs(rows); !slices.Equal(got, tt.want) {
				t.Fatalf("slugs = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGeocodingWorkflow(t *testing.T) {
	ctx, q := setup(t)

	res, err := q.UpsertApparition(ctx, db.UpsertApparitionParams{
		Slug: "siluva-1608", Title: "Our Lady of Šiluva", StartYear: 1608, Place: "Šiluva",
		Country: "Lithuania", CountryCode: ptr("LT"), Visionaries: []string{},
		ApprovalStatus: "vatican", SourceUrl: "https://example.com",
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}

	ungeocoded, err := q.ListUngeocoded(ctx)
	if err != nil {
		t.Fatalf("ListUngeocoded: %v", err)
	}
	if len(ungeocoded) != 1 || ungeocoded[0].Slug != "siluva-1608" {
		t.Fatalf("ungeocoded = %+v, want only siluva-1608", ungeocoded)
	}

	rows, err := q.ListApparitions(ctx, db.ListApparitionsParams{Countries: []string{"LT"}})
	if err != nil {
		t.Fatalf("ListApparitions: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("ungeocoded row listed on the map: %v", slugs(rows))
	}

	if err := q.SetLocation(ctx, db.SetLocationParams{
		ID: res.ID, Lon: 23.2236, Lat: 55.5317, GeocodeQuery: ptr("Šiluva, Lithuania"),
	}); err != nil {
		t.Fatalf("SetLocation: %v", err)
	}

	rows, err = q.ListApparitions(ctx, db.ListApparitionsParams{Countries: []string{"LT"}})
	if err != nil {
		t.Fatalf("ListApparitions: %v", err)
	}
	if len(rows) != 1 || rows[0].Lon != 23.2236 || rows[0].Lat != 55.5317 {
		t.Fatalf("after SetLocation rows = %+v", rows)
	}
}

func TestGeocodeCache(t *testing.T) {
	ctx, q := setup(t)

	if _, err := q.GetGeocodeCache(ctx, "Lourdes, France"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("uncached err = %v, want pgx.ErrNoRows", err)
	}

	hit := db.PutGeocodeCacheParams{
		Query: "Lourdes, France", Lat: ptr(43.0947), Lon: ptr(-0.0458), DisplayName: ptr("Lourdes, Hautes-Pyrénées, France"),
	}
	if err := q.PutGeocodeCache(ctx, hit); err != nil {
		t.Fatalf("put hit: %v", err)
	}
	if err := q.PutGeocodeCache(ctx, db.PutGeocodeCacheParams{Query: "Atlantis"}); err != nil {
		t.Fatalf("put miss: %v", err)
	}
	// Overwriting an entry is allowed.
	if err := q.PutGeocodeCache(ctx, hit); err != nil {
		t.Fatalf("re-put hit: %v", err)
	}

	got, err := q.GetGeocodeCache(ctx, "Lourdes, France")
	if err != nil {
		t.Fatalf("get hit: %v", err)
	}
	if got.Lat == nil || *got.Lat != 43.0947 || got.DisplayName == nil {
		t.Errorf("hit = %+v", got)
	}
	miss, err := q.GetGeocodeCache(ctx, "Atlantis")
	if err != nil {
		t.Fatalf("get miss: %v", err)
	}
	if miss.Lat != nil || miss.Lon != nil {
		t.Errorf("negative cache entry has coordinates: %+v", miss)
	}
}

func TestFilterOptions(t *testing.T) {
	ctx, q := setup(t)

	countries, err := q.ListFilterCountries(ctx)
	if err != nil {
		t.Fatalf("ListFilterCountries: %v", err)
	}
	var france *db.ListFilterCountriesRow
	for i := range countries {
		if countries[i].Code == "FR" {
			france = &countries[i]
		}
	}
	if france == nil || france.Name != "France" || france.Count != 5 {
		t.Errorf("France entry = %+v, want {FR France 5}", france)
	}

	statuses, err := q.ListFilterStatuses(ctx)
	if err != nil {
		t.Fatalf("ListFilterStatuses: %v", err)
	}
	var total int64
	for _, s := range statuses {
		if _, ok := db.ApprovalStatusLabel(s.Value); !ok {
			t.Errorf("unknown status %q", s.Value)
		}
		total += s.Count
	}
	if total != seedCount(t) {
		t.Errorf("status counts sum to %d, want %d", total, seedCount(t))
	}

	years, err := q.GetYearRange(ctx)
	if err != nil {
		t.Fatalf("GetYearRange: %v", err)
	}
	if years.MinYear != 40 || years.MaxYear != 1989 {
		t.Errorf("year range = %+v, want 40..1989", years)
	}

	if _, err := testPool.Exec(ctx, "TRUNCATE apparitions"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := q.GetYearRange(ctx); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("empty year range err = %v, want pgx.ErrNoRows", err)
	}
}

func TestStats(t *testing.T) {
	ctx, q := setup(t)
	// An undated site on the 13th-century list is stored as 1200-1299.
	end := int32(1299)
	if _, err := q.UpsertApparition(ctx, db.UpsertApparitionParams{
		Slug: "somewhere-1200", Title: "Somewhere", StartYear: 1200, EndYear: &end,
		Place: "Somewhere", Country: "Italy", Visionaries: []string{},
		ApprovalStatus: "no_decision", SourceUrl: "https://example.com/",
	}); err != nil {
		t.Fatalf("UpsertApparition: %v", err)
	}

	total, err := q.CountApparitions(ctx)
	if err != nil {
		t.Fatalf("CountApparitions: %v", err)
	}

	centuries, err := q.StatsByCentury(ctx)
	if err != nil {
		t.Fatalf("StatsByCentury: %v", err)
	}
	byCentury := map[int32]int64{}
	var sum int64
	for _, c := range centuries {
		byCentury[c.Century] = c.Count
		sum += c.Count
	}
	if sum != total {
		t.Errorf("century counts sum to %d, want %d", sum, total)
	}
	// AD 40 is the 1st century, 1200 the 13th, 1531 the 16th, 1981 the 20th.
	for century, want := range map[int32]int64{1: 1, 11: 1, 12: 0, 13: 1, 16: 1, 17: 1, 19: 7, 20: 8} {
		if byCentury[century] != want {
			t.Errorf("century %d count = %d, want %d", century, byCentury[century], want)
		}
	}

	statuses, err := q.StatsByStatus(ctx)
	if err != nil {
		t.Fatalf("StatsByStatus: %v", err)
	}
	if len(statuses) == 0 || statuses[0].Value != "vatican" {
		t.Errorf("StatsByStatus first = %+v, want vatican (largest group)", statuses)
	}
}

func TestApprovalStatusCheckConstraint(t *testing.T) {
	ctx, q := setup(t)
	_, err := q.UpsertApparition(ctx, db.UpsertApparitionParams{
		Slug: "bad-2000", Title: "Bad", StartYear: 2000, Place: "X", Country: "Y",
		Visionaries: []string{}, ApprovalStatus: "approved", SourceUrl: "https://example.com",
	})
	if err == nil {
		t.Fatal("expected CHECK constraint violation for unknown approval_status")
	}
}
