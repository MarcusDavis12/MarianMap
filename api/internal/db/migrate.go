package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/marcusdavis12/marianmap/api/migrations"
)

// Migrate applies every pending migration embedded in the migrations
// package. It is safe to call on every start-up: an up-to-date database is
// left unchanged.
func Migrate(ctx context.Context, pool *pgxpool.Pool) (err error) {
	// The *sql.DB wraps the pool; closing it releases its connections back
	// to the pool without closing the pool itself.
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		if cerr := sqlDB.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("db: close migration connection: %w", cerr)
		}
	}()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return fmt.Errorf("db: create migration provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("db: migrate up: %w", err)
	}
	return nil
}
