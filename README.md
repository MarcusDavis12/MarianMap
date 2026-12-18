# MarianMap

An interactive world map of Marian apparition sites. Pan and zoom across five centuries of reported apparitions of the Virgin Mary, filter them by era, country and Church approval status, and open any site to read its history.

> **Status:** in development as a software engineering capstone project. Sections marked *(planned)* describe the intended setup and will be updated as the code lands.

## Inspiration

MarianMap was inspired by National Geographic's static map of 500 years of Marian apparitions. This project turns that idea into an explorable web application: a live, searchable map backed by a structured dataset.

## Features

**MVP**

- Every apparition in the dataset plotted on a clustered world map
- Filters for century or year range, country, and approval status
- A detail panel for each site: title, date, location, visionaries, approval status, summary, and a link back to the source
- Search by site name or place

**Stretch goals**

- A timeline slider that animates apparitions across the centuries
- A statistics view (counts by century and approval status)
- Shareable URLs for a filtered view or a single site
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
    cmd/ingest/        # scraper and loader CLI (planned)
    internal/db/       # pgx connection, migration runner, sqlc-generated queries
      queries/         # SQL source for sqlc
      seed/            # seed apparitions (embedded JSON) and loader
    internal/scrape/   # parsers and normalizers (planned)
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

## Getting started *(planned)*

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
| `CORS_ORIGIN` | Allowed frontend origin | `http://localhost:5173` |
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

The full dataset comes from the ingest CLI *(planned)*:

```bash
go run ./cmd/ingest fetch    # download and cache source pages to data/raw/
go run ./cmd/ingest load     # parse, normalize, geocode and upsert into Postgres
```

Fetching is rate limited and only needs to run once; `load` can be rerun safely from the cached HTML.

### Regenerating database code

Queries live in `api/internal/db/queries/*.sql`. After changing them or the migrations, regenerate the Go code with [sqlc](https://sqlc.dev) (`go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`) and commit the result; CI fails if it is stale.

```bash
cd api
make generate       # or: go generate ./...
```

### 5. Run the API

```bash
go run ./cmd/server
```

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
```

## API *(planned)*

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/apparitions` | GeoJSON of apparitions. Filters: `bbox`, `from`, `to`, `country`, `status`, `q` |
| GET | `/api/apparitions/{slug}` | Details for one apparition |
| GET | `/api/stats` | Counts by century and approval status |
| GET | `/api/filters` | Available countries and approval statuses |
| GET | `/healthz` | Health check |

## Testing *(planned)*

```bash
cd api && go test ./...      # unit and integration tests (PostGIS tests skip if Docker is not running)
cd web && npm test           # Vitest + React Testing Library (jsdom)
cd web && npx playwright test   # end-to-end tests (planned)
```

The web tests cover the API client (query-string building, error handling), the filter panel, the detail panel and the app wiring. MapLibre needs WebGL, which jsdom lacks, so tests replace the map with a stub; `npm run test:watch` runs Vitest in watch mode.

## Data source and attribution

All apparition data comes from [The Miracle Hunter](https://miraclehunter.com/marian_apparitions/index.html) (MiracleHunter.com), which maintains lists of reported Marian apparitions and their Church approval status. MiracleHunter.com content is copyrighted by its owner. MarianMap stores and displays factual information (titles, dates, places, visionaries, approval status) with a link back to the original page for every site, and is used with credit to The Miracle Hunter. Summaries shown in the app are written for this project unless permission to reuse the original text has been granted.

Map data © OpenStreetMap contributors. Geocoding by Nominatim.

## Roadmap

- [ ] Phase 0: Repository, Docker Compose, CI
- [x] Phase 1: Database schema and seed data
- [ ] Phase 2: Ingestion pipeline (scrape, normalize, geocode)
- [ ] Phase 3: Go REST API
- [x] Phase 4: Map UI
- [ ] Phase 5: Polish and stretch goals
- [ ] Phase 6: Deployment
- [ ] Phase 7: Capstone write-up and demo

## Author

Marcus Davis. Built as a software engineering capstone project.

## License

To be decided.
