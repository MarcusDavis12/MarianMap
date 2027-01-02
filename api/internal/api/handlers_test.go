package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// fakeStore is an in-memory Store. Each field is returned by the matching
// method; err, when set, is returned by every method instead.
type fakeStore struct {
	detail    map[string]db.GetApparitionBySlugRow
	list      []db.ListApparitionsRow
	countries []db.ListFilterCountriesRow
	statuses  []db.ListFilterStatusesRow
	years     *db.GetYearRangeRow // nil: no geocoded rows
	total     int64
	centuries []db.StatsByCenturyRow
	byStatus  []db.StatsByStatusRow
	err       error

	gotListParams db.ListApparitionsParams
}

func (f *fakeStore) GetApparitionBySlug(_ context.Context, slug string) (db.GetApparitionBySlugRow, error) {
	if f.err != nil {
		return db.GetApparitionBySlugRow{}, f.err
	}
	row, ok := f.detail[slug]
	if !ok {
		return db.GetApparitionBySlugRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListApparitions(_ context.Context, arg db.ListApparitionsParams) ([]db.ListApparitionsRow, error) {
	f.gotListParams = arg
	return f.list, f.err
}

func (f *fakeStore) ListFilterCountries(context.Context) ([]db.ListFilterCountriesRow, error) {
	return f.countries, f.err
}

func (f *fakeStore) ListFilterStatuses(context.Context) ([]db.ListFilterStatusesRow, error) {
	return f.statuses, f.err
}

func (f *fakeStore) GetYearRange(context.Context) (db.GetYearRangeRow, error) {
	if f.err != nil {
		return db.GetYearRangeRow{}, f.err
	}
	if f.years == nil {
		return db.GetYearRangeRow{}, pgx.ErrNoRows
	}
	return *f.years, nil
}

func (f *fakeStore) CountApparitions(context.Context) (int64, error) { return f.total, f.err }

func (f *fakeStore) StatsByCentury(context.Context) ([]db.StatsByCenturyRow, error) {
	return f.centuries, f.err
}

func (f *fakeStore) StatsByStatus(context.Context) ([]db.StatsByStatusRow, error) {
	return f.byStatus, f.err
}

func newTestRouter(store Store) http.Handler {
	return NewRouter(Config{
		Store:       store,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		CORSOrigins: []string{"http://localhost:5173"},
	})
}

// get performs a GET against h and returns the recorded response.
func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

// decode asserts the status and content type, then decodes the JSON body.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantType string) T {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, wantStatus, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != wantType {
		t.Errorf("Content-Type = %q, want %q", got, wantType)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body, err)
	}
	return v
}

func lourdesRow() db.GetApparitionBySlugRow {
	return db.GetApparitionBySlugRow{
		Slug:           "lourdes-1858",
		Title:          "Our Lady of Lourdes",
		StartYear:      1858,
		DateText:       ptr("February 11 - July 16, 1858"),
		Place:          "Lourdes",
		Region:         ptr("Hautes-Pyrénées"),
		Country:        "France",
		CountryCode:    ptr("FR"),
		Lon:            ptr(-0.0458),
		Lat:            ptr(43.0947),
		Visionaries:    []string{"Bernadette Soubirous"},
		ApprovalStatus: "vatican",
		ApprovalNote:   ptr("Approved 1862"),
		SourceUrl:      "https://example.com/lourdes",
	}
}

func TestHealthz(t *testing.T) {
	rec := get(t, newTestRouter(&fakeStore{}), "/healthz")
	body := decode[map[string]string](t, rec, http.StatusOK, contentTypeJSON)
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestHealthzReportsDatabase(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   map[string]string
	}{
		{"up", nil, http.StatusOK, map[string]string{"status": "ok", "database": "ok"}},
		{"down", errors.New("connection refused"), http.StatusServiceUnavailable,
			map[string]string{"status": "unavailable", "database": "unreachable"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewRouter(Config{
				Store:  &fakeStore{},
				Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
				Ping:   func(context.Context) error { return tt.pingErr },
			})
			body := decode[map[string]string](t, get(t, h, "/healthz"), tt.wantStatus, contentTypeJSON)
			if !reflect.DeepEqual(body, tt.wantBody) {
				t.Errorf("body = %v, want %v", body, tt.wantBody)
			}
		})
	}
}

