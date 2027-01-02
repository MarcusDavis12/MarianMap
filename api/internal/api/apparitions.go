package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// featureCollection is the GeoJSON body of GET /api/apparitions.
type featureCollection struct {
	Type     string    `json:"type"`
	Features []feature `json:"features"`
}

type feature struct {
	Type       string            `json:"type"`
	ID         string            `json:"id"`
	Geometry   pointGeometry     `json:"geometry"`
	Properties featureProperties `json:"properties"`
}

type pointGeometry struct {
	Type        string     `json:"type"`
	Coordinates [2]float64 `json:"coordinates"` // [lon, lat]
}

type featureProperties struct {
	Slug           string  `json:"slug"`
	Title          string  `json:"title"`
	StartYear      int32   `json:"startYear"`
	EndYear        *int32  `json:"endYear"`
	StartMonth     *int32  `json:"startMonth"`
	StartDay       *int32  `json:"startDay"`
	Place          string  `json:"place"`
	Country        string  `json:"country"`
	CountryCode    *string `json:"countryCode"`
	ApprovalStatus string  `json:"approvalStatus"`
	Approximate    bool    `json:"approximate"`
}

// apparitionDetail is the body of GET /api/apparitions/{slug}. Lat and Lon
// are null for a site that has not been geocoded yet.
type apparitionDetail struct {
	Slug                string   `json:"slug"`
	Title               string   `json:"title"`
	StartYear           int32    `json:"startYear"`
	EndYear             *int32   `json:"endYear"`
	DateText            *string  `json:"dateText"`
	Place               string   `json:"place"`
	Region              *string  `json:"region"`
	Country             string   `json:"country"`
	CountryCode         *string  `json:"countryCode"`
	Lat                 *float64 `json:"lat"`
	Lon                 *float64 `json:"lon"`
	Approximate         bool     `json:"approximate"`
	Visionaries         []string `json:"visionaries"`
	ApprovalStatus      string   `json:"approvalStatus"`
	ApprovalStatusLabel string   `json:"approvalStatusLabel"`
	ApprovalNote        *string  `json:"approvalNote"`
	Summary             *string  `json:"summary"`
	SourceURL           string   `json:"sourceUrl"`
}

func (s *server) handleListApparitions(w http.ResponseWriter, r *http.Request) {
	params, err := parseApparitionQuery(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	rows, err := s.store.ListApparitions(r.Context(), params)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("list apparitions: %w", err))
		return
	}

	// A non-nil slice, so an empty result encodes as [] rather than null.
	features := make([]feature, 0, len(rows))
	for _, row := range rows {
		features = append(features, toFeature(row))
	}
	writeJSON(w, http.StatusOK, contentTypeGeoJSON, featureCollection{
		Type:     "FeatureCollection",
		Features: features,
	})
}

func toFeature(row db.ListApparitionsRow) feature {
	startMonth, startDay := startMonthDay(row.DateText)
	return feature{
		Type: "Feature",
		ID:   row.Slug,
		Geometry: pointGeometry{
			Type:        "Point",
			Coordinates: [2]float64{row.Lon, row.Lat},
		},
		Properties: featureProperties{
			Slug:           row.Slug,
			Title:          row.Title,
			StartYear:      row.StartYear,
			EndYear:        row.EndYear,
			StartMonth:     startMonth,
			StartDay:       startDay,
			Place:          row.Place,
			Country:        row.Country,
			CountryCode:    row.CountryCode,
			ApprovalStatus: row.ApprovalStatus,
			Approximate:    row.Approximate,
		},
	}
}

func (s *server) handleGetApparition(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	row, err := s.store.GetApparitionBySlug(r.Context(), slug)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, fmt.Sprintf("apparition %q not found", slug))
		return
	}
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("get apparition %q: %w", slug, err))
		return
	}

	writeJSON(w, http.StatusOK, contentTypeJSON, toDetail(row))
}

func toDetail(row db.GetApparitionBySlugRow) apparitionDetail {
	visionaries := row.Visionaries
	if visionaries == nil {
		visionaries = []string{}
	}
	return apparitionDetail{
		Slug:                row.Slug,
		Title:               row.Title,
		StartYear:           row.StartYear,
		EndYear:             row.EndYear,
		DateText:            row.DateText,
		Place:               row.Place,
		Region:              row.Region,
		Country:             row.Country,
		CountryCode:         row.CountryCode,
		Lat:                 row.Lat,
		Lon:                 row.Lon,
		Approximate:         row.Approximate,
		Visionaries:         visionaries,
		ApprovalStatus:      row.ApprovalStatus,
		ApprovalStatusLabel: statusLabel(row.ApprovalStatus),
		ApprovalNote:        row.ApprovalNote,
		Summary:             row.Summary,
		SourceURL:           row.SourceUrl,
	}
}

// statusLabel returns the display label for a status value. The database
// CHECK constraint makes an unknown value impossible, but if one ever slips
// through it is shown as-is rather than as an empty string.
func statusLabel(value string) string {
	if label, ok := db.ApprovalStatusLabel(value); ok {
		return label
	}
	return value
}
