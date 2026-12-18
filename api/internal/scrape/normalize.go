package scrape

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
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
}

// reParenthetical matches a trailing "(...)" in a location, often the
// country or region: "Lourdes (France)".
var reParenthetical = regexp.MustCompile(`^(.*?)\s*\(([^()]*)\)\s*$`)

// Normalize converts a parsed row from src into an Apparition. currentYear
// resolves open-ended date ranges. It returns an error describing why the row
// cannot be used (no year, no country); callers log it and skip the row.
func Normalize(row Row, src Source, currentYear int) (Apparition, error) {
	dateText := row.Cells[FieldDate]
	years, err := ParseYears(dateText, currentYear)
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
	}
	if place == "" {
		// No place column: the title is the only name we have.
		place = title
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
	a.Place, a.Region = place, region

	rawStatus := row.Cells[FieldStatus]
	a.ApprovalStatus = NormalizeStatus(rawStatus, src.StatusHint)
	a.ApprovalNote = rawStatus

	a.SourceURL, a.hasDetailURL = row.DetailURL, row.DetailURL != ""
	if a.SourceURL == "" {
		a.SourceURL = row.PageURL
	}

	countryKeyPart := a.CountryCode
	if countryKeyPart == "" {
		countryKeyPart = Slugify(a.Country)
	}
	a.Key = Slugify(a.Place) + "|" + countryKeyPart + "|" + strconv.Itoa(a.StartYear)
	return a, nil
}

// splitLocation separates a location cell into place, region and country.
// With a separate country column the cell holds "Place" or "Place, Region"
// (a trailing copy of the country is dropped). Without one, the last
// comma-separated part (or a trailing parenthetical) is taken as the country
// when it is a known country name.
func splitLocation(location, countryCell string) (place, region, country string, err error) {
	location, countryCell = CleanText(location), CleanText(countryCell)
	if m := reParenthetical.FindStringSubmatch(location); m != nil {
		location = m[1] + ", " + m[2]
	}
	var parts []string
	for p := range strings.SplitSeq(location, ",") {
		if p = CleanText(p); p != "" {
			parts = append(parts, p)
		}
	}

	country = countryCell
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		_, lastIsCountry := LookupCountry(last)
		sameAsColumn := country != "" && countryKey(last) == countryKey(country)
		if sameAsColumn || (country == "" && lastIsCountry) {
			country = last
			parts = parts[:len(parts)-1]
		}
	}
	if len(parts) == 0 {
		if country == "" {
			return "", "", "", errors.New("missing place")
		}
		return "", "", country, nil
	}
	return parts[0], strings.Join(parts[1:], ", "), country, nil
}

// Merge combines apparitions that share a Key (the same apparition listed
// on several pages) and returns one record per Key, with unique slugs. When
// records disagree it keeps the most specific approval status (with its
// note), a real title over one derived from the place, a link to the
// apparition's own page over a list page, the longest date text, the latest
// end year, and the union of visionaries.
func Merge(apps []Apparition) []Apparition {
	byKey := map[string]int{}
	var out []Apparition
	for _, a := range apps {
		i, seen := byKey[a.Key]
		if !seen {
			byKey[a.Key] = len(out)
			a.Visionaries = slices.Clone(a.Visionaries)
			a.Lists = slices.Clone(a.Lists)
			out = append(out, a)
			continue
		}
		out[i].absorb(a)
	}
	AssignSlugs(out)
	return out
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
	for _, v := range b.Visionaries {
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
// independent of the order pages were read in.
func sortByKey(apps []Apparition) {
	slices.SortStableFunc(apps, func(x, y Apparition) int { return strings.Compare(x.Key, y.Key) })
}