func TestListApparitions(t *testing.T) {
	store := &fakeStore{list: []db.ListApparitionsRow{{
		Slug: "lourdes-1858", Title: "Our Lady of Lourdes", StartYear: 1858,
		DateText: ptr("Feb 11, 1858 - July 16, 1858"),
		Place:    "Lourdes", Country: "France", CountryCode: ptr("FR"),
		ApprovalStatus: "vatican", Lon: -0.0458, Lat: 43.0947, Approximate: true,
	}}}
	rec := get(t, newTestRouter(store), "/api/apparitions?country=fr&status=vatican&q=+lourdes+")

	// Compare the raw JSON so null-vs-absent and key names are checked too.
	var got any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var want any
	_ = json.Unmarshal([]byte(`{
	  "type": "FeatureCollection",
	  "features": [{
	    "type": "Feature",
	    "id": "lourdes-1858",
	    "geometry": {"type": "Point", "coordinates": [-0.0458, 43.0947]},
	    "properties": {
	      "slug": "lourdes-1858", "title": "Our Lady of Lourdes",
	      "startYear": 1858, "endYear": null, "startMonth": 2, "startDay": 11,
	      "place": "Lourdes", "country": "France", "countryCode": "FR",
	      "approvalStatus": "vatican", "approximate": true
	    }
	  }]
	}`), &want)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != contentTypeGeoJSON {
		t.Errorf("Content-Type = %q, want %q", ct, contentTypeGeoJSON)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %s", rec.Body)
	}

	wantParams := db.ListApparitionsParams{
		Countries: []string{"FR"}, Statuses: []string{"vatican"}, Q: ptr("lourdes"),
	}
	if !reflect.DeepEqual(store.gotListParams, wantParams) {
		t.Errorf("store got %+v, want %+v", store.gotListParams, wantParams)
	}
}

func TestListApparitionsEmptyIsArray(t *testing.T) {
	rec := get(t, newTestRouter(&fakeStore{}), "/api/apparitions")
	if !strings.Contains(rec.Body.String(), `"features":[]`) {
		t.Errorf("body = %s, want features to be an empty array", rec.Body)
	}
}

func TestListApparitionsBadQuery(t *testing.T) {
	store := &fakeStore{}
	rec := get(t, newTestRouter(store), "/api/apparitions?status=bogus")
	body := decode[errorBody](t, rec, http.StatusBadRequest, contentTypeJSON)
	if !strings.Contains(body.Error, "bogus") {
		t.Errorf("error = %q, want it to name the bad value", body.Error)
	}
}

func TestGetApparition(t *testing.T) {
	store := &fakeStore{detail: map[string]db.GetApparitionBySlugRow{"lourdes-1858": lourdesRow()}}
	rec := get(t, newTestRouter(store), "/api/apparitions/lourdes-1858")
	got := decode[apparitionDetail](t, rec, http.StatusOK, contentTypeJSON)

	want := toDetail(lourdesRow())
	if !reflect.DeepEqual(got, want) {
		t.Errorf("detail = %+v, want %+v", got, want)
	}
	if got.ApprovalStatusLabel != "Vatican approved" {
		t.Errorf("label = %q", got.ApprovalStatusLabel)
	}
	if !strings.Contains(rec.Body.String(), `"summary":null`) {
		t.Errorf("summary should be present as null: %s", rec.Body)
	}
}

