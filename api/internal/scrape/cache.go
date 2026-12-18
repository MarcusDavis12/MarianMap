package scrape

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Result is the outcome of parsing every cached source page.
type Result struct {
	Apparitions []Apparition // merged, with unique slugs, sorted by Key
	Pages       int          // pages found in the cache and parsed
	Rows        int          // data rows read before normalizing and merging
	Warnings    []string     // skipped rows, missing pages and unknown layouts
}

// ParseCache reads the cached copy of each source from dir (as written by
// the fetch command, see CachePath), parses and normalizes every row, and
// merges duplicates. Missing pages and unusable rows become warnings rather
// than errors, so one bad page does not stop a load. baseURL is the site the
// pages were fetched from; it is used to build source URLs.
func ParseCache(dir, baseURL string, sources []Source, currentYear int) (Result, error) {
	var res Result
	var all []Apparition
	for _, src := range sources {
		pageURL, err := src.URL(baseURL)
		if err != nil {
			return Result{}, fmt.Errorf("scrape: source %s: %w", src.Name, err)
		}
		path := CachePath(dir, src.Path)
		f, err := os.Open(path)
		if errors.Is(err, fs.ErrNotExist) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: not cached at %s (run `ingest fetch`)", src.Name, path))
			continue
		}
		if err != nil {
			return Result{}, fmt.Errorf("scrape: %w", err)
		}
		page, err := ParseList(f, pageURL)
		_ = f.Close() // read-only; a close error cannot lose data
		if err != nil {
			return Result{}, err
		}
		res.Pages++
		res.Rows += len(page.Rows)
		res.Warnings = append(res.Warnings, page.Warnings...)
		for _, row := range page.Rows {
			a, err := Normalize(row, src, currentYear)
			if err != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", row.Where(), err))
				continue
			}
			all = append(all, a)
		}
	}
	res.Apparitions = Merge(all)
	for _, a := range res.Apparitions {
		if a.CountryCode == "" {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: unknown country %q, stored without a code (add it to country.go)", a.Slug, a.Country))
		}
	}
	return res, nil
}
