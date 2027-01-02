# MarianMap

[![CI](https://github.com/MarcusDavis12/MarianMap/actions/workflows/ci.yml/badge.svg)](https://github.com/MarcusDavis12/MarianMap/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

An interactive world map of Marian apparition sites. Pan and zoom across nearly two thousand years of reported apparitions of the Virgin Mary, filter them by era, country and Church approval status, and open any site to see its details and source.

**Live demo:** [marianmap.com](https://marianmap.com)

**Status:** v1.0.0 release.

[![MarianMap showing where apparition reports are concentrated on a world map, with filters on the left and a timeline below](docs/images/map.png)](https://marianmap.com)

## Features

- Every located apparition in the dataset on a world map: a density surface from afar, then rings that split each group of sites by approval status, then single sites
- Search by site, place or country, and filters for years, country and approval status
- A detail panel for each site: date, location, visionaries, approval status and a link to the source
- A timeline with a year range slider and playback
- A statistics view that opens with findings from the whole dataset (feast days, waves, the moving centre of reports), then counts the filtered sites by century, country, period and approval status
- Shareable URLs for a filtered view or a single site
- Keyboard and screen-reader support, light and dark themes and a phone layout

## Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | React, TypeScript, Vite, TanStack Query |
| Map | MapLibre GL JS (via react-map-gl) with OpenFreeMap tiles |
| Backend | Go (`net/http`), JSON / GeoJSON REST API |
| Database | PostgreSQL + PostGIS, with pgx, sqlc and goose |
| Ingestion | Go CLI using goquery; geocoding by Nominatim |
| Testing | Go `testing` + testcontainers-go, Vitest + React Testing Library |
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

## Getting started

To run the web app without a backend, skip to [demo mode](#demo-mode).

### Prerequisites

- Go 1.27.4 or later
- Node.js 22.12 or later (an even-numbered release) and npm
- Docker with Docker Compose
- `make`

### 1. Configure the environment

From the repository root:

```bash
cp .env.example .env
```

| Variable | Purpose | Default in `.env.example` |
| --- | --- | --- |
| `DATABASE_URL` | Postgres connection string | `postgres://marianmap:marianmap@localhost:5432/marianmap?sslmode=disable` |
| `PORT` | API port | `8080` |
| `CORS_ORIGIN` | Frontend origins allowed to call the API; comma-separated, `*` for any | `http://localhost:5173` |

The `make` targets load this file. The Go programs read only real environment variables, so export `DATABASE_URL` yourself if you call `go run` directly.

### 2. Start the database

```bash
docker compose up -d --wait db
```

This runs PostgreSQL with PostGIS on `localhost:5432`.

### 3. Load the sample data

```bash
cd api
make seed
```

This applies the migrations and loads 19 well-known sites. It is safe to rerun. For everything else, see [the full dataset](#the-full-dataset).

### 4. Run the API

```bash
make run
```

The server applies any pending migrations and listens on `PORT`. Check it from another terminal with `curl localhost:8080/healthz`. Stop it with Ctrl-C.

### 5. Run the web app

In another terminal, from the repository root:

```bash
cd web
npm ci
npm run dev
```

Open http://localhost:5173. To point the app at another API, copy `web/.env.example` to `web/.env.local` and set `VITE_API_URL`.

### Demo mode

The web app can run on a few bundled sites, with no API or database:

```bash
cd web
npm ci
VITE_USE_MOCKS=true npm run dev
```

The header shows a "Demo data" badge in this mode.

## The full dataset

The full dataset, about 1,540 apparitions in 85 countries, is not included in this repository. The ingest CLI builds it from The Miracle Hunter's list pages:

```bash
cd api
make fetch    # download the list pages to data/raw/, once, at most one request every 2 seconds
make load     # parse, normalize, upsert into Postgres and geocode
```

The first `load` geocodes about 1,300 places at one request per second, so it takes a while. If it is interrupted, `make geocode` resumes from the cached lookups. [docs/ingestion.md](docs/ingestion.md) explains the parsing, normalization and geocoding rules.

A backup saves geocoding everything again. From the repository root, with `*.dump` files ignored by Git:

```bash
mkdir -p data/backups
docker compose exec -T db pg_dump -U marianmap -d marianmap -Fc > data/backups/marianmap.dump

# Restore, replacing the current contents:
docker compose exec -T db pg_restore -U marianmap -d marianmap --clean --if-exists < data/backups/marianmap.dump
```

## API

All endpoints are `GET` and return JSON; errors are `{"error": "message"}`. [docs/contract.md](docs/contract.md) has the full request and response shapes.

| Endpoint | Description |
| --- | --- |
| `/api/apparitions` | GeoJSON FeatureCollection of located apparitions. Filters: `bbox`, `from`, `to`, `country`, `status`, `q` |
| `/api/apparitions/{slug}` | Details for one apparition; `404` if unknown |
| `/api/filters` | Countries and approval statuses with counts, and the year range |
| `/api/stats` | Total and counts by century and approval status |
| `/healthz` | Health check, including a database ping (`503` if the database is down) |

```bash
curl 'localhost:8080/api/apparitions?country=FR&status=vatican&from=1800&to=1900'
curl 'localhost:8080/api/apparitions?bbox=-11,50,2,56&q=knock'
curl localhost:8080/api/apparitions/lourdes-1858
```

## Shareable URLs

The web app's address always describes what is on screen, using the API's parameter names. Values that make no sense are ignored.

| Parameter | Meaning | Example |
| --- | --- | --- |
| `q` | Search text | `q=lourdes` |
| `from`, `to` | Years | `from=1800&to=1899` |
| `country` | Two-letter code, repeatable | `country=FR&country=PT` |
| `status` | Approval status, repeatable | `status=vatican` |
| `site` | The open site | `site=lourdes-1858` |
| `view` | `stats` for the statistics view | `view=stats` |

## Development

### Project structure

```
api/
  cmd/server/          # HTTP API
  cmd/seed/            # applies migrations and loads the sample data
  cmd/ingest/          # dataset CLI: fetch, load, geocode
  internal/api/        # routing, handlers, validation and middleware
  internal/db/         # connection, migration runner, sqlc queries, sample data
  internal/fetch/      # polite page fetcher (robots.txt, rate limit, cache)
  internal/scrape/     # list-page parsers and normalizers
  internal/geocode/    # cached Nominatim client
  internal/ingest/     # loads parsed apparitions and geocodes them
  internal/ratelimit/  # request spacing shared by fetch and geocode
  migrations/          # goose SQL migrations, embedded into the binaries
web/src/
  api/                 # typed client, query hooks and demo data
  components/          # map, filters, results, details, timeline, statistics
  filters/             # filter state and its mapping to the API
  hooks/               # small shared hooks
  map/                 # the status rings drawn for clusters
  stats/               # counts and findings behind the statistics view
  timeline/            # year scale and playback
  url/                 # keeps the address in step with what is on screen
docs/                  # API and data contract, ingestion guide
```

### Tests and checks

CI runs these on every push:

```bash
cd api
go vet ./...
go test ./...         # PostGIS integration tests need Docker and are skipped without it
golangci-lint run
sqlc diff             # fails if the generated code is out of date
```

```bash
cd web
npm run build
npm run lint
npm test
```

`go test -short ./...` runs only the Go unit tests, and `npm run test:watch` keeps Vitest running. No test calls the source site or Nominatim: they use invented HTML and local fake servers. jsdom has no WebGL, so the web tests replace the map with a stub.

### Changing the database

Queries live in `api/internal/db/queries/` and migrations in `api/migrations/`. After changing either, run `make generate` from `api/` and commit the result. It needs [sqlc](https://sqlc.dev):

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
```

## Data source and attribution

All apparition data comes from [The Miracle Hunter](https://miraclehunter.com/marian_apparitions/index.html) (MiracleHunter.com), which maintains lists of reported Marian apparitions and their Church approval status. MiracleHunter.com content is copyrighted by its owner. MarianMap stores and displays factual information (titles, dates, places, visionaries, approval status) with a link back to the source for every site, and does not copy the descriptions on the source pages.

Map data © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright), with tiles by [OpenFreeMap](https://openfreemap.org/) and geocoding by [Nominatim](https://nominatim.org/).

The project was inspired by National Geographic's map of 500 years of Marian apparitions.

## Author

Marcus Davis. Built as a software engineering capstone project.

## License

The code is released under the [MIT License](LICENSE). The license does not cover the apparition data or the map data, which belong to the sources above.
