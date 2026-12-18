package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// filterOptions is the body of GET /api/filters. YearRange is null when no
// apparition has been geocoded yet.
type filterOptions struct {
	Countries []countryOption `json:"countries"`
	Statuses  []statusCount   `json:"statuses"`
	YearRange *yearRange      `json:"yearRange"`
}

type countryOption struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// statusCount is one approval status with its label and a count; it is used
// by both /api/filters and /api/stats.
type statusCount struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type yearRange struct {
	Min int32 `json:"min"`
	Max int32 `json:"max"`
}

// stats is the body of GET /api/stats.
type stats struct {
	Total     int64          `json:"total"`
	ByCentury []centuryCount `json:"byCentury"`
	ByStatus  []statusCount  `json:"byStatus"`
}

type centuryCount struct {
	Century int32 `json:"century"`
	Count   int64 `json:"count"`
}

// handleFilters lists the filter choices for the map. Like the map itself it
// counts only geocoded apparitions, and it lists only countries and statuses
// that have at least one, so every option yields results.
func (s *server) handleFilters(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	countryRows, err := s.store.ListFilterCountries(ctx)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("list filter countries: %w", err))
		return
	}
	statusRows, err := s.store.ListFilterStatuses(ctx)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("list filter statuses: %w", err))
		return
	}
	var years *yearRange
	switch row, err := s.store.GetYearRange(ctx); {
	case errors.Is(err, pgx.ErrNoRows):
		// Nothing geocoded yet: leave yearRange null.
	case err != nil:
		serverError(w, r, s.logger, fmt.Errorf("get year range: %w", err))
		return
	default:
		years = &yearRange{Min: row.MinYear, Max: row.MaxYear}
	}

	countries := make([]countryOption, 0, len(countryRows))
	for _, c := range countryRows {
		countries = append(countries, countryOption{Code: c.Code, Name: c.Name, Count: c.Count})
	}
	counts := make(map[string]int64, len(statusRows))
	for _, row := range statusRows {
		counts[row.Value] = row.Count
	}

	writeJSON(w, http.StatusOK, contentTypeJSON, filterOptions{
		Countries: countries,
		Statuses:  orderedStatusCounts(counts),
		YearRange: years,
	})
}

// handleStats summarises the whole dataset, geocoded or not.
func (s *server) handleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	total, err := s.store.CountApparitions(ctx)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("count apparitions: %w", err))
		return
	}
	centuryRows, err := s.store.StatsByCentury(ctx)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("stats by century: %w", err))
		return
	}
	statusRows, err := s.store.StatsByStatus(ctx)
	if err != nil {
		serverError(w, r, s.logger, fmt.Errorf("stats by status: %w", err))
		return
	}

	byCentury := make([]centuryCount, 0, len(centuryRows))
	for _, c := range centuryRows {
		byCentury = append(byCentury, centuryCount{Century: c.Century, Count: c.Count})
	}
	counts := make(map[string]int64, len(statusRows))
	for _, row := range statusRows {
		counts[row.Value] = row.Count
	}

	writeJSON(w, http.StatusOK, contentTypeJSON, stats{
		Total:     total,
		ByCentury: byCentury,
		ByStatus:  orderedStatusCounts(counts),
	})
}

// orderedStatusCounts labels the statuses present in counts and returns them
// in the contract's display order (db.ApprovalStatuses), so the UI never has
// to sort them. Statuses with no apparitions are left out.
func orderedStatusCounts(counts map[string]int64) []statusCount {
	out := make([]statusCount, 0, len(counts))
	for _, s := range db.ApprovalStatuses {
		if n, ok := counts[s.Value]; ok {
			out = append(out, statusCount{Value: s.Value, Label: s.Label, Count: n})
		}
	}
	return out
}