func TestGetApparitionUngeocodedHasNullCoordinates(t *testing.T) {
	row := lourdesRow()
	row.Lon, row.Lat, row.Visionaries = nil, nil, nil
	store := &fakeStore{detail: map[string]db.GetApparitionBySlugRow{row.Slug: row}}
	rec := get(t, newTestRouter(store), "/api/apparitions/"+row.Slug)
	body := rec.Body.String()
	for _, want := range []string{`"lat":null`, `"lon":null`, `"visionaries":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %s: %s", want, body)
		}
	}
}

func TestGetApparitionNotFound(t *testing.T) {
	rec := get(t, newTestRouter(&fakeStore{}), "/api/apparitions/nowhere-2000")
	body := decode[errorBody](t, rec, http.StatusNotFound, contentTypeJSON)
	if !strings.Contains(body.Error, "nowhere-2000") {
		t.Errorf("error = %q", body.Error)
	}
}

func TestFilters(t *testing.T) {
	store := &fakeStore{
		countries: []db.ListFilterCountriesRow{{Code: "FR", Name: "France", Count: 6}},
		// Deliberately out of display order: the handler must reorder.
		statuses: []db.ListFilterStatusesRow{
			{Value: "negative", Count: 1}, {Value: "bishop", Count: 3}, {Value: "vatican", Count: 12},
		},
		years: &db.GetYearRangeRow{MinYear: 40, MaxYear: 1989},
	}
	got := decode[filterOptions](t, get(t, newTestRouter(store), "/api/filters"), http.StatusOK, contentTypeJSON)

	want := filterOptions{
		Countries: []countryOption{{Code: "FR", Name: "France", Count: 6}},
		Statuses: []statusCount{
			{Value: "vatican", Label: "Vatican approved", Count: 12},
			{Value: "bishop", Label: "Approved by local bishop", Count: 3},
			{Value: "negative", Label: "Negative decision", Count: 1},
		},
		YearRange: &yearRange{Min: 40, Max: 1989},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("filters = %+v, want %+v", got, want)
	}
}

func TestFiltersEmptyDatabase(t *testing.T) {
	rec := get(t, newTestRouter(&fakeStore{}), "/api/filters")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	const want = `{"countries":[],"statuses":[],"yearRange":null}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestStats(t *testing.T) {
	store := &fakeStore{
		total:     5,
		centuries: []db.StatsByCenturyRow{{Century: 19, Count: 3}, {Century: 20, Count: 2}},
		byStatus:  []db.StatsByStatusRow{{Value: "bishop", Count: 1}, {Value: "vatican", Count: 4}},
	}
	got := decode[stats](t, get(t, newTestRouter(store), "/api/stats"), http.StatusOK, contentTypeJSON)
	want := stats{
		Total:     5,
		ByCentury: []centuryCount{{Century: 19, Count: 3}, {Century: 20, Count: 2}},
		ByStatus: []statusCount{
			{Value: "vatican", Label: "Vatican approved", Count: 4},
			{Value: "bishop", Label: "Approved by local bishop", Count: 1},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("stats = %+v, want %+v", got, want)
	}
}

func TestStoreErrorsAreGeneric500s(t *testing.T) {
	store := &fakeStore{err: errors.New("pq: password authentication failed for user secret")}
	h := newTestRouter(store)
	for _, path := range []string{
		"/api/apparitions", "/api/apparitions/lourdes-1858", "/api/filters", "/api/stats",
	} {
		t.Run(path, func(t *testing.T) {
			body := decode[errorBody](t, get(t, h, path), http.StatusInternalServerError, contentTypeJSON)
			if body.Error != "internal server error" {
				t.Errorf("error = %q, want a generic message", body.Error)
			}
		})
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	h := newTestRouter(&fakeStore{})

	decode[errorBody](t, get(t, h, "/api/nope"), http.StatusNotFound, contentTypeJSON)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/apparitions", nil))
	decode[errorBody](t, rec, http.StatusMethodNotAllowed, contentTypeJSON)
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q", allow)
	}
}
