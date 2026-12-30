package scrape

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Apparition is a normalized apparition, ready to be upserted. Field names
// and JSON tags follow the API contract; empty strings stand for NULL.
// Summary is deliberately absent: descriptive text is never copied from the
// source (see the README's attribution section).
type Apparition struct {
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	StartYear      int      `json:"startYear"`
	EndYear        *int     `json:"endYear"`
	DateText       string   `json:"dateText,omitempty"`
	Place          string   `json:"place"`
	Region         string   `json:"region,omitempty"`
	Country        string   `json:"country"`
	CountryCode    string   `json:"countryCode,omitempty"`
	Visionaries    []string `json:"visionaries"`
	ApprovalStatus string   `json:"approvalStatus"`
	ApprovalNote   string   `json:"approvalNote,omitempty"`
	SourceURL      string   `json:"sourceUrl"`

	// Key identifies the apparition across lists: folded place, country and
	// start year. Two rows with the same Key are merged.
	Key string `json:"-"`
	// Lists names the source lists the apparition was found on.
	Lists []string `json:"lists"`

	titleFromPlace bool // Title was derived from Place (no title column)
	hasDetailURL   bool // SourceURL is the apparition's own page
	fromCard       bool // read from an approval list's card
}

// Normalize converts a parsed row from src into an Apparition. currentYear
// resolves open-ended date ranges. It returns an error describing why the row
// cannot be used (no year, no country); callers log it and skip the row.
func Normalize(row Row, src Source, currentYear int) (Apparition, error) {
	dateText := row.Cells[FieldDate]
	years, err := ParseYears(dateText, currentYear)
	undated := dateText == "" && src.FirstYear > 0
	if undated {
		// All that is known is that the site lists it among these years.
		last := src.LastYear
		years, err = Years{Start: src.FirstYear, End: &last}, nil
	}
	if err != nil {
		return Apparition{}, fmt.Errorf("date %q: %w", dateText, err)
	}

	place, region, country, err := splitLocation(row.Cells[FieldPlace], row.Cells[FieldCountry])
	if err != nil {
		return Apparition{}, err
	}
	title := row.Cells[FieldTitle]
	a := Apparition{
		Title:       title,
		StartYear:   years.Start,
		EndYear:     years.End,
		DateText:    dateText,
		Visionaries: SplitVisionaries(row.Cells[FieldVisionaries]),
		Lists:       []string{src.Name},
		fromCard:    row.Card,
	}
	if place == "" {
		// No place column: the title is the only name we have.
		place = title
	}
	if place == "" {
		// Only a country is given ("India").
		place = country
	}
	if a.Title == "" {
		a.Title, a.titleFromPlace = place, true
	}

	c, nation, known := ResolveCountry(place, country)
	switch {
	case known:
		a.Country, a.CountryCode = c.Name, c.Code
		if region == "" {
			region = nation
		}
	case country != "":
		a.Country = country // unknown name: keep it, leave the code empty
	default:
		return Apparition{}, errors.New("no country found (add a Country column alias or a country to the location)")
	}
	if foldKey(region) == foldKey(place) || foldKey(region) == foldKey(a.Country) {
		region = ""
	}
	a.Place, a.Region = place, region

	rawStatus := row.Cells[FieldStatus]
	a.ApprovalStatus = NormalizeStatus(rawStatus, src.StatusHint)
	if row.Card && IsStatus(src.StatusHint) {
		// The approval lists are the authority on what was approved; a card's
		// note only says by whom ("Pope Clement IX authorized the cult").
		a.ApprovalStatus = src.StatusHint
	}
	a.ApprovalNote = truncate(rawStatus, maxNoteLen)

	a.SourceURL, a.hasDetailURL = row.DetailURL, row.DetailURL != ""
	if a.SourceURL == "" {
		a.SourceURL = row.PageURL
	}

	countryKeyPart := a.CountryCode
	if countryKeyPart == "" {
		countryKeyPart = Slugify(a.Country)
	}
	a.Key = Slugify(a.Place) + "|" + countryKeyPart + "|" + strconv.Itoa(a.StartYear)
	if undated {
		// Sharing a place and a century does not make two apparitions one.
		a.Key += "|" + Slugify(a.Title+" "+strings.Join(a.Visionaries, " "))
	}
	return a, nil
}

// truncate shortens s to at most n runes, ending at a word with an ellipsis.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	cut := string(r[:n-1])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;-") + "…"
}

