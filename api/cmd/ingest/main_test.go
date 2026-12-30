package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcusdavis12/marianmap/api/internal/scrape"
	"github.com/marcusdavis12/marianmap/api/internal/scrape/scrapetest"
)

func noEnv(string) string { return "" }

// TestFetchThenDryRunLoad drives the CLI end to end without a database: it
// fetches the fixture pages from a fake site, then parses them with
// load --dry-run.
func TestFetchThenDryRunLoad(t *testing.T) {
	// Serve the fixtures at the paths of the sources they stand in for.
	staging := t.TempDir()
	scrapetest.Install(t, staging)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /admin/\n"))
			return
		}
		http.ServeFile(w, r, scrape.CachePath(staging, r.URL.Path))
	}))
	defer site.Close()

	cache := t.TempDir()
	var stderr bytes.Buffer
	err := run(context.Background(), []string{"fetch", "-base-url", site.URL, "-cache-dir", cache, "-delay", "1ms", "-retries", "0"},
		&bytes.Buffer{}, &stderr, noEnv)
	// Sources without a fixture 404, so the run reports failures but still
	// caches the pages that exist.
	if err == nil {
		t.Fatal("fetch: want an error for the sources that 404")
	}
	if _, statErr := os.Stat(scrape.CachePath(cache, "/marian_apparitions/approved_apparitions/vatican.html")); statErr != nil {
		t.Fatalf("vatican page not cached: %v\n%s", statErr, stderr.String())
	}

	var stdout bytes.Buffer
	stderr.Reset()
	if err := run(context.Background(), []string{"load", "-dry-run", "-cache-dir", cache, "-base-url", site.URL},
		&stdout, &stderr, noEnv); err != nil {
		t.Fatalf("load -dry-run: %v\n%s", err, stderr.String())
	}
	var apps []scrape.Apparition
	if err := json.Unmarshal(stdout.Bytes(), &apps); err != nil {
		t.Fatalf("dry-run output is not JSON: %v\n%s", err, stdout.String())
	}
	if len(apps) < 20 {
		t.Errorf("dry run printed %d apparitions, want the fixtures' 23", len(apps))
	}
	if !strings.Contains(stdout.String(), `"slug": "lourdes-1858"`) {
		t.Error("dry-run output lacks lourdes-1858")
	}
	if !strings.Contains(stderr.String(), "missing date") {
		t.Errorf("skipped rows not logged:\n%s", stderr.String())
	}
}

func TestLoadWithEmptyCacheFails(t *testing.T) {
	err := run(context.Background(), []string{"load", "-dry-run", "-cache-dir", t.TempDir()}, &bytes.Buffer{}, &bytes.Buffer{}, noEnv)
	if err == nil || !strings.Contains(err.Error(), "ingest fetch") {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchRefusesShortDelayAgainstRealSite(t *testing.T) {
	// Fails during flag validation, before any request is made.
	err := run(context.Background(), []string{"fetch", "-delay", "100ms", "-cache-dir", t.TempDir()}, &bytes.Buffer{}, &bytes.Buffer{}, noEnv)
	if err == nil || !strings.Contains(err.Error(), "-delay") {
		t.Fatalf("err = %v", err)
	}
}

func TestUnknownAndMissingCommand(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}} {
		if err := run(context.Background(), args, &bytes.Buffer{}, &bytes.Buffer{}, noEnv); err == nil {
			t.Errorf("run(%q) = nil, want error", args)
		}
	}
}

func TestLoadNeedsDatabaseURL(t *testing.T) {
	cache := t.TempDir()
	scrapetest.Install(t, cache)
	err := run(context.Background(), []string{"load", "-cache-dir", cache}, &bytes.Buffer{}, &bytes.Buffer{}, noEnv)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultCacheDirFindsRepoRoot(t *testing.T) {
	got := defaultCacheDir()
	root := filepath.Dir(filepath.Dir(got))
	if filepath.Base(got) != "raw" {
		t.Fatalf("defaultCacheDir() = %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "docker-compose.yml")); err != nil {
		t.Errorf("%q is not under the repository root: %v", got, err)
	}
}
