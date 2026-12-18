-- name: GetGeocodeCache :one
-- Returns the cached Nominatim result for a query. pgx.ErrNoRows means the
-- query was never looked up; a row with NULL lat/lon means it found nothing.
SELECT query, lat, lon, display_name, fetched_at
FROM geocode_cache
WHERE query = sqlc.arg(query);

-- name: PutGeocodeCache :exec
INSERT INTO geocode_cache (query, lat, lon, display_name)
VALUES (sqlc.arg(query), sqlc.narg(lat), sqlc.narg(lon), sqlc.narg(display_name))
ON CONFLICT (query) DO UPDATE SET
    lat          = EXCLUDED.lat,
    lon          = EXCLUDED.lon,
    display_name = EXCLUDED.display_name,
    fetched_at   = now();