// splitLocation separates a location cell into place, region and country.
// Parentheses count as commas: "Kibeho (Rwanda)" is "Kibeho, Rwanda". With a
// separate country column the cell holds "Place" or "Place, Region" (a
// trailing copy of the country is dropped). Without one, the country is, in
// this order: the last part that is a country's name; the end of a part
// ("Texas USA"); or the country of a part that is a known region ("Tuscany"),
// which is then also kept.
func splitLocation(location, countryCell string) (place, region, country string, err error) {
	country = CleanText(countryCell)
	parts := locationParts(location)

	if country != "" {
		if n := len(parts); n > 1 && countryKey(parts[n-1]) == countryKey(country) {
			parts = parts[:n-1]
		}
	} else {
		parts, country = extractCountry(parts)
	}
	if len(parts) == 0 {
		if country == "" {
			return "", "", "", errors.New("missing place")
		}
		return "", "", country, nil
	}
	return parts[0], strings.Join(parts[1:], ", "), country, nil
}

// reLocationSep splits a location. A slash separates only inside parentheses
// ("Campania/Italy"); elsewhere it joins two names of one place.
var (
	reLocationSep = regexp.MustCompile(`[,()]`)
	reInnerSlash  = regexp.MustCompile(`\(([^()/]*)/([^()/]*)\)`)
	reDiocese     = regexp.MustCompile(`(?i)^(?:arch)?diocese of\b`)
)

func locationParts(location string) []string {
	location = reInnerSlash.ReplaceAllString(CleanText(location), "($1,$2)")
	var parts []string
	for _, p := range reLocationSep.Split(location, -1) {
		p = strings.Trim(CleanText(p), " /-‚")
		if strings.Count(p, ".") == 1 {
			p = strings.TrimSuffix(p, ".")
		}
		if p == "" || reDiocese.MatchString(p) {
			continue
		}
		parts = append(parts, fixCapitals(p))
	}
	return parts
}

// extractCountry finds the country among parts and removes it, unless it was
// implied by a region.
func extractCountry(parts []string) (rest []string, country string) {
	for i := len(parts) - 1; i >= 0; i-- {
		if _, ok := LookupCountry(parts[i]); ok {
			return slices.Concat(parts[:i], parts[i+1:]), parts[i]
		}
	}
	for i := len(parts) - 1; i >= 0; i-- {
		words := strings.Fields(strings.ReplaceAll(parts[i], " - ", " "))
		for n := min(2, len(words)-1); n > 0; n-- {
			name := strings.Join(words[len(words)-n:], " ")
			if _, ok := LookupCountry(name); ok {
				rest = slices.Clone(parts)
				rest[i] = strings.Join(words[:len(words)-n], " ")
				return rest, name
			}
		}
	}
	for i := len(parts) - 1; i >= 0; i-- {
		if c, ok := regionCountry(parts[i]); ok {
			return parts, c
		}
	}
	return parts, ""
}

// smallWords stay lower case inside place names.
var smallWords = map[string]bool{
	"de": true, "di": true, "del": true, "della": true, "do": true, "da": true, "la": true, "le": true,
	"al": true, "sul": true, "sur": true, "in": true, "of": true, "near": true, "el": true, "y": true,
}

// reLongWord tells a name from initials such as "U.S.A.".
var reLongWord = regexp.MustCompile(`\p{L}{3}`)

