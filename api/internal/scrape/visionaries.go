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
	"unknown": true, "?": true, "not known": true, "n.a.": true, "n.a": true,
}

var (
	// reAside matches a remark in parentheses: an age, life dates
	// ("(1878-1903)"), an occupation or a cross-reference.
	reAside = regexp.MustCompile(`\([^()]*\)?`)
	// reThousands matches the comma in "200,000", which separates nothing.
	reThousands = regexp.MustCompile(`(\d),(\d{3})\b`)
	// reDashNote matches a description after a dash: "Jean - shepherd".
	reDashNote = regexp.MustCompile(`\s-\s\p{Ll}.*$`)
	// reLowerStart matches a part that starts in lower case or with an
	// article, which after a name is a description of that person.
	reLowerStart = regexp.MustCompile(`^(?:\p{Ll}|(?:A|An|The)\s\p{Ll})`)
	reUpperStart = regexp.MustCompile(`^\p{Lu}`)
	reLetter     = regexp.MustCompile(`\p{L}`)
)

// religiousOrders and other post-nominals follow a comma without being names.
var religiousOrders = map[string]bool{
	"sj": true, "op": true, "ofm": true, "osb": true, "ocd": true, "solt": true,
	"ofmcap": true, "ocarm": true, "cssr": true, "sdb": true, "omi": true, "cp": true, "jr": true,
}

// maxNameLen is the longest text kept as one visionary; longer text is prose.
const maxNameLen = 80

// SplitVisionaries turns a visionaries cell into a list of names, trimmed,
// de-duplicated (case-insensitively, keeping the first spelling) and in
// source order. Remarks in parentheses and descriptions that follow a name ("Simone,
// a blind beggar") are dropped; a description standing alone ("two
// shepherdesses") is kept. It always returns a non-nil slice, as the database
// column is NOT NULL.
func SplitVisionaries(cell string) []string {
	out := []string{}
	if noVisionary[foldKey(cell)] {
		return out
	}
	cell = reThousands.ReplaceAllString(reAside.ReplaceAllString(cell, " "), "$1$2")
	seen := map[string]bool{}
	afterName := false
	for _, part := range reVisionarySep.Split(cell, -1) {
		name := strings.Trim(reDashNote.ReplaceAllString(CleanText(part), ""), " .()-:")
		key := foldKey(name)
		if noVisionary[key] || seen[key] || !reLetter.MatchString(name) || len(name) > maxNameLen ||
			religiousOrders[strings.ReplaceAll(key, ".", "")] || (afterName && reLowerStart.MatchString(name)) {
			continue
		}
		seen[key] = true
		afterName = reUpperStart.MatchString(name) && !reLowerStart.MatchString(name)
		out = append(out, name)
	}
	return out
}
