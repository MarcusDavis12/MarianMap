// Package ingest loads parsed apparitions into the database and geocodes
// the ones without coordinates. It is the library behind cmd/ingest's load
// and geocode subcommands.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/geocode"
	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

// maxConsecutiveFailures stops geocoding when the service keeps failing
// (down, or blocking us), rather than hammering it row after row.
const maxConsecutiveFailures = 5

// LoadStats summarizes a Load.
type LoadStats struct {
	Inserted int
	Updated  int
	Geocode  GeocodeStats
}

// GeocodeStats summarizes a GeocodeMissing run.
type GeocodeStats struct {
	Located  int // coordinates stored
	Coarse   int // of Located, only the region or country could be found
	NotFound int // no query matched; the row stays without a location
	Failed   int // a lookup errored; retried on the next run
}

// Load upserts every apparition in one transaction, then, if g is not nil,
// geocodes the rows that still lack coordinates. The database must already
// be migrated. Load is idempotent: running it again with the same input
// updates the same rows (matched by slug) and keeps their locations.
func Load(ctx context.Context, pool *pgxpool.Pool, apps []scrape.Apparition, g *geocode.Geocoder, logger *slog.Logger) (LoadStats, error) {
	var stats LoadStats
	q := db.New(pool)

	located, err := q.ListLocatedGeocodeQueries(ctx)
	if err != nil {
		return stats, fmt.Errorf("ingest: list located apparitions: %w", err)
	}
	stored := make(map[string]*string, len(located))
	for _, r := range located {
		stored[r.Slug] = r.GeocodeQuery
	}

	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		qtx := q.WithTx(tx)
		for _, a := range apps {
			row, err := qtx.UpsertApparition(ctx, UpsertParams(a, stored))
			if err != nil {
				return fmt.Errorf("ingest: upsert %s: %w", a.Slug, err)
			}
			if row.Inserted {
				stats.Inserted++
			} else {
				stats.Updated++
			}
		}
		return nil
	})
	if err != nil {
		return stats, err
	}
	logger.Info("apparitions upserted", "inserted", stats.Inserted, "updated", stats.Updated)

	if g != nil {
		stats.Geocode, err = GeocodeMissing(ctx, q, g, logger)
	}
	return stats, err
}

// UpsertParams converts an apparition to upsert parameters. stored maps the
// slugs of rows that already have a location to their geocode_query.
//
// The geocode query decides whether the upsert keeps a stored location (see
// UpsertApparition): it is kept when the stored query is still one of the
// queries this record would be geocoded with, or is NULL (coordinates set by
// hand or by the seed data). Otherwise the record's most precise query is
// sent, which clears a stale location so it is geocoded again.
func UpsertParams(a scrape.Apparition, stored map[string]*string) db.UpsertApparitionParams {
	p := db.UpsertApparitionParams{
		Slug:           a.Slug,
		Title:          a.Title,
		StartYear:      int32(a.StartYear),
		DateText:       optional(a.DateText),
		Place:          a.Place,
		Region:         optional(a.Region),
		Country:        a.Country,
		CountryCode:    optional(a.CountryCode),
		Visionaries:    a.Visionaries,
		ApprovalStatus: a.ApprovalStatus,
		ApprovalNote:   optional(a.ApprovalNote),
		SourceUrl:      a.SourceURL,
		// Summary stays nil: summaries are written for the project, never
		// copied from the source, and a nil summary keeps a stored one.
	}
	if a.EndYear != nil {
		end := int32(*a.EndYear)
		p.EndYear = &end
	}
	if p.Visionaries == nil {
		p.Visionaries = []string{}
	}

	queries := geocode.Queries(locationOf(a.Place, a.Region, a.Country, a.CountryCode))
	if prev, ok := stored[a.Slug]; ok && (prev == nil || slices.Contains(queries, *prev)) {
		p.GeocodeQuery = prev
	} else if len(queries) > 0 {
		p.GeocodeQuery = &queries[0]
	}
	return p
}

// GeocodeMissing geocodes every apparition without coordinates and stores
// the result with the query that produced it. Rows that cannot be found are
// left without a location; their misses are cached, so rerunning costs no
// further requests until the data changes.
func GeocodeMissing(ctx context.Context, q *db.Queries, g *geocode.Geocoder, logger *slog.Logger) (GeocodeStats, error) {
	var stats GeocodeStats
	rows, err := q.ListUngeocoded(ctx)
	if err != nil {
		return stats, fmt.Errorf("ingest: list ungeocoded: %w", err)
	}
	logger.Info("geocoding", "apparitions", len(rows))

	consecutive := 0
	for _, r := range rows {
		loc := locationOf(r.Place, deref(r.Region), r.Country, deref(r.CountryCode))
		res, err := g.Geocode(ctx, loc)
		if err != nil {
			if ctx.Err() != nil {
				return stats, ctx.Err()
			}
			stats.Failed++
			consecutive++
			logger.Warn("geocode failed", "slug", r.Slug, "err", err)
			if consecutive >= maxConsecutiveFailures {
				return stats, fmt.Errorf("ingest: %d geocoding failures in a row, giving up: %w", consecutive, err)
			}
			continue
		}
		consecutive = 0
		if !res.Found {
			stats.NotFound++
			logger.Warn("location not found", "slug", r.Slug, "query", res.Query)
			continue
		}
		query := res.Query
		if err := q.SetLocation(ctx, db.SetLocationParams{ID: r.ID, Lon: res.Lon, Lat: res.Lat, GeocodeQuery: &query}); err != nil {
			return stats, fmt.Errorf("ingest: set location of %s: %w", r.Slug, err)
		}
		stats.Located++
		if geocode.IsCoarse(query, loc) {
			stats.Coarse++
			logger.Info("only the region or country was found; location is approximate", "slug", r.Slug, "query", query)
		}
	}
	logger.Info("geocoding done", "located", stats.Located, "coarse", stats.Coarse,
		"not_found", stats.NotFound, "failed", stats.Failed)
	if stats.Failed > 0 {
		return stats, errors.New("ingest: some lookups failed; rerun `ingest geocode` later")
	}
	return stats, nil
}

func locationOf(place, region, country, code string) geocode.Location {
	return geocode.Location{Place: place, Region: region, Country: country, CountryCode: code}
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
