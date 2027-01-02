-- name: UpsertApparition :one
-- Inserts an apparition or updates the existing row with the same slug.
-- A NULL lon/lat keeps any location already stored, unless the geocode query
-- changed (the old point would then be stale, so it is cleared). A NULL
-- summary never overwrites one written by hand.
INSERT INTO apparitions (
    slug, title, start_year, end_year, date_text, place, region, country,
    country_code, location, geocode_query, visionaries, approval_status,
    approval_note, summary, source_url
) VALUES (
    sqlc.arg(slug), sqlc.arg(title), sqlc.arg(start_year), sqlc.narg(end_year),
    sqlc.narg(date_text), sqlc.arg(place), sqlc.narg(region), sqlc.arg(country),
    sqlc.narg(country_code),
    CASE
        WHEN sqlc.narg(lon)::float8 IS NULL OR sqlc.narg(lat)::float8 IS NULL THEN NULL
        ELSE ST_SetSRID(ST_MakePoint(sqlc.narg(lon)::float8, sqlc.narg(lat)::float8), 4326)::geography
    END,
    sqlc.narg(geocode_query), sqlc.arg(visionaries)::text[], sqlc.arg(approval_status),
    sqlc.narg(approval_note), sqlc.narg(summary), sqlc.arg(source_url)
)
ON CONFLICT (slug) DO UPDATE SET
    title           = EXCLUDED.title,
    start_year      = EXCLUDED.start_year,
    end_year        = EXCLUDED.end_year,
    date_text       = EXCLUDED.date_text,
    place           = EXCLUDED.place,
    region          = EXCLUDED.region,
    country         = EXCLUDED.country,
    country_code    = EXCLUDED.country_code,
    location        = CASE
                          WHEN EXCLUDED.location IS NOT NULL THEN EXCLUDED.location
                          WHEN EXCLUDED.geocode_query IS NOT DISTINCT FROM apparitions.geocode_query THEN apparitions.location
                          ELSE NULL
                      END,
    geocode_query   = EXCLUDED.geocode_query,
    visionaries     = EXCLUDED.visionaries,
    approval_status = EXCLUDED.approval_status,
    approval_note   = EXCLUDED.approval_note,
    summary         = coalesce(EXCLUDED.summary, apparitions.summary),
    source_url      = EXCLUDED.source_url
RETURNING id, (xmax = 0)::bool AS inserted;

-- name: GetApparitionBySlug :one
-- Returns one apparition. lon/lat (generated from location) are NULL until
-- the row is geocoded. approximate marks a point found only by region or
-- country (the same rule as geocode.IsCoarse).
SELECT
    id, slug, title, start_year, end_year, date_text, place, region, country,
    country_code, lon, lat, geocode_query, visionaries, approval_status,
    approval_note, summary, source_url, created_at, updated_at,
    coalesce(geocode_query IN (country, region || ', ' || country), false)::bool AS approximate
FROM apparitions
WHERE slug = sqlc.arg(slug);

-- name: ListApparitions :many
-- Returns the geocoded apparitions matching every filter that is set. Each
-- filter is optional: pass NULL to skip it.
--   bbox:       min_lon, min_lat, max_lon, max_lat (all four or none)
--   year_from / year_to: overlap with [start_year, coalesce(end_year, start_year)]
--   countries:  ISO 3166-1 alpha-2 codes, upper case
--   statuses:   normalized approval_status values
--   q:          case-insensitive substring of title, place, region or country
SELECT
    slug, title, start_year, end_year, date_text, place, country, country_code, approval_status,
    lon::float8 AS lon,
    lat::float8 AS lat,
    coalesce(geocode_query IN (country, region || ', ' || country), false)::bool AS approximate
FROM apparitions
WHERE location IS NOT NULL
  AND (
      sqlc.narg(min_lon)::float8 IS NULL
      OR location::geometry && ST_MakeEnvelope(
          sqlc.narg(min_lon)::float8, sqlc.narg(min_lat)::float8,
          sqlc.narg(max_lon)::float8, sqlc.narg(max_lat)::float8, 4326)
  )
  AND (sqlc.narg(year_from)::int IS NULL OR coalesce(end_year, start_year) >= sqlc.narg(year_from)::int)
  AND (sqlc.narg(year_to)::int IS NULL OR start_year <= sqlc.narg(year_to)::int)
  AND (sqlc.narg(countries)::text[] IS NULL OR country_code::text = ANY (sqlc.narg(countries)::text[]))
  AND (sqlc.narg(statuses)::text[] IS NULL OR approval_status = ANY (sqlc.narg(statuses)::text[]))
  AND (
      sqlc.narg(q)::text IS NULL
      OR lower(title || ' ' || place || ' ' || coalesce(region, '') || ' ' || country)
         LIKE '%' || replace(replace(replace(lower(sqlc.narg(q)::text), '\', '\\'), '%', '\%'), '_', '\_') || '%'
  )
ORDER BY start_year, title;

-- name: CountApparitions :one
SELECT count(*) FROM apparitions;

-- name: ListUngeocoded :many
-- Returns apparitions that still need coordinates, oldest first.
SELECT id, slug, place, region, country, country_code, geocode_query
FROM apparitions
WHERE location IS NULL
ORDER BY start_year, slug;

-- name: SetLocation :exec
-- Stores geocoded coordinates (WGS 84) for one apparition.
UPDATE apparitions
SET location      = ST_SetSRID(ST_MakePoint(sqlc.arg(lon)::float8, sqlc.arg(lat)::float8), 4326)::geography,
    geocode_query = sqlc.narg(geocode_query)
WHERE id = sqlc.arg(id);

-- name: ListLocatedGeocodeQueries :many
-- Returns the geocode_query of every apparition that has a location, so the
-- ingest loader can tell whether a stored point still matches the record
-- (a NULL query means the point was set by hand or by the seed data).
SELECT slug, geocode_query
FROM apparitions
WHERE location IS NOT NULL;
