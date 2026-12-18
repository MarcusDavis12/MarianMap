-- +goose Up
CREATE TABLE apparitions (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            text        NOT NULL UNIQUE,
    title           text        NOT NULL,
    start_year      int         NOT NULL,
    end_year        int,
    date_text       text,
    place           text        NOT NULL,
    region          text,
    country         text        NOT NULL,
    country_code    char(2),
    location        geography(Point, 4326),
    -- Derived from location so queries can read plain coordinates.
    lon             double precision GENERATED ALWAYS AS (ST_X(location::geometry)) STORED,
    lat             double precision GENERATED ALWAYS AS (ST_Y(location::geometry)) STORED,
    geocode_query   text,
    visionaries     text[]      NOT NULL DEFAULT '{}',
    approval_status text        NOT NULL,
    approval_note   text,
    summary         text,
    source_url      text        NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT apparitions_approval_status_check CHECK (approval_status IN (
        'vatican', 'bishop', 'faith_expression', 'coptic',
        'traditional', 'negative', 'no_decision'
    )),
    CONSTRAINT apparitions_year_range_check CHECK (end_year IS NULL OR end_year >= start_year)
);

CREATE INDEX apparitions_location_idx        ON apparitions USING gist (location);
-- The bbox filter compares in planar lon/lat (matching the map viewport), so
-- it needs a geometry index alongside the geography one.
CREATE INDEX apparitions_location_geom_idx   ON apparitions USING gist ((location::geometry));
CREATE INDEX apparitions_start_year_idx      ON apparitions (start_year);
CREATE INDEX apparitions_country_code_idx    ON apparitions (country_code);
CREATE INDEX apparitions_approval_status_idx ON apparitions (approval_status);

-- Trigram index backing the case-insensitive `q` search across the text columns.
CREATE INDEX apparitions_search_trgm_idx ON apparitions USING gin (
    (lower(title || ' ' || place || ' ' || coalesce(region, '') || ' ' || country)) gin_trgm_ops
);

-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER apparitions_set_updated_at
    BEFORE UPDATE ON apparitions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE apparitions;
DROP FUNCTION set_updated_at();
