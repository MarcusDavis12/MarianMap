// Package fetch downloads source pages into a local cache, politely: it
// honours robots.txt, waits between requests, identifies itself with a
// descriptive User-Agent, retries transient failures with backoff, and never
// re-downloads a cached page unless asked to.
package fetch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/ratelimit"
	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

// AgentToken is the product token matched against robots.txt user-agent
// lines.
const AgentToken = "marianmap-ingest"

// DefaultUserAgent identifies the crawler without personal details.
const DefaultUserAgent = AgentToken + "/1.0 (MarianMap open-source capstone project; low-rate, cached, one-off fetch)"

// maxPageSize caps a downloaded page; list pages are far smaller.
const maxPageSize = 20 << 20

// Config controls a Fetcher. Zero values get sensible defaults from New.
type Config struct {
	BaseURL     string        // site root, e.g. scrape.DefaultBaseURL
	CacheDir    string        // where pages are stored (see scrape.CachePath)
	UserAgent   string        // default DefaultUserAgent
	Delay       time.Duration // minimum gap between requests; default 2s
	Retries     int           // extra attempts after a transient failure (429, 5xx, network)
	BackoffBase time.Duration // first retry wait, doubled each time; default Delay
	Refresh     bool          // re-download pages that are already cached
	Client      *http.Client  // default: 30s timeout
	Logger      *slog.Logger  // default: discard
}

// Stats summarizes a FetchAll run.
type Stats struct {
	Fetched    int // downloaded and written to the cache
	Cached     int // skipped because a cached copy exists
	Disallowed int // skipped because robots.txt forbids them
	Failed     int // gave up after retries or a permanent error
}

// Fetcher downloads pages into the cache. Create one with New.
type Fetcher struct {
	cfg     Config
	base    *url.URL
	limiter *ratelimit.Limiter
	robots  *Robots // loaded lazily, before the first download
}

// New validates cfg, fills in defaults and returns a Fetcher.
func New(cfg Config) (*Fetcher, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("fetch: invalid base URL %q", cfg.BaseURL)
	}
	if cfg.CacheDir == "" {
		return nil, errors.New("fetch: cache directory is required")
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent
	}
	if cfg.Delay <= 0 {
		cfg.Delay = 2 * time.Second
	}
	cfg.Retries = max(cfg.Retries, 0)
	if cfg.BackoffBase <= 0 {
		cfg.BackoffBase = cfg.Delay
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.DiscardHandler)
	}
	return &Fetcher{cfg: cfg, base: base, limiter: ratelimit.New(cfg.Delay)}, nil
}

// FetchAll downloads every path (relative to the base URL) that is not yet
// cached. Pages that fail are logged and counted, and the run carries on;
// the returned error is non-nil if any page failed or ctx was cancelled.
func (f *Fetcher) FetchAll(ctx context.Context, paths []string) (Stats, error) {
	var stats Stats
	var failures []error
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		target, err := f.resolve(p)
		if err != nil {
			stats.Failed++
			failures = append(failures, err)
			continue
		}
		dst := scrape.CachePath(f.cfg.CacheDir, target.Path)
		log := f.cfg.Logger.With("url", target.String())

		if !f.cfg.Refresh && fileExists(dst) {
			stats.Cached++
			log.Debug("cached, skipping", "file", dst)
			continue
		}
		robots, err := f.loadRobots(ctx)
		if err != nil {
			return stats, err
		}
		if !robots.Allowed(target.RequestURI()) {
			stats.Disallowed++
			log.Warn("disallowed by robots.txt, skipping")
			continue
		}
		body, err := f.get(ctx, target)
		if err == nil {
			err = writeFileAtomic(dst, body)
		}
		if err != nil {
			if ctx.Err() != nil {
				return stats, ctx.Err()
			}
			stats.Failed++
			failures = append(failures, fmt.Errorf("%s: %w", target, err))
			log.Error("fetch failed", "err", err)
			continue
		}
		stats.Fetched++
		log.Info("fetched", "file", dst, "bytes", len(body))
	}
	return stats, errors.Join(failures...)
}

