package scrape

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Years is the normalized span of an apparition. End is nil for a single
// year (matching the contract: a null end_year means "same as start").
type Years struct {
	Start int
	End   *int
}

var (
	reCentury    = regexp.MustCompile(`\b(\d{1,2})(?:st|nd|rd|th)? ?c(?:entury\b|\.)`)
	reBareYear   = regexp.MustCompile(`^(?:c\.?|ca\.?|circa)?\s*(\d{2})\s*\??$`)
	reDecade     = regexp.MustCompile(`\b(\d{3,4})'?s\b`)
	reNumber     = regexp.MustCompile(`\d+`)
	reADBefore   = regexp.MustCompile(`(?:^|[^a-z])a\.?\s?d\.?\s*$`)
	reADAfter    = regexp.MustCompile(`^\s*a\.?\s?d\.?(?:[^a-z]|$)`)
	reBC         = regexp.MustCompile(`\d\s*(?:b\.?\s?c\.?(?:e\.?)?)(?:[^a-z]|$)`)
	reRangeJoin  = regexp.MustCompile(`^\s*(?:-|to|until|through|thru)\s*$`)
	reOngoing    = regexp.MustCompile(`\b(?:present|today|ongoing|now|continuing)\b`)
	dashReplacer = strings.NewReplacer("\u2013", "-", "\u2014", "-", "\u2012", "-", "\u2212", "-", "\u2010", "-")
)

// ErrNoYear is returned by ParseYears when the text contains no year.
var ErrNoYear = errors.New("no year found")

// ParseYears extracts the first and last year from a free-form date string
// as written on the source pages. currentYear resolves open-ended ranges
// ("1981-present"), so it should be the year the data is loaded.
//
// Supported forms include:
//
//	"1858"                     -> 1858
//	"c. 1600", "circa 1600?"   -> 1600
//	"May 13 - Oct 13, 1917"    -> 1917 (day numbers are ignored)
//	"1945-1959", "1945–59"     -> 1945..1959
//	"1981-present"             -> 1981..currentYear
//	"AD 40", "40 A.D."         -> 40
//	"17th century", "17 c."    -> 1601..1700
//	"40", "ca. 48"             -> 40, 48 (only as the whole text)
//	"1600s" / "1950s"          -> 1600..1699 / 1950..1959
//
// Otherwise numbers of one or two digits count as years only when marked AD or
// when they abbreviate the end of a range ("1945-59"); if not, they are taken
// to be days of the month. BC dates are rejected.
func ParseYears(text string, currentYear int) (Years, error) {
	t := dashReplacer.Replace(foldKey(text))
	if t == "" {
		return Years{}, ErrNoYear
	}
	if reBC.MatchString(t) {
		return Years{}, fmt.Errorf("BC dates are not supported: %q", text)
	}

	if m := reBareYear.FindStringSubmatch(t); m != nil {
		y, _ := strconv.Atoi(m[1])
		return Years{Start: y}, nil
	}

	var years []int
	add := func(ys ...int) { years = append(years, ys...) }

	// Centuries and decades are expanded first and blanked out so their
	// digits are not read again as plain numbers.
	t = reCentury.ReplaceAllStringFunc(t, func(m string) string {
		n, _ := strconv.Atoi(reCentury.FindStringSubmatch(m)[1])
		add((n-1)*100+1, n*100)
		return strings.Repeat(" ", len(m))
	})
	t = reDecade.ReplaceAllStringFunc(t, func(m string) string {
		y, _ := strconv.Atoi(reDecade.FindStringSubmatch(m)[1])
		if y%100 == 0 {
			add(y, y+99)
		} else {
			add(y, y+9)
		}
		return strings.Repeat(" ", len(m))
	})

	prevYear, prevEnd := 0, -1 // last full year read and where it ended
	for _, loc := range reNumber.FindAllStringIndex(t, -1) {
		digits := t[loc[0]:loc[1]]
		n, err := strconv.Atoi(digits)
		if err != nil {
			continue
		}
		before, after := t[:loc[0]], t[loc[1]:]
		switch {
		case len(digits) >= 3 && len(digits) <= 4:
			add(n)
			prevYear, prevEnd = n, loc[1]
		case len(digits) <= 2 && (reADBefore.MatchString(before) || reADAfter.MatchString(after)):
			add(n)
			prevYear, prevEnd = n, loc[1]
		case len(digits) <= 2 && prevYear >= 100 && prevEnd >= 0 && reRangeJoin.MatchString(t[prevEnd:loc[0]]):
			// "1945-59": complete the abbreviated year from the previous one.
			mod := 100
			if len(digits) == 1 {
				mod = 10
			}
			y := prevYear - prevYear%mod + n
			if y < prevYear {
				y += mod
			}
			add(y)
		}
	}
	if reOngoing.MatchString(t) && len(years) > 0 {
		add(currentYear)
	}
	if len(years) == 0 {
		return Years{}, ErrNoYear
	}

	lo, hi := years[0], years[0]
	for _, y := range years[1:] {
		lo, hi = min(lo, y), max(hi, y)
	}
	out := Years{Start: lo}
	if hi != lo {
		out.End = &hi
	}
	return out, nil
}
