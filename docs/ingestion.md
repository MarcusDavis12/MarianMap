# Ingesting the dataset

The ingest CLI (`api/cmd/ingest`) builds the dataset in three steps. Run it from `api/` as `go run ./cmd/ingest <command>`, or use the `make` targets `fetch`, `load`, `load-dry-run` and `geocode`, which also read the root `.env`. `load` and `geocode` need `DATABASE_URL` and apply migrations first.

| Command | What it does |
| --- | --- |
| `ingest fetch` | Downloads the list pages in `scrape.Sources` (plus any extra paths given as arguments) into `data/raw/`, mirroring the site's paths. |
| `ingest load` | Parses every cached page, normalizes and de-duplicates the rows, upserts them by slug in one transaction, then geocodes rows without coordinates. |
| `ingest geocode` | Geocodes only the rows that still have no coordinates. |

Useful flags (`ingest <command> -h` lists them all):

- `fetch -refresh` downloads pages again even if cached; `-delay` (default and minimum against the real site: 2s) spaces requests; `-retries` (default 3) retries 429/5xx/network errors with exponential backoff, honouring `Retry-After`.
- `load -dry-run` prints the parsed apparitions as JSON and never touches the database; `load -no-geocode` skips geocoding.
- `-base-url` / `INGEST_BASE_URL`, `-cache-dir` / `INGEST_CACHE_DIR` and `-nominatim-url` / `NOMINATIM_URL` point the CLI elsewhere (tests use local fake servers).

## Politeness

The fetcher reads `robots.txt` before downloading anything and skips disallowed paths (a robots.txt that errors means nothing is fetched); a longer `Crawl-delay` overrides `-delay`. It sends a descriptive User-Agent (`marianmap-ingest/1.0 …`) with no personal details, and a page already in `data/raw/` is never downloaded again unless `-refresh` is given. Pages are written atomically, so an interrupted run never leaves a half-written page behind.

## Normalization

Implemented in `api/internal/scrape`:

- *Dates* → `start_year`/`end_year`: `"1858"`, `"c. 1600"`, `"May 13 - Oct 13, 1917"` (days are ignored), `"1932-33"`, `"1981-present"` (ends at the current year), `"AD 40"`, `"17th century"`, `"1950s"`. The raw text is kept as `date_text`. BC dates are rejected. Entries without a date on a list that covers one century get that century as their range; other undated rows are skipped.
- *Approval status* → the contract's values. The site's own approval lists decide what counts as approved. Elsewhere the status text is read by the rules in `status.go`, which err towards "no decision": mentioning a bishop or an imprimatur is not approval, and "not established as supernatural" (undecided) is kept apart from "established as not supernatural" (negative). Lists before 1900 give no status, so those entries are "no decision / unknown" unless an approval list has them. The raw text, shortened if long, is stored as `approval_note`.
- *Countries* → current English name and ISO code from a static table in `country.go`. Historical names map to the present-day country that holds most sites (Yugoslavia → Serbia, USSR → Russia, Holland → Netherlands, Zaire → DR Congo), with per-place overrides for sites now elsewhere (Medjugorje → Bosnia and Herzegovina). England, Scotland and Wales become the United Kingdom with the nation kept as the region. Unknown names are kept without a code and reported as warnings; add them to the table.
- *Visionaries* are split on commas, semicolons, `&`, line breaks and "and".
- *Slugs* are `place-startyear`, ASCII-folded (`fatima-1917`), matching the seed slugs, so ingest updates the seed rows and keeps their hand-set coordinates. Loading into a seeded database is fine. Collisions get the country code, then a counter; slugs depend only on the set of records, not the order pages are read.
- The same apparition on several lists (same place, country and start year, or the same apparition page, or the same named visionary on an approval list) is merged. Two apparitions at one place in one year on the *same* list stay separate if their visionaries differ. Merging keeps the most specific status (Vatican > bishop > faith expression > Coptic > traditional > negative > no decision), the apparition's own page as `source_url`, and the approval list's visionaries or else the union.
- `summary` is always left empty: descriptive text is never copied from the source.

## Geocoding

`api/internal/geocode` uses Nominatim at most once per second with a generic User-Agent and the `countrycodes` filter when the country is known. Queries fall back from `"place, region, country"` to `"place, country"`, `"region, country"` and `"country"`; compound names ("Raheny / Dublin", "Robinsonville now Champion") are tried one name at a time. Shops, offices and similar listings are ignored, and `corrections.go` holds reviewed queries for misspelled names and namesakes; add to it when a site lands in the wrong place, then rerun `ingest load`. The query that matched is stored in `geocode_query`. A point found only by region or country is approximate: the API marks it `approximate`, and the map fades and labels it. Every lookup, including misses, is cached in `geocode_cache`, so reruns send no repeated requests. A reload keeps a stored location while its `geocode_query` still matches the record, and always keeps coordinates whose `geocode_query` is NULL (set by hand or by the seed).

## Page layouts

The parsers were checked against the real pages on 2026-12-30, when the 16 list pages gave about 1,540 apparitions. The site uses three layouts: a table with a header row (1900 to the present), tables without one (each period before 1900), and a small table per apparition (the approval lists). Cached pages stay in the gitignored `data/raw/`; the HTML in `testdata/` and the tests is invented, so no source text is kept in the repository. If the site changes, run `go run ./cmd/ingest load -dry-run > /tmp/apparitions.json` and read the warnings on stderr; column headings are mapped in `mapping.go`, the other layouts in `layouts.go`, and the page list is in `sources.go`.
