package api

import (
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

func ptr[T any](v T) *T { return &v }

func TestParseApparitionQueryValid(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  db.ListApparitionsParams
	}{
		{name: "empty", query: "", want: db.ListApparitionsParams{}},
		{
			name:  "bbox",
			query: "bbox=-10.5,35,30,60.25",
			want: db.ListApparitionsParams{
				MinLon: ptr(-10.5), MinLat: ptr(35.0), MaxLon: ptr(30.0), MaxLat: ptr(60.25),
			},
		},
		{
			name:  "bbox with spaces and full world",
			query: "bbox=" + url.QueryEscape("-180, -90, 180, 90"),
			want: db.ListApparitionsParams{
				MinLon: ptr(-180.0), MinLat: ptr(-90.0), MaxLon: ptr(180.0), MaxLat: ptr(90.0),
			},
		},
		{
			name:  "years",
			query: "from=1800&to=1900",
			want:  db.ListApparitionsParams{YearFrom: ptr(int32(1800)), YearTo: ptr(int32(1900))},
		},
		{
			name:  "same from and to",
			query: "from=1858&to=1858",
			want:  db.ListApparitionsParams{YearFrom: ptr(int32(1858)), YearTo: ptr(int32(1858))},
		},
		{
			name:  "countries are upper-cased and kept in order",
			query: "country=fr&country=Pt",
			want:  db.ListApparitionsParams{Countries: []string{"FR", "PT"}},
		},
		{
			name:  "statuses",
			query: "status=vatican&status=no_decision",
			want:  db.ListApparitionsParams{Statuses: []string{"vatican", "no_decision"}},
		},
		{
			name:  "q is trimmed",
			query: "q=" + url.QueryEscape("  Lourdes "),
			want:  db.ListApparitionsParams{Q: ptr("Lourdes")},
		},
		{name: "blank q is no filter", query: "q=+++", want: db.ListApparitionsParams{}},
		{
			name:  "q at the length limit, counted in characters",
			query: "q=" + url.QueryEscape(strings.Repeat("é", maxQueryLength)),
			want:  db.ListApparitionsParams{Q: ptr(strings.Repeat("é", maxQueryLength))},
		},
		{name: "unknown parameters are ignored", query: "page=2", want: db.ListApparitionsParams{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("parse query: %v", err)
			}
			got, err := parseApparitionQuery(values)
			if err != nil {
				t.Fatalf("parseApparitionQuery(%q) error: %v", tt.query, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseApparitionQuery(%q) =\n %+v\nwant\n %+v", tt.query, got, tt.want)
			}
		})
	}
}

func TestParseApparitionQueryInvalid(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantMsg string
	}{
		{"bbox too few parts", "bbox=1,2,3", "bbox must be"},
		{"bbox too many parts", "bbox=1,2,3,4,5", "bbox must be"},
		{"bbox not a number", "bbox=a,2,3,4", "minLon must be a number"},
		{"bbox NaN", "bbox=0,NaN,3,4", "minLat must be a number"},
		{"bbox infinite", "bbox=0,0,Inf,4", "maxLon must be a number"},
		{"bbox longitude out of range", "bbox=-181,0,10,10", "longitudes"},
		{"bbox latitude out of range", "bbox=0,0,10,91", "latitudes"},
		{"bbox inverted longitudes", "bbox=10,0,0,10", "minLon must not exceed maxLon"},
		{"bbox inverted latitudes", "bbox=0,10,10,0", "minLat must not exceed maxLat"},
		{"bbox repeated", "bbox=0,0,1,1&bbox=0,0,2,2", "at most once"},
		{"from not a number", "from=abc", "from must be a whole year"},
		{"to fractional", "to=1900.5", "to must be a whole year"},
		{"from empty", "from=", "from must be a whole year"},
		{"from too small", "from=0", "between"},
		{"to too large", "to=10000", "between"},
		{"to overflows int32", "to=99999999999", "whole year"},
		{"from after to", "from=1900&to=1800", "must not be later"},
		{"from repeated", "from=1800&from=1900", "at most once"},
		{"country too long", "country=FRA", "two-letter"},
		{"country empty", "country=", "two-letter"},
		{"country digits", "country=F1", "two-letter"},
		{"one bad country among good", "country=FR&country=xx1", "two-letter"},
		{"unknown status", "status=approved", "unknown status"},
		{"status wrong case", "status=Vatican", "unknown status"},
		{"status empty", "status=", "unknown status"},
		{"q too long", "q=" + strings.Repeat("a", maxQueryLength+1), "at most 100 characters"},
		{"q repeated", "q=a&q=b", "at most once"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("parse query: %v", err)
			}
			_, err = parseApparitionQuery(values)
			var qe *queryError
			if !errors.As(err, &qe) {
				t.Fatalf("parseApparitionQuery(%q) error = %v, want *queryError", tt.query, err)
			}
			if !strings.Contains(qe.Error(), tt.wantMsg) {
				t.Errorf("error %q does not mention %q", qe.Error(), tt.wantMsg)
			}
		})
	}
}
