package scrape

import (
	"regexp"
	"strings"
)

// reVisionarySep splits a visionaries cell on commas, semicolons, slashes,
// ampersands, line breaks and the word "and" (including a serial ", and").
var reVisionarySep = regexp.MustCompile(`(?i)\s*(?:[,;/&\n]|\band\b)\s*`)

// noVisionary lists folded cell values meaning "nobody recorded".
var noVisionary = map[string]bool{
	"": true, "-": true, "--": true, "n/a": true, "na": true, "none": true,
	"unknown": true, "?": true, "not known": true,
}

// SplitVisionaries turns a visionaries cell into a list of names, trimmed,
// de-duplicated (case-insensitively, keeping the first spelling) and in
// source order. It always returns a non-nil slice, as the database column is
// NOT NULL.
func SplitVisionaries(cell string) []string {
	out := []string{}
	if noVisionary[foldKey(cell)] {
		return out
	}
	seen := map[string]bool{}
	for _, part := range reVisionarySep.Split(cell, -1) {
		name := strings.Trim(CleanText(part), " .")
		key := foldKey(name)
		if noVisionary[key] || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	return out
}
