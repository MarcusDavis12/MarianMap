// Command ingest builds the MarianMap dataset from The Miracle Hunter's
// Marian apparition lists.
//
//	ingest fetch    download the source list pages into the cache (data/raw/)
//	ingest load     parse cached pages, upsert them into Postgres, geocode
//	ingest geocode  geocode apparitions that have no coordinates yet
//
// Run `ingest <command> -h` for each command's flags. Environment:
//
//	DATABASE_URL       PostgreSQL connection string (load, geocode)
//	INGEST_BASE_URL    site to fetch from (default https://www.miraclehunter.com)
//	INGEST_CACHE_DIR   cache directory (default <repo>/data/raw)
//	NOMINATIM_URL      geocoding service (default https://nominatim.openstreetmap.org)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/marcusdavis12/marianmap/api/internal/db"
	"github.com/marcusdavis12/marianmap/api/internal/fetch"
	"github.com/marcusdavis12/marianmap/api/internal/geocode"
	"github.com/marcusdavis12/marianmap/api/internal/ingest"
	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

const usage = `usage: ingest <command> [flags]

commands:
  fetch     download the source list pages into the cache
  load      parse cached pages, upsert into Postgres and geocode
  geocode   geocode apparitions that have no coordinates yet

Run "ingest <command> -h" for the flags of a command.
`

// minSourceDelay is the least time between requests to the real source
// site. Lower values are accepted only for other base URLs (local mirrors,
// test servers).
const minSourceDelay = 2 * time.Second

// minNominatimInterval is the public Nominatim instance's usage limit.
const minNominatimInterval = time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Getenv); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "ingest:", err)
		}
		os.Exit(1)
	}
}

// run executes one subcommand. It takes its environment as parameters so
// tests can drive it.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, getenv func(string) string) error {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return errors.New("no command given")
	}
	cmd, args := args[0], args[1:]
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	env := envOr(getenv)

	switch cmd {
	case "fetch":
		return runFetch(ctx, args, env, stderr, logger)
	case "load":
		return runLoad(ctx, args, env, stdout, stderr, logger)
	case "geocode":
		return runGeocode(ctx, args, env, stderr, logger)
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return nil
	default:
		_, _ = fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func runFetch(ctx context.Context, args []string, env func(string, string) string, stderr io.Writer, logger *slog.Logger) error {
	fs := newFlagSet("fetch", "[flags] [extra-path ...]", stderr)
	baseURL := fs.String("base-url", env("INGEST_BASE_URL", scrape.DefaultBaseURL), "site to fetch from")
	cacheDir := fs.String("cache-dir", env("INGEST_CACHE_DIR", defaultCacheDir()), "directory to cache pages in")
	delay := fs.Duration("delay", minSourceDelay, "minimum time between requests, at least 2s for the real site (a longer robots.txt Crawl-delay wins)")
	retries := fs.Int("retries", 3, "retries for a request that fails with 429, 5xx or a network error")
	refresh := fs.Bool("refresh", false, "download pages again even if they are cached")
	userAgent := fs.String("user-agent", fetch.DefaultUserAgent, "User-Agent header to send")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *baseURL == scrape.DefaultBaseURL && *delay < minSourceDelay {
		return fmt.Errorf("-delay must be at least %v against %s", minSourceDelay, scrape.DefaultBaseURL)
	}

	f, err := fetch.New(fetch.Config{
		BaseURL: *baseURL, CacheDir: *cacheDir, UserAgent: *userAgent,
		Delay: *delay, Retries: *retries, Refresh: *refresh, Logger: logger,
	})
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(scrape.Sources)+fs.NArg())
	for _, s := range scrape.Sources {
		paths = append(paths, s.Path)
	}
	paths = append(paths, fs.Args()...)

	logger.Info("fetching", "pages", len(paths), "base", *baseURL, "cache", *cacheDir)
	stats, err := f.FetchAll(ctx, paths)
	logger.Info("fetch done", "fetched", stats.Fetched, "cached", stats.Cached,
		"disallowed", stats.Disallowed, "failed", stats.Failed)
	return err
}

