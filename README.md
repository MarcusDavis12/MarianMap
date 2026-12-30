# MarianMap

An interactive world map of Marian apparition sites. Pan and zoom across nearly two thousand years of reported apparitions of the Virgin Mary, filter them by era, country and Church approval status, and open any site to read its history.

> **Status:** in development as a software engineering capstone project. Sections marked *(planned)* describe the intended setup and will be updated as the code lands.

## Inspiration

MarianMap was inspired by National Geographic's static map of 500 years of Marian apparitions. This project turns that idea into an explorable web application: a live, searchable map backed by a structured dataset.

## Features

**MVP**

- Every apparition in the dataset plotted on a clustered world map
- Filters for century or year range, country, and approval status
- A detail panel for each site: title, date, location, visionaries, approval status, and a link back to the source
- Search by site name or place
- A timeline of apparitions over the centuries, with a year range slider and playback
- Shareable URLs for a filtered view or a single site
- A statistics view of the filtered sites by century, approval status and country

**Stretch goals**

- An admin page for correcting coordinates and data by hand

## Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | React, TypeScript, Vite |
| Map | MapLibre GL JS (via react-map-gl) with OpenStreetMap-based tiles |
| Data fetching | TanStack Query |
| Backend | Go (`net/http`), JSON / GeoJSON REST API |
| Database | PostgreSQL + PostGIS, accessed with pgx |
| Queries and migrations | sqlc, goose |
| Ingestion | Go CLI using goquery |
| Geocoding | Nominatim (OpenStreetMap), cached |
| Testing | Go `testing` + testcontainers-go, Vitest + React Testing Library, Playwright |
| CI | GitHub Actions |

## Architecture

```
Miracle Hunter pages ──> Ingest CLI (Go) ──upsert──> PostgreSQL + PostGIS
                              ^                              ^
                          Nominatim                         SQL
                       (place -> lat/lon)                    |
                                                       Go REST API
                                                             ^
                                                         HTTP JSON
                                                             |
                                                  React app (MapLibre)
```

The dataset is built offline by the ingestion CLI. The live app reads only its own database and never calls the source site at runtime.

## Project structure

Directories marked *(planned)* do not exist yet.

```
marianmap/
  api/
    cmd/server/        # HTTP API entrypoint
    cmd/seed/          # migrate and load the built-in seed data
    cmd/ingest/        # scraper and loader CLI: fetch, load, geocode
    internal/db/       # pgx connection, migration runner, sqlc-generated queries
      queries/         # SQL source for sqlc
      seed/            # seed apparitions (embedded JSON) and loader
    internal/scrape/   # list-page parsers and normalizers (mapping.go = column mapping)
      testdata/        # synthetic HTML fixtures
    internal/fetch/    # polite page fetcher (robots.txt, rate limit, cache)
    internal/geocode/  # cached Nominatim client
    internal/ingest/   # loader: upsert parsed apparitions, geocode missing ones
    internal/ratelimit/ # request spacing shared by fetch and geocode
    internal/api/      # handlers and middleware
    migrations/        # goose SQL migrations, embedded into the binaries
    sqlc.yaml
    Makefile
  web/                 # Vite + React + TypeScript app
  docs/contract.md     # shared data and API contract
  data/raw/            # cached source HTML (gitignored)
  docker-compose.yml
  .github/workflows/
```

## Getting started

### Prerequisites

- Go 1.27 or later
- Node.js 20 or later and npm
- Docker and Docker Compose

### 1. Start the database

```bash
docker compose up -d db
```

This runs PostgreSQL with PostGIS on `localhost:5432`.

### 2. Configure the environment

```bash
cp .env.example .env
```

| Variable | Purpose | Example |
| --- | --- | --- |
| `DATABASE_URL` | Postgres connection string | `postgres://marianmap:marianmap@localhost:5432/marianmap?sslmode=disable` |
| `PORT` | API port | `8080` |
| `CORS_ORIGIN` | Frontend origin(s) allowed to call the API; comma-separated, `*` for any | `http://localhost:5173` |
| `VITE_API_URL` | API base URL used by the frontend | `http://localhost:8080` |
| `VITE_USE_MOCKS` | Serve bundled demo data instead of calling the API | `true` |

