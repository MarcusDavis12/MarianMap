package api

import (
	"context"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// Store is the subset of the sqlc-generated queries the handlers need.
// *db.Queries satisfies it; tests substitute a fake.
type Store interface {
	GetApparitionBySlug(ctx context.Context, slug string) (db.GetApparitionBySlugRow, error)
	ListApparitions(ctx context.Context, arg db.ListApparitionsParams) ([]db.ListApparitionsRow, error)
	ListFilterCountries(ctx context.Context) ([]db.ListFilterCountriesRow, error)
	ListFilterStatuses(ctx context.Context) ([]db.ListFilterStatusesRow, error)
	GetYearRange(ctx context.Context) (db.GetYearRangeRow, error)
	CountApparitions(ctx context.Context) (int64, error)
	StatsByCentury(ctx context.Context) ([]db.StatsByCenturyRow, error)
	StatsByStatus(ctx context.Context) ([]db.StatsByStatusRow, error)
}

// Compile-time check that the generated queries implement Store.
var _ Store = (*db.Queries)(nil)