func runLoad(ctx context.Context, args []string, env func(string, string) string, stdout, stderr io.Writer, logger *slog.Logger) error {
	fs := newFlagSet("load", "[flags]", stderr)
	baseURL := fs.String("base-url", env("INGEST_BASE_URL", scrape.DefaultBaseURL), "site the cached pages came from (used for source links)")
	cacheDir := fs.String("cache-dir", env("INGEST_CACHE_DIR", defaultCacheDir()), "directory holding the cached pages")
	dryRun := fs.Bool("dry-run", false, "print the parsed apparitions as JSON instead of loading them")
	noGeocode := fs.Bool("no-geocode", false, "skip geocoding after loading")
	geo := addGeocodeFlags(fs, env)
	if err := fs.Parse(args); err != nil {
		return err
	}

	res, err := scrape.ParseCache(*cacheDir, *baseURL, scrape.Sources, time.Now().Year())
	if err != nil {
		return err
	}
	for _, w := range res.Warnings {
		logger.Warn(w)
	}
	logger.Info("parsed", "pages", res.Pages, "rows", res.Rows,
		"apparitions", len(res.Apparitions), "warnings", len(res.Warnings))
	if res.Pages == 0 {
		return fmt.Errorf("no cached pages in %s; run `ingest fetch` first", *cacheDir)
	}

	if *dryRun {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(res.Apparitions)
	}

	pool, err := connect(ctx, env)
	if err != nil {
		return err
	}
	defer pool.Close()

	var g *geocode.Geocoder
	if !*noGeocode {
		if g, err = geo.geocoder(db.New(pool)); err != nil {
			return err
		}
	}
	_, err = ingest.Load(ctx, pool, res.Apparitions, g, logger)
	return err
}

func runGeocode(ctx context.Context, args []string, env func(string, string) string, stderr io.Writer, logger *slog.Logger) error {
	fs := newFlagSet("geocode", "[flags]", stderr)
	geo := addGeocodeFlags(fs, env)
	if err := fs.Parse(args); err != nil {
		return err
	}
	pool, err := connect(ctx, env)
	if err != nil {
		return err
	}
	defer pool.Close()

	q := db.New(pool)
	g, err := geo.geocoder(q)
	if err != nil {
		return err
	}
	_, err = ingest.GeocodeMissing(ctx, q, g, logger)
	return err
}

// geocodeFlags are shared by load and geocode.
type geocodeFlags struct {
	url      *string
	interval *time.Duration
}

func addGeocodeFlags(fs *flag.FlagSet, env func(string, string) string) geocodeFlags {
	return geocodeFlags{
		url:      fs.String("nominatim-url", env("NOMINATIM_URL", geocode.DefaultNominatimURL), "Nominatim base URL"),
		interval: fs.Duration("geocode-interval", minNominatimInterval, "minimum time between geocoding requests"),
	}
}

func (f geocodeFlags) geocoder(q *db.Queries) (*geocode.Geocoder, error) {
	if *f.url == geocode.DefaultNominatimURL && *f.interval < minNominatimInterval {
		return nil, fmt.Errorf("the public Nominatim allows at most 1 request per second; -geocode-interval must be >= %v", minNominatimInterval)
	}
	client := geocode.NewNominatim(geocode.NominatimConfig{BaseURL: *f.url, Interval: *f.interval})
	return geocode.New(client, geocode.DBCache{Queries: q}), nil
}

func connect(ctx context.Context, env func(string, string) string) (*pgxpool.Pool, error) {
	url := env("DATABASE_URL", "")
	if url == "" {
		return nil, errors.New("DATABASE_URL is not set; see .env.example")
	}
	pool, err := db.Connect(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func newFlagSet(name, args string, out io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(out, "usage: ingest %s %s\n\nflags:\n", name, args)
		fs.PrintDefaults()
	}
	return fs
}

// envOr returns a lookup that falls back to def for unset variables.
func envOr(getenv func(string) string) func(key, def string) string {
	return func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
}

// defaultCacheDir returns <repo>/data/raw, finding the repository root by
// walking up from the working directory to the folder holding
// docker-compose.yml. Outside the repository it falls back to ./data/raw.
func defaultCacheDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return filepath.Join("data", "raw")
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); err == nil {
			return filepath.Join(dir, "data", "raw")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return filepath.Join("data", "raw")
		}
		dir = parent
	}
}
