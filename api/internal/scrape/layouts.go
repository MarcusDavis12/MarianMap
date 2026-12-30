package scrape

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Besides tables with a header row (parse.go), the site uses two layouts:
//
//   - The approval lists (vatican.html, bishop.html, ...) give every
//     apparition its own small table, a "card": a heading such as
//     "Lourdes, France (1858)" followed by cells of the form "Label: value".
//   - The year lists before 1900 are one table without a header whose columns
//     are date, place and a description that may open with "Visionary:" and
//     "Title:" lines. The rest of the description is prose and is not read.

var (
	reCardFirst = regexp.MustCompile(`(?i)^first apparition\s*:\s*`)
	reCardLast  = regexp.MustCompile(`(?i)^last apparition\s*:\s*`)
	reCardTitle = regexp.MustCompile(`(?i)^title\s*:\s*`)
	reCardNote  = regexp.MustCompile(`(?i)^approved\s*:\s*`)
	reCardSeers = regexp.MustCompile(`(?i)^(?:visionar(?:y|ies)|seen by|witness(?:es)?)\s*:\s*`)

	// reHeadingYear matches the year that ends a card heading, with anything
	// after it: "(1858)", "(1813, 1850) (", "(1 946)".
	reHeadingYear = regexp.MustCompile(`\(\s*(\d[\d\s,-]*)\).*$`)
	reParens      = regexp.MustCompile(`\([^()]*\)?`)

	// The labels are misspelled in places ("Visonary", "Visioanry").
	reSeersLabel = regexp.MustCompile(`(?i)\b(?:vis[a-z]*(?:y|ies)|witness(?:es)?)\s*:\s*([^\n]*)`)
	reTitleLabel = regexp.MustCompile(`(?i)\btitle\s*:\s*([^\n]*)`)
	reNextLabel  = regexp.MustCompile(`(?i)\s(?:title|visionar(?:y|ies)|feast(?: day)?|sources?)\s*:.*$`)
)

const (
	// maxTitleLen and maxNoteLen keep prose out of the short text fields.
	maxTitleLen = 120
	maxNoteLen  = 240
	// minYearRows is how many three-column rows a headerless table needs to
	// be taken for a year list rather than page layout.
	minYearRows = 3
	// maxDateLen is the longest text accepted as a date cell.
	maxDateLen = 60
)

// collapseSourceWhitespace replaces the line breaks and indentation of the
// HTML source with single spaces, so that afterwards a newline in the text
// always comes from a <br> or the end of a block.
func collapseSourceWhitespace(n *html.Node) {
	if n.Type == html.TextNode {
		n.Data = reSourceSpace.ReplaceAllString(n.Data, " ")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collapseSourceWhitespace(c)
	}
}

var reSourceSpace = regexp.MustCompile(`[ \t\r\n]+`)

// parseCard reads a table holding a single apparition. ok is false when the
// table is not a card.
func parseCard(table *goquery.Selection, rows []*goquery.Selection, base *url.URL) (row Row, ok bool) {
	if len(rows) < 3 {
		return Row{}, false
	}
	heading := CleanText(rows[0].Text())
	var first, last, title, note, seers string
	var titleCell *goquery.Selection
	hasFirst := false
	for _, tr := range rows[1:] {
		for _, c := range rowCells(tr, DataCellSelector) {
			raw := strings.TrimSpace(c.sel.Text())
			text := CleanText(raw)
			switch {
			case reCardFirst.MatchString(text):
				first, hasFirst = reCardFirst.ReplaceAllString(text, ""), true
			case reCardLast.MatchString(text):
				last = reCardLast.ReplaceAllString(text, "")
			case reCardTitle.MatchString(text):
				title, titleCell = reCardTitle.ReplaceAllString(text, ""), c.sel
			case reCardNote.MatchString(text):
				note = reCardNote.ReplaceAllString(text, "")
			case reCardSeers.MatchString(raw):
				seers = reCardSeers.ReplaceAllString(raw, "")
			}
		}
	}
	if !hasFirst || heading == "" {
		return Row{}, false
	}

	place, year := heading, ""
	if m := reHeadingYear.FindStringSubmatchIndex(heading); m != nil {
		place, year = heading[:m[0]], strings.ReplaceAll(heading[m[2]:m[3]], " ", "")
	}
	row.Card = true
	row.Cells = map[Field]string{
		FieldPlace:       CleanText(place),
		FieldTitle:       shortTitle(title),
		FieldDate:        cardDate(first, last, year),
		FieldVisionaries: seers,
		FieldStatus:      note,
	}
	// The link to the apparition's page is on the title, or beside the card
	// ("More Information") in the layout row that holds it.
	if titleCell != nil {
		row.DetailURL = apparitionLink(titleCell, base)
	}
	if row.DetailURL == "" {
		row.DetailURL = apparitionLink(table.Closest("td").Parent(), base)
	}
	return row, true
}

