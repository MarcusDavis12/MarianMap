package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marcusdavis12/marianmap/api/internal/ratelimit"
	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

// fakeSite is an httptest server that records every request.
type fakeSite struct {
	*httptest.Server
	mu       sync.Mutex
	requests []request
	robots   string         // body of /robots.txt; "" serves 404
	failures map[string]int // path -> number of 503s before success
}

type request struct {
	path      string
	userAgent string
}

func newFakeSite(t *testing.T, robots string) *fakeSite {
	s := &fakeSite{robots: robots, failures: map[string]int{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

func (s *fakeSite) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, request{r.URL.Path, r.UserAgent()})
	fail := s.failures[r.URL.Path]
	if fail > 0 {
		s.failures[r.URL.Path] = fail - 1
	}
	s.mu.Unlock()

	switch {
	case r.URL.Path == "/robots.txt" && s.robots == "":
		http.NotFound(w, r)
	case r.URL.Path == "/robots.txt" && s.robots == "500":
		http.Error(w, "boom", http.StatusInternalServerError)
	case r.URL.Path == "/robots.txt":
		_, _ = w.Write([]byte(s.robots))
	case fail > 0:
		w.Header().Set("Retry-After", "0")
		http.Error(w, "busy", http.StatusServiceUnavailable)
	case strings.HasPrefix(r.URL.Path, "/missing"):
		http.NotFound(w, r)
	default:
		_, _ = w.Write([]byte("<html>page " + r.URL.Path + "</html>"))
	}
}

func (s *fakeSite) paths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.requests))
	for i, r := range s.requests {
		out[i] = r.path
	}
	return out
}

