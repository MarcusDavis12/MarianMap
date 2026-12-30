-- name: ListFilterCountries :many
-- Countries with at least one geocoded apparition, for GET /api/filters.
-- Filter options count only geocoded rows, since only those reach the map.
SELECT country_code::text AS code, min(country)::text AS name, count(*) AS count
FROM apparitions
WHERE location IS NOT NULL AND country_code IS NOT NULL
GROUP BY country_code
ORDER BY name;

-- name: ListFilterStatuses :many
-- Approval statuses with at least one geocoded apparition, for GET /api/filters.
SELECT approval_status AS value, count(*) AS count
FROM apparitions
WHERE location IS NOT NULL
GROUP BY approval_status
ORDER BY approval_status;

-- name: GetYearRange :one
-- Returns the span of years covered by geocoded apparitions. With no geocoded
-- rows the HAVING clause yields no row, so the call returns pgx.ErrNoRows.
SELECT
    min(start_year)::int AS min_year,
    max(coalesce(end_year, start_year))::int AS max_year
FROM apparitions
WHERE location IS NOT NULL
HAVING count(*) > 0;

-- name: StatsByCentury :many
-- Counts every apparition (geocoded or not) by century, for GET /api/stats.
-- The 13th century is 1200-1299, not 1201-1300: the source groups its lists
-- that way, and an undated site takes the years of the list it is on.
SELECT (start_year / 100 + 1)::int AS century, count(*) AS count
FROM apparitions
GROUP BY century
ORDER BY century;

-- name: StatsByStatus :many
-- Counts every apparition (geocoded or not) by approval status, for GET /api/stats.
SELECT approval_status AS value, count(*) AS count
FROM apparitions
GROUP BY approval_status
ORDER BY count DESC, approval_status;
