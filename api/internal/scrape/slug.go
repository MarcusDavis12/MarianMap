package scrape

import (
	"strconv"
	"strings"
)

// maxSlugBase caps the text part of a slug so URLs stay readable.
const maxSlugBase = 60

// Slugify returns a URL-safe form of s: ASCII-folded, lower case, with every
// run of other characters replaced by a single hyphen. "Notre-Dame de
// Pontmain" -> "notre-dame-de-pontmain".
func Slugify(s string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(ASCIIFold(s)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if hyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			hyphen = false
			continue
		}
		hyphen = true
	}
	out := b.String()
	if len(out) > maxSlugBase {
		out = strings.TrimRight(out[:maxSlugBase], "-")
	}
	return out
}

// BaseSlug is the preferred slug for an apparition: its place (or, failing
// that, its title) and start year, e.g. "lourdes-1858". It matches the slugs
// of the built-in seed data, so ingesting updates those rows in place.
func BaseSlug(place, title string, startYear int) string {
	name := Slugify(place)
	if name == "" {
		name = Slugify(title)
	}
	if name == "" {
		name = "apparition"
	}
	return name + "-" + strconv.Itoa(startYear)
}

// AssignSlugs sets a unique Slug on every apparition. Apparitions whose base
// slugs collide (the same place name and year in different countries, or
// different apparitions at one place in one year) are disambiguated by
// appending the country code, then a counter. The result depends only on
// the set of apparitions, not on the order of the input, so reloading the
// same pages always yields the same slugs. The slice is sorted by Key.
func AssignSlugs(apps []Apparition) {
	sortByKey(apps)

	groups := map[string][]int{}
	for i := range apps {
		base := BaseSlug(apps[i].Place, apps[i].Title, apps[i].StartYear)
		groups[base] = append(groups[base], i)
	}

	used := map[string]bool{}
	for i := range apps {
		base := BaseSlug(apps[i].Place, apps[i].Title, apps[i].StartYear)
		slug := base
		if len(groups[base]) > 1 {
			if cc := strings.ToLower(apps[i].CountryCode); cc != "" {
				slug = base + "-" + cc
			}
		}
		for n := 2; used[slug]; n++ {
			slug = base + "-" + strconv.Itoa(n)
		}
		used[slug] = true
		apps[i].Slug = slug
	}
}