// fixCapitals rewrites a name typed in capitals ("PALMA DE MALLORCA") in
// normal case. Short names are left alone, as they may be codes ("USA").
func fixCapitals(s string) string {
	if len([]rune(s)) < 3 || s != strings.ToUpper(s) || !reLongWord.MatchString(s) {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		if i > 0 && smallWords[w] {
			continue
		}
		r := []rune(w)
		start := true
		for j := range r {
			if start && unicode.IsLetter(r[j]) {
				r[j], start = unicode.ToUpper(r[j]), false
			} else if r[j] == '-' || r[j] == '.' {
				start = true
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// Merge combines records of the same apparition and returns one record per
// apparition, with unique slugs. Two records are the same apparition when
// they come from different lists and share a Key, link to the same apparition
// page with nearly the same year (samePage) or name the same person
// (sameSeer). Within one list the site does report separate apparitions at one
// place in one year, so there a shared Key counts only if the visionaries do
// not tell them apart.
//
// When records disagree it keeps the most specific approval status (with its
// note), a real title over one derived from the place, a link to the
// apparition's own page over a list page, the longest date text, the latest
// end year, and the union of visionaries (or those of the approval list).
func Merge(apps []Apparition) []Apparition {
	byKey := map[string][]int{}
	byPage := map[string][]int{}
	var out []Apparition
	for _, a := range apps {
		page := ""
		if u, err := url.Parse(a.SourceURL); err == nil && a.hasDetailURL && isApparitionPage(u) {
			page = a.SourceURL
		}
		match := -1
		for _, i := range byPage[page] {
			if page != "" && samePage(out[i], a) {
				match = i
				break
			}
		}
		if match < 0 {
			for _, i := range byKey[a.Key] {
				if !shareAny(out[i].Lists, a.Lists) || sameVisionaries(out[i].Visionaries, a.Visionaries) {
					match = i
					break
				}
			}
		}
		if match < 0 {
			match = slices.IndexFunc(out, func(o Apparition) bool { return sameSeer(o, a) })
		}
		if match < 0 {
			match = len(out)
			a.Visionaries = slices.Clone(a.Visionaries)
			a.Lists = slices.Clone(a.Lists)
			out = append(out, a)
		} else {
			out[match].absorb(a)
		}
		if !slices.Contains(byKey[a.Key], match) {
			byKey[a.Key] = append(byKey[a.Key], match)
		}
		if page != "" && !slices.Contains(byPage[page], match) {
			byPage[page] = append(byPage[page], match)
		}
	}
	AssignSlugs(out)
	return out
}

// samePage decides whether two records linking to the same apparition page
// are one apparition: they must be on different lists, in one country and at
// most a year apart (the lists sometimes disagree by a year).
func samePage(a, b Apparition) bool {
	d := a.StartYear - b.StartYear
	return !shareAny(a.Lists, b.Lists) && a.CountryCode == b.CountryCode && d >= -1 && d <= 1
}

// sameSeer decides whether an approval list's card and a row of another list
// are one apparition despite different spellings of the place ("Bruxelles",
// "Brussels"): both name the same person, in one country, at most two years
// apart or with one starting during the other. Only full names count, not
// descriptions such as "two children".
func sameSeer(a, b Apparition) bool {
	d := a.StartYear - b.StartYear
	near := d >= -2 && d <= 2 || a.covers(b.StartYear) || b.covers(a.StartYear)
	if a.fromCard == b.fromCard || shareAny(a.Lists, b.Lists) || a.CountryCode != b.CountryCode || !near {
		return false
	}
	return slices.ContainsFunc(a.Visionaries, func(v string) bool {
		return reFullName.MatchString(v) && slices.ContainsFunc(b.Visionaries, func(w string) bool { return foldKey(v) == foldKey(w) })
	})
}

func (a Apparition) covers(year int) bool {
	return a.EndYear != nil && year >= a.StartYear && year <= *a.EndYear
}

var reFullName = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s\S+)*\s\p{Lu}`)

func shareAny(a, b []string) bool {
	return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
}

// sameVisionaries reports whether two lists name a common visionary, or one
// of them names nobody.
func sameVisionaries(a, b []string) bool {
	return len(a) == 0 || len(b) == 0 || slices.ContainsFunc(a, func(v string) bool {
		return slices.ContainsFunc(b, func(w string) bool { return foldKey(v) == foldKey(w) })
	})
}

func (a *Apparition) absorb(b Apparition) {
	if statusRank(b.ApprovalStatus) < statusRank(a.ApprovalStatus) {
		a.ApprovalStatus, a.ApprovalNote = b.ApprovalStatus, b.ApprovalNote
	} else if a.ApprovalNote == "" && b.ApprovalStatus == a.ApprovalStatus {
		a.ApprovalNote = b.ApprovalNote
	}
	if a.titleFromPlace && !b.titleFromPlace {
		a.Title, a.titleFromPlace = b.Title, false
	}
	if !a.hasDetailURL && b.hasDetailURL {
		a.SourceURL, a.hasDetailURL = b.SourceURL, true
	}
	if len(b.DateText) > len(a.DateText) {
		a.DateText = b.DateText
	}
	if b.EndYear != nil && (a.EndYear == nil || *b.EndYear > *a.EndYear) {
		end := *b.EndYear
		a.EndYear = &end
	}
	if a.Region == "" {
		a.Region = b.Region
	}
	// The lists spell many names differently. An approval list's card is the
	// more careful record, so its names stand alone; otherwise combine them.
	if b.fromCard && !a.fromCard && len(b.Visionaries) > 0 {
		a.Visionaries = slices.Clone(b.Visionaries)
	}
	keepOwn := a.fromCard && len(a.Visionaries) > 0
	a.fromCard = a.fromCard || b.fromCard
	for _, v := range b.Visionaries {
		if keepOwn {
			break
		}
		if !slices.ContainsFunc(a.Visionaries, func(w string) bool { return foldKey(w) == foldKey(v) }) {
			a.Visionaries = append(a.Visionaries, v)
		}
	}
	for _, l := range b.Lists {
		if !slices.Contains(a.Lists, l) {
			a.Lists = append(a.Lists, l)
		}
	}
}

// sortByKey orders apparitions by Key, which makes slug assignment
// independent of the order pages were read in. Records sharing a Key are
// ordered by title, then visionaries.
func sortByKey(apps []Apparition) {
	slices.SortStableFunc(apps, func(x, y Apparition) int {
		return cmp.Or(
			strings.Compare(x.Key, y.Key),
			strings.Compare(x.Title, y.Title),
			slices.Compare(x.Visionaries, y.Visionaries),
		)
	})
}
