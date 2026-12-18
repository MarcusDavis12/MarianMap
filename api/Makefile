# Developer tasks for the Go API. Run from api/.
# Tools: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
#        go install github.com/pressly/goose/v3/cmd/goose@latest

-include ../.env
export

.PHONY: generate sqlc-verify migrate migrate-down seed run fetch load load-dry-run geocode test test-short vet

generate: ## Regenerate sqlc code in internal/db
	sqlc generate

sqlc-verify: ## Fail if the generated code is out of date
	sqlc diff

migrate: ## Apply migrations to $DATABASE_URL
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down: ## Roll back the latest migration
	goose -dir migrations postgres "$(DATABASE_URL)" down

seed: ## Apply migrations and load the seed apparitions
	go run ./cmd/seed

run: ## Run the API server (applies migrations on startup)
	go run ./cmd/server

fetch: ## Download the source list pages into ../data/raw (rate limited)
	go run ./cmd/ingest fetch

load: ## Parse cached pages, upsert into Postgres and geocode
	go run ./cmd/ingest load

load-dry-run: ## Print the parsed apparitions as JSON without touching the database
	go run ./cmd/ingest load --dry-run

geocode: ## Geocode apparitions that have no coordinates yet
	go run ./cmd/ingest geocode

test: ## Unit and integration tests (integration tests need Docker)
	go test ./...

test-short: ## Unit tests only
	go test -short ./...

vet:
	go vet ./...
