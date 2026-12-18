-- +goose Up
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
-- Extensions are left in place: other database objects may depend on them,
-- and dropping postgis from a shared database is rarely what anyone wants.
SELECT 1;
