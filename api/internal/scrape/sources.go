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
}

// Sources lists the Miracle Hunter pages the ingest CLI fetches and loads.
//
// These paths are a best guess at the site's layout and have NOT been checked
// against the live site (the CLI was built without contacting it). After the
// first `ingest fetch`, compare them with the links on
// https://www.miraclehunter.com/marian_apparitions/index.html and correct any
// that 404. Category lists come before century lists so that, when the same
// apparition appears on several pages, the more specific page is seen first.
var Sources = []Source{
	{Name: "vatican", Path: "/marian_apparitions/approved_apparitions/index.html", StatusHint: "vatican"},
	{Name: "bishop", Path: "/marian_apparitions/approved_apparitions/bishop.html", StatusHint: "bishop"},
	{Name: "coptic", Path: "/marian_apparitions/approved_apparitions/coptic.html", StatusHint: "coptic"},
	{Name: "traditional", Path: "/marian_apparitions/approved_apparitions/traditional.html", StatusHint: "traditional"},
	{Name: "negative", Path: "/marian_apparitions/unapproved_apparitions/negative.html", StatusHint: "negative"},
	{Name: "no-decision", Path: "/marian_apparitions/unapproved_apparitions/index.html", StatusHint: "no_decision"},
	{Name: "before-1500", Path: "/marian_apparitions/apparitions_by_century/before_1500.html"},
	{Name: "16th-century", Path: "/marian_apparitions/apparitions_by_century/16th_century.html"},
	{Name: "17th-century", Path: "/marian_apparitions/apparitions_by_century/17th_century.html"},
	{Name: "18th-century", Path: "/marian_apparitions/apparitions_by_century/18th_century.html"},
	{Name: "19th-century", Path: "/marian_apparitions/apparitions_by_century/19th_century.html"},
	{Name: "20th-century", Path: "/marian_apparitions/apparitions_by_century/20th_century.html"},
	{Name: "21st-century", Path: "/marian_apparitions/apparitions_by_century/21st_century.html"},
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
