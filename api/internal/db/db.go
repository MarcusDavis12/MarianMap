// Package db holds the PostgreSQL access layer: a connection helper, the
// embedded-migration runner, and the sqlc-generated queries (*.gen.go).
//
// Regenerate the queries after editing internal/db/queries/*.sql or the
// migrations with `make generate` (or `go generate ./...`) from api/.
package db

//go:generate sqlc generate -f ../../sqlc.yaml

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a connection pool to the database at url and verifies it
// with a ping. The caller owns the pool and must Close it.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("db: open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}
	return pool, nil
}