func (f *Fetcher) resolve(p string) (*url.URL, error) {
	ref, err := url.Parse(p)
	if err != nil {
		return nil, fmt.Errorf("fetch: bad path %q: %w", p, err)
	}
	u := f.base.ResolveReference(ref)
	if u.Host != f.base.Host {
		return nil, fmt.Errorf("fetch: %q is not on %s", p, f.base.Host)
	}
	return u, nil
}

// loadRobots fetches and parses /robots.txt once. A missing robots.txt
// (4xx) allows everything; a server error or unreachable site disallows
// everything, as RFC 9309 recommends.
func (f *Fetcher) loadRobots(ctx context.Context) (*Robots, error) {
	if f.robots != nil {
		return f.robots, nil
	}
	robotsURL := f.base.ResolveReference(&url.URL{Path: "/robots.txt"})
	body, err := f.get(ctx, robotsURL)
	var status *statusError
	switch {
	case err == nil:
		f.robots = ParseRobots(bytes.NewReader(body), AgentToken)
	case errors.As(err, &status) && status.code >= 400 && status.code < 500:
		f.robots = AllowAll
	case ctx.Err() != nil:
		return nil, ctx.Err()
	default:
		f.cfg.Logger.Warn("robots.txt unavailable; not fetching anything", "err", err)
		f.robots = DisallowAll
	}
	if d := f.robots.CrawlDelay; d > f.limiter.Interval() {
		f.cfg.Logger.Info("using robots.txt crawl-delay", "delay", d)
		f.limiter.SetInterval(d)
	}
	return f.robots, nil
}

// statusError is a non-2xx HTTP response.
type statusError struct {
	code       int
	retryAfter time.Duration
}

func (e *statusError) Error() string { return "HTTP " + strconv.Itoa(e.code) }

// transient reports whether a request that failed with err is worth
// retrying: network errors, 429 and 5xx responses.
func transient(err error) bool {
	var status *statusError
	if errors.As(err, &status) {
		return status.code == http.StatusTooManyRequests || status.code >= 500
	}
	return true
}

// get performs a rate-limited GET with retries and exponential backoff.
func (f *Fetcher) get(ctx context.Context, u *url.URL) ([]byte, error) {
	backoff := f.cfg.BackoffBase
	for attempt := 0; ; attempt++ {
		body, err := f.getOnce(ctx, u)
		if err == nil || !transient(err) || attempt >= f.cfg.Retries || ctx.Err() != nil {
			return body, err
		}
		wait := backoff
		var status *statusError
		if errors.As(err, &status) && status.retryAfter > wait {
			wait = status.retryAfter
		}
		f.cfg.Logger.Warn("retrying", "url", u.String(), "err", err, "wait", wait, "attempt", attempt+1)
		if err := sleep(ctx, wait); err != nil {
			return nil, err
		}
		backoff *= 2
	}
}

func (f *Fetcher) getOnce(ctx context.Context, u *url.URL) ([]byte, error) {
	if err := f.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", f.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,text/plain;q=0.9,*/*;q=0.1")
	resp, err := f.cfg.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil, &statusError{code: resp.StatusCode, retryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxPageSize {
		return nil, fmt.Errorf("response larger than %d bytes", maxPageSize)
	}
	return body, nil
}

// parseRetryAfter reads a Retry-After header given in seconds. HTTP-date
// values are ignored; the normal backoff applies instead.
func parseRetryAfter(v string) time.Duration {
	secs, err := strconv.Atoi(v)
	if err != nil || secs < 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// writeFileAtomic writes data to a temporary file next to path and renames
// it into place, so an interrupted run never leaves a truncated page that
// would later be mistaken for a cached copy.
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".fetch-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
