// Package seed loads a small, hand-checked set of well-known apparition sites
// into the database, so the API and map have real data before the ingest
// pipeline has run. Coordinates are approximate; summaries are left empty on
// purpose (see docs/contract.md).
package seed

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

//go:embed apparitions.json
var apparitionsJSON []byte

// record is one entry in apparitions.json. Field names follow the API's
// camelCase JSON so the file reads like the API responses.
type record struct {
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	StartYear      int32    `json:"startYear"`
	EndYear        *int32   `json:"endYear"`
	DateText       *string  `json:"dateText"`
	Place          string   `json:"place"`
	Region         *string  `json:"region"`
	Country        string   `json:"country"`
	CountryCode    *string  `json:"countryCode"`
	Lat            *float64 `json:"lat"`
	Lon            *float64 `json:"lon"`
	Visionaries    []string `json:"visionaries"`
	ApprovalStatus string   `json:"approvalStatus"`
	ApprovalNote   *string  `json:"approvalNote"`
	SourceURL      string   `json:"sourceUrl"`
}

// Apparitions decodes and validates the embedded seed file and returns it as
// upsert parameters.
func Apparitions() ([]db.UpsertApparitionParams, error) {
	dec := json.NewDecoder(bytes.NewReader(apparitionsJSON))
	dec.DisallowUnknownFields()

	var records []record
	if err := dec.Decode(&records); err != nil {
		return nil, fmt.Errorf("seed: decode apparitions.json: %w", err)
	}

	params := make([]db.UpsertApparitionParams, 0, len(records))
	seen := make(map[string]bool, len(records))
	for _, r := range records {
		if err := r.validate(); err != nil {
			return nil, fmt.Errorf("seed: %s: %w", r.Slug, err)
		}
		if seen[r.Slug] {
			return nil, fmt.Errorf("seed: duplicate slug %q", r.Slug)
		}
		seen[r.Slug] = true
		params = append(params, r.params())
	}
	return params, nil
}

// Load upserts every seed apparition and returns how many were written. It is
// idempotent: running it again updates the same rows by slug.
func Load(ctx context.Context, q *db.Queries) (int, error) {
	params, err := Apparitions()
	if err != nil {
		return 0, err
	}
	for _, p := range params {
		if _, err := q.UpsertApparition(ctx, p); err != nil {
			return 0, fmt.Errorf("seed: upsert %s: %w", p.Slug, err)
		}
	}
	return len(params), nil
}

func (r record) validate() error {
	switch {
	case r.Slug == "", r.Title == "", r.Place == "", r.Country == "", r.SourceURL == "":
		return fmt.Errorf("slug, title, place, country and sourceUrl are required")
	case r.Lat == nil || r.Lon == nil:
		return fmt.Errorf("lat and lon are required")
	case *r.Lat < -90 || *r.Lat > 90 || *r.Lon < -180 || *r.Lon > 180:
		return fmt.Errorf("coordinates out of range: %v, %v", *r.Lat, *r.Lon)
	case r.EndYear != nil && *r.EndYear < r.StartYear:
		return fmt.Errorf("endYear %d before startYear %d", *r.EndYear, r.StartYear)
	case r.CountryCode != nil && len(*r.CountryCode) != 2:
		return fmt.Errorf("countryCode %q is not ISO 3166-1 alpha-2", *r.CountryCode)
	}
	if _, ok := db.ApprovalStatusLabel(r.ApprovalStatus); !ok {
		return fmt.Errorf("unknown approvalStatus %q", r.ApprovalStatus)
	}
	return nil
}

func (r record) params() db.UpsertApparitionParams {
	visionaries := r.Visionaries
	if visionaries == nil {
		visionaries = []string{}
	}
	return db.UpsertApparitionParams{
		Slug:           r.Slug,
		Title:          r.Title,
		StartYear:      r.StartYear,
		EndYear:        r.EndYear,
		DateText:       r.DateText,
		Place:          r.Place,
		Region:         r.Region,
		Country:        r.Country,
		CountryCode:    r.CountryCode,
		Lon:            r.Lon,
		Lat:            r.Lat,
		Visionaries:    visionaries,
		ApprovalStatus: r.ApprovalStatus,
		ApprovalNote:   r.ApprovalNote,
		SourceUrl:      r.SourceURL,
		// Summary stays nil: summaries are written for the project later.
	}
}
