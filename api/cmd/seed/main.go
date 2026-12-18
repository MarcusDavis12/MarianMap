// Command seed applies the database migrations and upserts the built-in seed
// apparitions. It reads the connection string from DATABASE_URL.
//
//	go run ./cmd/seed
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/db/seed"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}

	pool, err := db.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	logger.Info("migrations applied")

	n, err := seed.Load(ctx, db.New(pool))
	if err != nil {
		return err
	}
	logger.Info("seed loaded", "apparitions", n)
	return nil
}