// cardDate combines a card's first and last dates. Remarks in parentheses
// are dropped, since they may mention other years. The heading's year is
// used when the first date has none.
func cardDate(first, last, headingYear string) string {
	first = CleanText(reParens.ReplaceAllString(first, " "))
	last = CleanText(reParens.ReplaceAllString(last, " "))
	if _, err := ParseYears(first, 1); err != nil {
		first = headingYear
	}
	switch {
	case last == "", strings.HasSuffix(first, last):
		return first
	case reOngoing.MatchString(foldKey(last)):
		return first + " - ongoing"
	}
	if _, err := ParseYears(last, 1); err != nil || len(last) > maxDateLen {
		return first
	}
	return first + " - " + last
}

// isYearList reports whether a table without a header is a year list: rows of
// date, place and description, where the first cell of nearly every dated row
// is a date.
func isYearList(rows []*goquery.Selection) bool {
	dated, other := 0, 0
	for _, tr := range rows {
		cells := rowCells(tr, DataCellSelector)
		if len(cells) < 3 || tr.Find("table").Length() > 0 {
			continue
		}
		date := CleanText(cells[0].sel.Text())
		if date == "" {
			continue
		}
		if _, err := ParseYears(date, 1); err == nil && len(date) <= maxDateLen {
			dated++
		} else {
			other++
		}
	}
	return dated >= minYearRows && dated > 4*other
}

// fillYearRow reads a row of a year list. An empty date is kept: Normalize
// falls back to the years the page covers.
func (r *Row) fillYearRow(tr *goquery.Selection, base *url.URL) (warn string, ok bool) {
	cells := rowCells(tr, DataCellSelector)
	if len(cells) < 3 {
		return "", false
	}
	place := CleanText(cells[1].sel.Text())
	about := cells[2].sel.Text()
	if place == "" {
		if CleanText(about) == "" {
			return "", false
		}
		return "missing place and title", false
	}
	r.Cells = map[Field]string{
		FieldDate:        CleanText(cells[0].sel.Text()),
		FieldPlace:       place,
		FieldTitle:       shortTitle(labelled(reTitleLabel, about)),
		FieldVisionaries: labelled(reSeersLabel, about),
	}
	for _, c := range cells[1:3] {
		if r.DetailURL = apparitionLink(c.sel, base); r.DetailURL != "" {
			break
		}
	}
	return "", true
}

// labelled returns the rest of the line after a label, cut before the next
// label should one follow on the same line.
func labelled(label *regexp.Regexp, text string) string {
	m := label.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return CleanText(reNextLabel.ReplaceAllString(" "+m[1], ""))
}

// shortTitle returns "" for text too long to be a title.
func shortTitle(s string) string {
	s = strings.Trim(CleanText(s), " .")
	if len(s) > maxTitleLen {
		return ""
	}
	return s
}

// apparitionLink returns the first link in sel to an apparition's own page.
func apparitionLink(sel *goquery.Selection, base *url.URL) string {
	return firstLink(sel, base, isApparitionPage)
}

// isApparitionPage reports whether u looks like the page of one apparition:
// a page in its own directory below one of the two list directories. Links
// whose author forgot the "http://" ("www.example.org") also resolve there
// and are excluded.
func isApparitionPage(u *url.URL) bool {
	_, rest, ok := strings.Cut(u.Path, "approved_apparitions/")
	return ok && strings.Contains(strings.TrimPrefix(rest, "/"), "/") && !strings.Contains(u.Path, "/www.")
}

// isUsefulLink reports whether u may serve as an apparition's source link:
// its own page or a Church statement about it, not a general index page.
func isUsefulLink(u *url.URL) bool {
	if strings.Contains(u.Path, "/www.") || strings.HasSuffix(u.Path, "/href") {
		return false
	}
	if strings.Contains(u.Path, "/statements/") {
		return !strings.HasSuffix(u.Path, "/index.html")
	}
	for _, dir := range []string{"/visionaries", "/saints", "/popes", "/discernment", "/calendar", "/messages"} {
		if strings.Contains(u.Path, dir) {
			return false
		}
	}
	return true
}