func newTestFetcher(t *testing.T, site *fakeSite, dir string, refresh bool) *Fetcher {
	t.Helper()
	f, err := New(Config{
		BaseURL:     site.URL,
		CacheDir:    dir,
		Delay:       30 * time.Millisecond,
		Retries:     2,
		BackoffBase: time.Millisecond,
		Refresh:     refresh,
		Client:      site.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestFetchAllHonoursRobotsAndCaches(t *testing.T) {
	site := newFakeSite(t, "User-agent: *\nDisallow: /private/\n")
	dir := t.TempDir()
	paths := []string{"/lists/a.html", "/private/b.html", "/lists/c/"}

	stats, err := newTestFetcher(t, site, dir, false).FetchAll(context.Background(), paths)
	if err != nil {
		t.Fatal(err)
	}
	if stats != (Stats{Fetched: 2, Disallowed: 1}) {
		t.Errorf("stats = %+v", stats)
	}
	got := site.paths()
	want := []string{"/robots.txt", "/lists/a.html", "/lists/c/"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("requests = %q, want %q", got, want)
	}
	for _, r := range site.requests {
		if !strings.HasPrefix(r.userAgent, AgentToken+"/") {
			t.Errorf("user agent = %q", r.userAgent)
		}
	}
	data, err := os.ReadFile(scrape.CachePath(dir, "/lists/a.html"))
	if err != nil || !strings.Contains(string(data), "page /lists/a.html") {
		t.Errorf("cached page = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "lists", "c", "index.html")); err != nil {
		t.Errorf("directory URL not cached as index.html: %v", err)
	}

	// A second run downloads no page again. Only robots.txt is re-read,
	// because the disallowed page is still not cached.
	before := len(site.paths())
	stats, err = newTestFetcher(t, site, dir, false).FetchAll(context.Background(), paths)
	if err != nil {
		t.Fatal(err)
	}
	if newReqs := site.paths()[before:]; stats.Cached != 2 || stats.Fetched != 0 ||
		strings.Join(newReqs, " ") != "/robots.txt" {
		t.Errorf("second run: stats %+v, new requests %q", stats, newReqs)
	}

	// With every page cached, no request is made at all.
	before = len(site.paths())
	if _, err := newTestFetcher(t, site, dir, false).FetchAll(context.Background(), paths[:1]); err != nil {
		t.Fatal(err)
	}
	if n := len(site.paths()) - before; n != 0 {
		t.Errorf("fully cached run made %d requests", n)
	}

	// --refresh downloads again.
	stats, err = newTestFetcher(t, site, dir, true).FetchAll(context.Background(), paths)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Fetched != 2 {
		t.Errorf("refresh: stats %+v", stats)
	}
}

// useFakeClock replaces f's limiter clock with one that only advances when
// the limiter sleeps, and returns the recorded sleeps. Spacing is then exact,
// where timing arrivals at the server would depend on scheduling.
func useFakeClock(f *Fetcher) *[]time.Duration {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var slept []time.Duration
	f.limiter = ratelimit.NewWithClock(f.cfg.Delay,
		func() time.Time { return clock },
		func(_ context.Context, d time.Duration) error {
			slept = append(slept, d)
			clock = clock.Add(d)
			return nil
		})
	return &slept
}

func TestFetchAllSpacesRequests(t *testing.T) {
	site := newFakeSite(t, "")
	f := newTestFetcher(t, site, t.TempDir(), false)
	slept := useFakeClock(f)
	if _, err := f.FetchAll(context.Background(), []string{"/a.html", "/b.html", "/c.html"}); err != nil {
		t.Fatal(err)
	}
	if n := len(site.paths()); n != 4 { // robots.txt + 3 pages
		t.Fatalf("requests = %d, want 4", n)
	}
	// Every request after the first waits for the configured delay.
	want := []time.Duration{f.cfg.Delay, f.cfg.Delay, f.cfg.Delay}
	if !slices.Equal(*slept, want) {
		t.Errorf("waits = %v, want %v", *slept, want)
	}
}

func TestFetchAllUsesLongerCrawlDelay(t *testing.T) {
	site := newFakeSite(t, "User-agent: *\nCrawl-delay: 0.1\n")
	f := newTestFetcher(t, site, t.TempDir(), false)
	slept := useFakeClock(f)
	if _, err := f.FetchAll(context.Background(), []string{"/a.html", "/b.html"}); err != nil {
		t.Fatal(err)
	}
	// The first page's slot was reserved before robots.txt was read, so the
	// crawl-delay applies from the second page on.
	want := []time.Duration{f.cfg.Delay, 100 * time.Millisecond}
	if !slices.Equal(*slept, want) {
		t.Errorf("waits = %v, want %v", *slept, want)
	}
}

func TestFetchAllRetriesTransientErrors(t *testing.T) {
	site := newFakeSite(t, "")
	site.failures["/flaky.html"] = 2
	site.failures["/down.html"] = 10
	stats, err := newTestFetcher(t, site, t.TempDir(), false).FetchAll(context.Background(),
		[]string{"/flaky.html", "/down.html", "/missing.html"})
	if err == nil {
		t.Fatal("want an error for the pages that failed")
	}
	if stats != (Stats{Fetched: 1, Failed: 2}) {
		t.Errorf("stats = %+v", stats)
	}
	count := map[string]int{}
	for _, p := range site.paths() {
		count[p]++
	}
	if count["/flaky.html"] != 3 || count["/down.html"] != 3 || count["/missing.html"] != 1 {
		t.Errorf("attempts = %v; want 3 for 503s (1 + 2 retries) and 1 for 404", count)
	}
}

func TestFetchAllStopsWhenRobotsUnavailable(t *testing.T) {
	site := newFakeSite(t, "500")
	stats, err := newTestFetcher(t, site, t.TempDir(), false).FetchAll(context.Background(), []string{"/a.html"})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Disallowed != 1 {
		t.Errorf("stats = %+v, want the page disallowed", stats)
	}
	for _, p := range site.paths() {
		if p == "/a.html" {
			t.Error("page fetched although robots.txt was unavailable")
		}
	}
}

func TestFetchAllRejectsOtherHosts(t *testing.T) {
	site := newFakeSite(t, "")
	stats, err := newTestFetcher(t, site, t.TempDir(), false).FetchAll(context.Background(), []string{"https://example.com/x.html"})
	if err == nil || stats.Failed != 1 || len(site.paths()) != 0 {
		t.Errorf("stats %+v, err %v, requests %q", stats, err, site.paths())
	}
}

func TestRobots(t *testing.T) {
	body := `# comment
User-agent: otherbot
Disallow: /

User-agent: *
Disallow: /private/
Allow: /private/public.html
Disallow: /*.pdf$
Crawl-delay: 5

User-agent: marianmap-ingest
User-agent: someone-else
Disallow: /only-us/
`
	ours := ParseRobots(strings.NewReader(body), AgentToken)
	if ours.Allowed("/only-us/x") || !ours.Allowed("/private/x") {
		t.Error("specific group should replace the * group")
	}

	generic := ParseRobots(strings.NewReader(body), "somebot")
	tests := map[string]bool{
		"/":                    true,
		"/private/x.html":      false,
		"/private/public.html": true,
		"/docs/a.pdf":          false,
		"/docs/a.pdf?x=1":      true,
		"/marian/index.html":   true,
	}
	for path, want := range tests {
		if got := generic.Allowed(path); got != want {
			t.Errorf("Allowed(%q) = %v, want %v", path, got, want)
		}
	}
	if generic.CrawlDelay != 5*time.Second {
		t.Errorf("crawl delay = %v", generic.CrawlDelay)
	}
	if !AllowAll.Allowed("/x") || DisallowAll.Allowed("/x") {
		t.Error("AllowAll/DisallowAll")
	}
}
