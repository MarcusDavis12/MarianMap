// Package scrapetest installs the synthetic list-page fixtures from
// internal/scrape/testdata into a cache directory, laid out the way the
// fetch command writes real pages, for tests of the parsing and loading
// pipeline.
package scrapetest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/marcusdavis12/marianmap/api/internal/scrape"
)

// fixtures pairs each fixture file with the source it stands in for. The
// order mirrors scrape.Sources: category lists first, then century lists.
var fixtures = []struct {
	file   string
	source scrape.Source
}{
	{"vatican.html", scrape.Source{Name: "vatican", Path: "/marian_apparitions/approved_apparitions/index.html", StatusHint: scrape.StatusVatican}},
	{"bishop.html", scrape.Source{Name: "bishop", Path: "/marian_apparitions/approved_apparitions/bishop.html", StatusHint: scrape.StatusBishop}},
	{"coptic.html", scrape.Source{Name: "coptic", Path: "/marian_apparitions/approved_apparitions/coptic.html", StatusHint: scrape.StatusCoptic}},
	{"traditional.html", scrape.Source{Name: "traditional", Path: "/marian_apparitions/approved_apparitions/traditional.html", StatusHint: scrape.StatusTraditional}},
	{"20th_century.html", scrape.Source{Name: "20th-century", Path: "/marian_apparitions/apparitions_by_century/20th_century.html"}},
}

// Dir returns the absolute path of the fixture directory.
func Dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "testdata")
}

// Install copies every fixture into cacheDir at the path the fetch command
// would cache its source at, and returns those sources in load order.
func Install(t testing.TB, cacheDir string) []scrape.Source {
	t.Helper()
	sources := make([]scrape.Source, 0, len(fixtures))
	for _, f := range fixtures {
		data, err := os.ReadFile(filepath.Join(Dir(), f.file))
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		dst := scrape.CachePath(cacheDir, f.source.Path)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
		sources = append(sources, f.source)
	}
	return sources
}
