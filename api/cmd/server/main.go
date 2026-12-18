// Command server runs the MarianMap REST API. It applies any pending
// database migrations on startup, then serves until interrupted.
//
// Environment:
//
//	DATABASE_URL  PostgreSQL connection string (required)
//	PORT          port to listen on (default 8080)
//	CORS_ORIGIN   comma-separated browser origins allowed to call the API
//	              (default http://localhost:5173; "*" allows any)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/api"
	"github.com/marcusdavis12/marianmap/api/internal/db"
)

const (
	defaultPort       = "8080"
	defaultCORSOrigin = "http://localhost:5173"
	shutdownTimeout   = 10 * time.Second
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set; see .env.example")
	}

	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	logger.Info("migrations applied")

	origins := parseOrigins(envOr("CORS_ORIGIN", defaultCORSOrigin))
	srv := &http.Server{
		Addr: net.JoinHostPort("", envOr("PORT", defaultPort)),
		Handler: api.NewRouter(api.Config{
			Store:       db.New(pool),
			Logger:      logger,
			CORSOrigins: origins,
			Ping:        pool.Ping,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", srv.Addr, "cors_origins", origins)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// parseOrigins splits a comma-separated origin list, dropping blanks and
// trailing slashes (browsers send origins without one).
func parseOrigins(raw string) []string {
	var origins []string
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			origins = append(origins, o)
		}
	}
	return origins
}
