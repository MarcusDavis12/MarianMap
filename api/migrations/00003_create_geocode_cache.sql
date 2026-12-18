-- +goose Up
-- Caches Nominatim lookups so the ingest never repeats a query. A row with
-- NULL lat/lon records a lookup that returned no result (a negative cache).
CREATE TABLE geocode_cache (
    query        text             PRIMARY KEY,
    lat          double precision,
    lon          double precision,
    display_name text,
    fetched_at   timestamptz      NOT NULL DEFAULT now(),

    CONSTRAINT geocode_cache_coords_check CHECK ((lat IS NULL) = (lon IS NULL))
);

-- +goose Down
DROP TABLE geocode_cache;
