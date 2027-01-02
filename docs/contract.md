# MarianMap data & API contract

This is the shared contract between the database, the ingest CLI, the REST API and the web app.
Change it deliberately, and update every layer when you do.

## Approval status (normalized)

| value              | label                              |
| ------------------ | ---------------------------------- |
| `vatican`          | Vatican approved                   |
| `bishop`           | Approved by local bishop           |
| `faith_expression` | Approved for faith expression      |
| `coptic`           | Approved by Coptic Orthodox Church |
| `traditional`      | Traditionally recognized           |
| `negative`         | Negative decision                  |
| `no_decision`      | No decision / unknown              |

## `apparitions` table (PostGIS)

| column           | type                          | notes |
| ---------------- | ----------------------------- | ----- |
| `id`             | bigint identity PK            | |
| `slug`           | text unique not null          | url-safe, stable, e.g. `lourdes-1858` |
| `title`          | text not null                 | e.g. "Our Lady of Lourdes" |
| `start_year`     | int not null                  | |
| `end_year`       | int null                      | null = single year / unknown |
| `date_text`      | text null                     | raw date string as found in source |
| `place`          | text not null                 | locality as written in source |
| `region`         | text null                     | |
| `country`        | text not null                 | English country name |
| `country_code`   | char(2) null                  | ISO 3166-1 alpha-2 |
| `location`       | geography(Point,4326) null    | null until geocoded |
| `lon` / `lat`    | double precision, generated   | `ST_X`/`ST_Y` of `location`; read-only, null until geocoded |
| `geocode_query`  | text null                     | Nominatim query that produced `location` (a bare country, or "region, country", marks an approximate point); null with a location = set by hand or by the seed |
| `visionaries`    | text[] not null default '{}'  | |
| `approval_status`| text not null, CHECK in list  | values above |
| `approval_note`  | text null                     | raw status text from source |
| `summary`        | text null                     | intentionally left empty for now |
| `source_url`     | text not null                 | link back to MiracleHunter page |
| `created_at` / `updated_at` | timestamptz not null default now() | |

Ingest upserts on `slug`. A null `lon`/`lat` in an upsert keeps the stored location unless `geocode_query` changed; a null `summary` keeps the stored summary. The ingest loader sends back the stored `geocode_query` while it is still one of the record's fallback queries (or null), so reloading never discards a valid or hand-set location.

A separate `geocode_cache(query text PK, lat, lon, display_name, fetched_at)` table caches Nominatim results. `lat`/`lon`/`display_name` are nullable: a row with null coordinates records a lookup that found nothing, so it is not repeated.

The schema lives in `api/migrations/` and the queries in `api/internal/db/queries/`.

## REST API

All responses are JSON, `Content-Type: application/json; charset=utf-8` (GeoJSON uses `application/geo+json`).
Errors: `{"error": "message"}` with a 4xx/5xx status. CORS allows `CORS_ORIGIN`.
The API is read-only: every endpoint is `GET` (and `HEAD`); other methods get `405`.

### `GET /api/apparitions`

Query params (all optional, combinable):
- `bbox=minLon,minLat,maxLon,maxLat`
- `from=<year>` / `to=<year>` — overlap match on [start_year, coalesce(end_year,start_year)]
- `country=<ISO2>` — repeatable (`country=FR&country=PT`)
- `status=<value>` — repeatable
- `q=<text>` — case-insensitive match on title, place, region, country

Validation: a malformed value gets `400`. `bbox` needs four numbers with longitudes in [-180, 180], latitudes in [-90, 90] and min ≤ max (boxes crossing the antimeridian are not supported). `from`/`to` are whole years in [1, 9999] with `from` ≤ `to`. `country` is a two-letter code, case-insensitive. `status` must be one of the values above. `q` is trimmed and at most 100 characters; a blank `q` is ignored. Single-valued parameters (`bbox`, `from`, `to`, `q`) may appear once. Unknown parameters are ignored.

Only rows with a non-null `location` are returned, ordered by `startYear` then `title`. `features` is always an array (`[]` when nothing matches). `approximate` is true when only the region or country could be geocoded, so the point does not mark the actual place. `startMonth` (1–12) and `startDay` are read from `date_text`; each is null when the source does not give it, and `startDay` is never set without `startMonth`. Response: a GeoJSON FeatureCollection.

```json
{
  "type": "FeatureCollection",
  "features": [
    {
      "type": "Feature",
      "id": "lourdes-1858",
      "geometry": { "type": "Point", "coordinates": [-0.0458, 43.0947] },
      "properties": {
        "slug": "lourdes-1858",
        "title": "Our Lady of Lourdes",
        "startYear": 1858,
        "endYear": null,
        "startMonth": 2,
        "startDay": 11,
        "place": "Lourdes",
        "country": "France",
        "countryCode": "FR",
        "approvalStatus": "vatican",
        "approximate": false
      }
    }
  ]
}
```

### `GET /api/apparitions/{slug}`

404 if not found. Unlike the list, this returns sites that are not geocoded yet, with `lat` and `lon` null.

```json
{
  "slug": "lourdes-1858",
  "title": "Our Lady of Lourdes",
  "startYear": 1858,
  "endYear": null,
  "dateText": "February 11 - July 16, 1858",
  "place": "Lourdes",
  "region": "Hautes-Pyrénées",
  "country": "France",
  "countryCode": "FR",
  "lat": 43.0947,
  "lon": -0.0458,
  "approximate": false,
  "visionaries": ["Bernadette Soubirous"],
  "approvalStatus": "vatican",
  "approvalStatusLabel": "Vatican approved",
  "approvalNote": "Approved 1862",
  "summary": null,
  "sourceUrl": "https://miraclehunter.com/marian_apparitions/approved_apparitions/lourdes/index.html"
}
```

### `GET /api/filters`

```json
{
  "countries": [{ "code": "FR", "name": "France", "count": 12 }],
  "statuses": [{ "value": "vatican", "label": "Vatican approved", "count": 16 }],
  "yearRange": { "min": 1531, "max": 2024 }
}
```

Like the map, filters count only geocoded rows. `countries` (sorted by name) and `statuses` list only values with at least one site, so every option yields results; `statuses` are in the display order of the table above. `yearRange` is `null` when no row is geocoded.

### `GET /api/stats`

```json
{
  "total": 300,
  "byCentury": [{ "century": 16, "count": 10 }],
  "byStatus": [{ "value": "vatican", "label": "Vatican approved", "count": 16 }]
}
```

`century` = `floor(start_year / 100) + 1`, so the 13th century is 1200–1299, matching how the source groups its lists (an undated site takes the years of the list it is on). Stats cover every row, geocoded or not. `byCentury` is in ascending century order and `byStatus` in the display order above; both omit zero counts.

### `GET /healthz`

`{"status":"ok","database":"ok"}`. If the database does not answer a ping: `503` with `{"status":"unavailable","database":"unreachable"}`.