### 3. Run migrations

Migrations are embedded in the Go binaries and applied by `go run ./cmd/seed` (below), so this step is optional. To run them by hand with the goose CLI (`go install github.com/pressly/goose/v3/cmd/goose@latest`):

```bash
cd api
make migrate        # or: goose -dir migrations postgres "$DATABASE_URL" up
```

### 4. Load the data

For a quick start, load the built-in seed of 19 well-known sites (this also applies migrations and is safe to rerun):

```bash
go run ./cmd/seed   # or: make seed
```

The full dataset comes from the ingest CLI (see [Ingesting the dataset](#ingesting-the-dataset)):

```bash
go run ./cmd/ingest fetch    # download and cache source pages to data/raw/  (make fetch)
go run ./cmd/ingest load     # parse, normalize, upsert into Postgres, geocode (make load)
```

Fetching is rate limited and only needs to run once; `load` can be rerun safely from the cached HTML.

The first full `load` geocodes about 1,300 places at one request per second, so it takes a while; if it is interrupted, `ingest geocode` resumes from the cached lookups.

### Backing up the database

A backup saves geocoding everything again. `*.dump` files are gitignored. From the repository root:

```bash
mkdir -p data/backups
docker exec marianmap-db pg_dump -U marianmap -d marianmap -Fc > data/backups/marianmap.dump
# restore, replacing the current contents:
docker exec -i marianmap-db pg_restore -U marianmap -d marianmap --clean --if-exists < data/backups/marianmap.dump
```

### Regenerating database code

Queries live in `api/internal/db/queries/*.sql`. After changing them or the migrations, regenerate the Go code with [sqlc](https://sqlc.dev) (`go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`) and commit the result; CI fails if it is stale.

```bash
cd api
make generate       # or: go generate ./...
```

### 5. Run the API

```bash
cd api
go run ./cmd/server   # or: make run
```

The server needs `DATABASE_URL` (it exits with an error if it is missing), applies any pending migrations on startup and listens on `PORT` (default `8080`). `CORS_ORIGIN` defaults to `http://localhost:5173`, the Vite dev server. Check it with `curl localhost:8080/healthz`, which also pings the database. Stop it with Ctrl-C; it shuts down gracefully.

### 6. Run the frontend

```bash
cd web
npm install
npm run dev
```

Open http://localhost:5173. The app calls the API at `VITE_API_URL` (default `http://localhost:8080`); copy `web/.env.example` to `web/.env.local` to change it.

#### Demo mode without the backend

Set `VITE_USE_MOCKS=true` to serve a small set of bundled fixture sites (Guadalupe, Lourdes, Knock, Fátima, Akita and a few others) instead of calling the API:

```bash
cd web
VITE_USE_MOCKS=true npm run dev
```

The header shows a "Demo data" badge in this mode. Fixtures are tree-shaken out of normal builds.

#### Frontend layout

```
web/src/
  api/           # typed API client, TanStack Query hooks, contract types
    mock/        # fixture data and in-memory client for VITE_USE_MOCKS
  components/    # MapView, FilterPanel, DetailPanel, ResultsList, MapLegend, ...
  filters/       # filter state and its mapping to API query params
  hooks/         # small shared hooks (debouncing)
  stats/         # counts behind the statistics view
  timeline/      # the timeline's year scale and playback
  url/           # keeps the address in step with what is on screen
```

#### Shareable URLs

The address always describes what is on screen, using the API's parameter names. Values that make no sense are ignored.

| Parameter | Meaning | Example |
| --- | --- | --- |
| `q` | Search text | `q=lourdes` |
| `from`, `to` | Years | `from=1800&to=1899` |
| `country` | Two-letter code, repeatable | `country=FR&country=PT` |
| `status` | Approval status, repeatable | `status=vatican` |
| `site` | The open site | `site=lourdes-1858` |
| `view` | `stats` for the statistics view | `view=stats` |

Opening a site or switching view adds a history entry, so Back works; filter changes update the current one. All parameters sit on `/`, so a static host needs no rewrite rules.

## API

The full request and response shapes are in [docs/contract.md](docs/contract.md). All endpoints are `GET`; responses are JSON, and errors are `{"error": "message"}`.

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/apparitions` | GeoJSON FeatureCollection of geocoded apparitions. Filters: `bbox`, `from`, `to`, `country`, `status`, `q` |
| GET | `/api/apparitions/{slug}` | Details for one apparition; `404` if unknown |
| GET | `/api/stats` | Total and counts by century and approval status |
| GET | `/api/filters` | Countries and approval statuses with counts, and the year range |
| GET | `/healthz` | Health check, including a database ping (`503` if the database is down) |

```bash
curl 'localhost:8080/api/apparitions?country=FR&status=vatican&from=1800&to=1900'
curl 'localhost:8080/api/apparitions?bbox=-11,50,2,56&q=knock'
curl localhost:8080/api/apparitions/lourdes-1858
```

Query parameters are validated strictly: a malformed `bbox`, a non-numeric or reversed year range, an unknown `status`, a `country` that is not a two-letter code, or a `q` over 100 characters gets a `400` with a message naming the problem. Country codes are case-insensitive and `q` is trimmed.

The handlers live in `api/internal/api` and depend on a small `Store` interface over the sqlc queries, so they are unit tested with a fake; integration tests run the real router against PostGIS.

## Ingesting the dataset

The ingest CLI (`api/cmd/ingest`) builds the dataset in three steps. Run it from `api/`; `load` and `geocode` read `DATABASE_URL` and apply migrations first.

| Command | What it does |
| --- | --- |
| `ingest fetch` | Downloads the list pages in `scrape.Sources` (plus any extra paths given as arguments) into `data/raw/`, mirroring the site's paths. |
| `ingest load` | Parses every cached page, normalizes and de-duplicates the rows, upserts them by slug in one transaction, then geocodes rows without coordinates. |
| `ingest geocode` | Geocodes only the rows that still have no coordinates. |

Useful flags (`ingest <command> -h` lists them all):

- `fetch -refresh` downloads pages again even if cached; `-delay` (default and minimum against the real site: 2s) spaces requests; `-retries` (default 3) retries 429/5xx/network errors with exponential backoff, honouring `Retry-After`.
- `load -dry-run` prints the parsed apparitions as JSON and never touches the database; `load -no-geocode` skips geocoding.
- `-base-url` / `INGEST_BASE_URL`, `-cache-dir` / `INGEST_CACHE_DIR` and `-nominatim-url` / `NOMINATIM_URL` point the CLI elsewhere (tests use local fake servers).

**Politeness.** The fetcher reads `robots.txt` before downloading anything and skips disallowed paths (a robots.txt that errors means nothing is fetched); a longer `Crawl-delay` overrides `-delay`. It sends a descriptive User-Agent (`marianmap-ingest/1.0 …`) with no personal details, and a page already in `data/raw/` is never downloaded again unless `-refresh` is given. Pages are written atomically, so an interrupted run never leaves a half-written page behind.

**Normalization** (`api/internal/scrape`):

- *Dates* → `start_year`/`end_year`: `"1858"`, `"c. 1600"`, `"May 13 - Oct 13, 1917"` (days are ignored), `"1932-33"`, `"1981-present"` (ends at the current year), `"AD 40"`, `"17th century"`, `"1950s"`. The raw text is kept as `date_text`. BC dates are rejected. Entries without a date on a list that covers one century get that century as their range; other undated rows are skipped.
- *Approval status* → the contract's values. The site's own approval lists decide what counts as approved. Elsewhere the status text is read by the rules in `status.go`, which err towards "no decision": mentioning a bishop or an imprimatur is not approval, and "not established as supernatural" (undecided) is kept apart from "established as not supernatural" (negative). Lists before 1900 give no status, so those entries are "no decision / unknown" unless an approval list has them. The raw text, shortened if long, is stored as `approval_note`.
- *Countries* → current English name and ISO code from a static table in `country.go`. Historical names map to the present-day country that holds most sites (Yugoslavia → Serbia, USSR → Russia, Holland → Netherlands, Zaire → DR Congo), with per-place overrides for sites now elsewhere (Medjugorje → Bosnia and Herzegovina). England, Scotland and Wales become the United Kingdom with the nation kept as the region. Unknown names are kept without a code and reported as warnings; add them to the table.
- *Visionaries* are split on commas, semicolons, `&`, line breaks and "and".
- *Slugs* are `place-startyear`, ASCII-folded (`fatima-1917`), matching the seed slugs, so ingest updates the seed rows and keeps their hand-set coordinates. Loading into a seeded database is fine. Collisions get the country code, then a counter; slugs depend only on the set of records, not the order pages are read.
- The same apparition on several lists (same place, country and start year, or the same apparition page, or the same named visionary on an approval list) is merged. Two apparitions at one place in one year on the *same* list stay separate if their visionaries differ. Merging keeps the most specific status (Vatican > bishop > faith expression > Coptic > traditional > negative > no decision), the apparition's own page as `source_url`, and the approval list's visionaries or else the union.
- `summary` is always left empty: descriptive text is never copied from the source.

**Geocoding** (`api/internal/geocode`) uses Nominatim at most once per second with a generic User-Agent and the `countrycodes` filter when the country is known. Queries fall back from `"place, region, country"` to `"place, country"`, `"region, country"` and `"country"`; compound names ("Raheny / Dublin", "Robinsonville now Champion") are tried one name at a time. Shops, offices and similar listings are ignored, and `corrections.go` holds reviewed queries for misspelled names and namesakes; add to it when a site lands in the wrong place, then rerun `ingest load`. The query that matched is stored in `geocode_query`. A point found only by region or country is approximate: the API marks it `approximate`, and the map fades and labels it. Every lookup, including misses, is cached in `geocode_cache`, so reruns send no repeated requests. A reload keeps a stored location while its `geocode_query` still matches the record, and always keeps coordinates whose `geocode_query` is NULL (set by hand or by the seed).

**Page layouts.** The parsers were checked against the real pages on 2026-12-30, when the 16 list pages gave about 1,540 apparitions. The site uses three layouts: a table with a header row (1900 to the present), tables without one (each period before 1900), and a small table per apparition (the approval lists). Cached pages stay in the gitignored `data/raw/`; the HTML in `testdata/` and the tests is invented, so no source text is kept in the repository. If the site changes, run `go run ./cmd/ingest load -dry-run > /tmp/apparitions.json` and read the warnings on stderr; column headings are mapped in `mapping.go`, the other layouts in `layouts.go`, and the page list is in `sources.go`.

## Testing

```bash
cd api && go test ./...      # unit and integration tests (PostGIS tests skip if Docker is not running)
cd api && go test -short ./...  # unit tests only
cd web && npm test           # Vitest + React Testing Library (jsdom)
cd web && npx playwright test   # end-to-end tests (planned)
```

The ingest tests never touch the network: parsers run against the fixtures, the fetcher against an `httptest` server (robots.txt, rate limiting, retries, caching), the geocoder against a fake Nominatim, and an integration test loads the fixtures into PostGIS twice to prove the load is idempotent.

The web tests cover the API client (query-string building, error handling), the filter panel, the detail panel and the app wiring. MapLibre needs WebGL, which jsdom lacks, so tests replace the map with a stub; `npm run test:watch` runs Vitest in watch mode.

## Data source and attribution

All apparition data comes from [The Miracle Hunter](https://miraclehunter.com/marian_apparitions/index.html) (MiracleHunter.com), which maintains lists of reported Marian apparitions and their Church approval status. MiracleHunter.com content is copyrighted by its owner. MarianMap stores and displays factual information (titles, dates, places, visionaries, approval status) with a link back to the original page for every site, and is used with credit to The Miracle Hunter. It does not copy or show the descriptions on the source pages.

Map data © OpenStreetMap contributors. Geocoding by Nominatim.

## Author

Marcus Davis. Built as a software engineering capstone project.

## License

To be decided.
