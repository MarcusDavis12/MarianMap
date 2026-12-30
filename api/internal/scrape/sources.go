package scrape

import (
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// DefaultBaseURL is the site the source paths are relative to. The ingest CLI
// lets it be overridden (flag or env) so tests can point at a fake server.
const DefaultBaseURL = "https://www.miraclehunter.com"

// Source is one list page to download and parse.
type Source struct {
	// Name identifies the list in logs.
	Name string
	// Path is the page's path relative to the base URL.
	Path string
	// StatusHint is the approval status every row on the page has, for lists
	// that are organised by status and may not repeat it per row (e.g. the
	// Vatican-approved list). Empty for mixed lists such as the century
	// lists, whose rows are classified from their own status column.
	StatusHint string
	// FirstYear and LastYear are the years the page covers, used for rows
	// that have no date of their own. Zero means such rows are skipped.
	FirstYear, LastYear int
}

// Sources lists the Miracle Hunter pages the ingest CLI fetches and loads,
// taken from the site's own navigation menu (checked 2026-12-30). Category
// lists come before the year lists so that, when the same apparition appears
// on several pages, the more specific page is seen first.
//
// The 1900-present list lives under "unapproved_apparitions" but covers every
// status. approved_apparitions/index.html is an older copy of the same list
// with uncorrected dates and places, so it is left out: loading both would
// create duplicates.
var Sources = []Source{
	{Name: "vatican", Path: "/marian_apparitions/approved_apparitions/vatican.html", StatusHint: "vatican"},
	{Name: "bishop", Path: "/marian_apparitions/approved_apparitions/bishop.html", StatusHint: "bishop"},
	{Name: "faith-expression", Path: "/marian_apparitions/approved_apparitions/faith-expression.html", StatusHint: "faith_expression"},
	{Name: "coptic", Path: "/marian_apparitions/approved_apparitions/coptic.html", StatusHint: "coptic"},
	{Name: "traditional", Path: "/marian_apparitions/approved_apparitions/traditional.html", StatusHint: "traditional"},
	{Name: "40-999", Path: "/marian_apparitions/approved_apparitions/apparitions_0040-0999.html"},
	{Name: "1000-1099", Path: "/marian_apparitions/approved_apparitions/apparitions_1000-1099.html", FirstYear: 1000, LastYear: 1099},
	{Name: "1100-1199", Path: "/marian_apparitions/approved_apparitions/apparitions_1100-1199.html", FirstYear: 1100, LastYear: 1199},
	{Name: "1200-1299", Path: "/marian_apparitions/approved_apparitions/apparitions_1200-1299.html", FirstYear: 1200, LastYear: 1299},
	{Name: "1300-1399", Path: "/marian_apparitions/approved_apparitions/apparitions_1300-1399.html", FirstYear: 1300, LastYear: 1399},
	{Name: "1400-1499", Path: "/marian_apparitions/approved_apparitions/apparitions_1400-1499.html", FirstYear: 1400, LastYear: 1499},
	{Name: "1500-1599", Path: "/marian_apparitions/approved_apparitions/apparitions_1500-1599.html", FirstYear: 1500, LastYear: 1599},
	{Name: "1600-1699", Path: "/marian_apparitions/approved_apparitions/apparitions_1600-1699.html", FirstYear: 1600, LastYear: 1699},
	{Name: "1700-1799", Path: "/marian_apparitions/approved_apparitions/apparitions_1700-1799.html", FirstYear: 1700, LastYear: 1799},
	{Name: "1800-1899", Path: "/marian_apparitions/approved_apparitions/apparitions_1800-1899.html", FirstYear: 1800, LastYear: 1899},
	{Name: "1900-present", Path: "/marian_apparitions/unapproved_apparitions/index.html"},
}

// URL returns the absolute URL of the source relative to base.
func (s Source) URL(base string) (string, error) {
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(s.Path)
	if err != nil {
		return "", err
	}
	return b.ResolveReference(ref).String(), nil
}

// CachePath maps a URL path to the file it is cached in under dir. The
// layout mirrors the site (dir/marian_apparitions/.../index.html), so cached
// pages are easy to find and open by hand. A path ending in "/" is stored as
// index.html. Path traversal is impossible: the path is cleaned as an
// absolute path before being joined.
func CachePath(dir, urlPath string) string {
	p := path.Clean("/" + urlPath)
	if strings.HasSuffix(urlPath, "/") || p == "/" {
		p = path.Join(p, "index.html")
	}
	return filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, "/")))
}
