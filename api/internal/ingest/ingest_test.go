package ingest

import (
	"testing"

	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

func TestUpsertParamsGeocodeQuery(t *testing.T) {
	a := scrape.Apparition{
		Slug: "lourdes-1858", Title: "Our Lady of Lourdes", StartYear: 1858,
		Place: "Lourdes", Region: "Hautes-Pyrénées", Country: "France", CountryCode: "FR",
		ApprovalStatus: scrape.StatusVatican, SourceURL: "https://example.com/lourdes",
	}
	precise := "Lourdes, Hautes-Pyrénées, France"
	coarse := "France"
	stale := "Somewhere Else, France"

	tests := []struct {
		name   string
		stored map[string]*string
		want   *string
	}{
		{"new row gets the precise query", map[string]*string{}, &precise},
		{"stored fallback query is kept", map[string]*string{"lourdes-1858": &coarse}, &coarse},
		{"hand-set location (NULL query) is kept", map[string]*string{"lourdes-1858": nil}, nil},
		{"stale query is replaced", map[string]*string{"lourdes-1858": &stale}, &precise},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := UpsertParams(a, tt.stored)
			switch {
			case tt.want == nil && p.GeocodeQuery != nil:
				t.Errorf("GeocodeQuery = %q, want nil", *p.GeocodeQuery)
			case tt.want != nil && (p.GeocodeQuery == nil || *p.GeocodeQuery != *tt.want):
				t.Errorf("GeocodeQuery = %v, want %q", p.GeocodeQuery, *tt.want)
			}
		})
	}
}

func TestUpsertParamsMapsEmptyToNull(t *testing.T) {
	p := UpsertParams(scrape.Apparition{Slug: "x-1900", Title: "X", StartYear: 1900, Place: "X", Country: "Narnia"}, nil)
	if p.Region != nil || p.CountryCode != nil || p.ApprovalNote != nil || p.DateText != nil || p.EndYear != nil {
		t.Errorf("empty fields not NULL: %+v", p)
	}
	if p.Visionaries == nil {
		t.Error("visionaries must be non-nil")
	}
	if p.Summary != nil {
		t.Error("summary must stay nil")
	}
}
