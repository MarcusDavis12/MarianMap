// Package scrape turns cached Miracle Hunter list pages into normalized
// apparition records: it finds the apparition tables (parse.go), maps their
// columns using the aliases in mapping.go, and normalizes dates, approval
// statuses, countries, visionaries and slugs.
//
// The layouts were checked against the real pages cached on 2026-12-30. The
// HTML in testdata/ is synthetic: no source text is kept in the repository.
package scrape

import (
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

// maxHeaderLen is the longest text a header cell may have. Longer cells are
// content, not headers; this stops a layout table whose single cell wraps
// the whole page from being mistaken for a header row.
const maxHeaderLen = 40

// Row is one data row of an apparition table, with its cells keyed by
// logical column. Cell text is whitespace-collapsed except for the
// visionaries cell, which keeps line breaks because they separate names.
type Row struct {
	PageURL   string
	Table     int // 1-based index of the table on the page
	Line      int // 1-based index of the row within its table
	Cells     map[Field]string
	DetailURL string // absolute link to the apparition's own page, if any
	Card      bool   // read from a single-apparition table on an approval list
}

// Where describes the row's position for log messages.
func (r Row) Where() string {
	return fmt.Sprintf("%s table %d row %d", r.PageURL, r.Table, r.Line)
}

// Page is the result of parsing one list page.
type Page struct {
	Rows []Row
	// Warnings describe rows that were skipped as malformed. They are meant
	// to be logged; a page with warnings is still usable.
	Warnings []string
}

// ParseList extracts the apparition rows from a list page. pageURL is the
// page's own URL, used to resolve relative links. Tables are recognised by
// their header text (see ColumnAliases), so column order does not matter and
// unrelated tables are ignored. It returns an error only when the HTML cannot
// be read; a page with no recognisable table yields no rows and a warning.
func ParseList(r io.Reader, pageURL string) (Page, error) {
	// The site declares ISO-8859-1; convert, or accented names are garbled.
	utf8, err := charset.NewReader(r, "text/html")
	if err != nil {
		return Page{}, fmt.Errorf("scrape: read %s: %w", pageURL, err)
	}
	doc, err := goquery.NewDocumentFromReader(utf8)
	if err != nil {
		return Page{}, fmt.Errorf("scrape: parse %s: %w", pageURL, err)
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return Page{}, fmt.Errorf("scrape: page url %q: %w", pageURL, err)
	}

	for _, n := range doc.Nodes {
		collapseSourceWhitespace(n)
	}
	// Line breaks separate names in a cell; keep them as text so that
	// "Lucia<br>Jacinta" does not become "LuciaJacinta".
	doc.Find("br").ReplaceWithHtml("\n")
	doc.Find("p, li, div").AppendHtml("\n")

	var page Page
	found := false
	doc.Find(TableSelector).Each(func(i int, table *goquery.Selection) {
		rows := tableRows(table)
		header, columns := findHeader(rows)
		if header < 0 {
			if card, ok := parseCard(table, rows, base); ok {
				found = true
				card.PageURL, card.Table, card.Line = pageURL, i+1, 1
				page.Rows = append(page.Rows, card)
				return
			}
			if !isYearList(rows) {
				return
			}
		}
		found = true
		for j, tr := range rows[header+1:] {
			row := Row{PageURL: pageURL, Table: i + 1, Line: header + j + 2}
			var warn string
			var ok bool
			if header < 0 {
				warn, ok = row.fillYearRow(tr, base)
			} else {
				warn, ok = row.fill(tr, columns, base)
			}
			if !ok {
				if warn != "" {
					page.Warnings = append(page.Warnings, row.Where()+": "+warn)
				}
				continue
			}
			page.Rows = append(page.Rows, row)
		}
	})
	if !found {
		page.Warnings = append(page.Warnings, pageURL+": no apparition table found (check ColumnAliases in mapping.go)")
	}
	return page, nil
}

// tableRows returns the table's own rows in document order, ignoring rows of
// nested tables.
func tableRows(table *goquery.Selection) []*goquery.Selection {
	var rows []*goquery.Selection
	table.Children().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "tr":
			rows = append(rows, child)
		case "thead", "tbody", "tfoot":
			child.ChildrenFiltered("tr").Each(func(_ int, tr *goquery.Selection) {
				rows = append(rows, tr)
			})
		}
	})
	return rows
}

// cell is a table cell together with the column it starts in, accounting
// for colspan.
type cell struct {
	col int
	sel *goquery.Selection
}

func rowCells(tr *goquery.Selection, selector string) []cell {
	var cells []cell
	col := 0
	tr.ChildrenFiltered(selector).Each(func(_ int, td *goquery.Selection) {
		cells = append(cells, cell{col: col, sel: td})
		span, err := strconv.Atoi(td.AttrOr("colspan", "1"))
		if err != nil || span < 1 {
			span = 1
		}
		col += span
	})
	return cells
}

// findHeader returns the index of the first row that identifies the required
// columns, and the column index of each recognised field. It returns -1 if
// the table has no such row.
func findHeader(rows []*goquery.Selection) (int, map[Field]int) {
	for i, tr := range rows {
		if tr.Find("table").Length() > 0 {
			continue // a layout row wrapping a nested table
		}
		columns := map[Field]int{}
		for _, c := range rowCells(tr, HeaderCellSelector) {
			text := foldKey(c.sel.Text())
			if text == "" || len(text) > maxHeaderLen {
				continue
			}
			if f, ok := matchHeader(text, columns); ok {
				columns[f] = c.col
			}
		}
		_, hasDate := columns[FieldDate]
		_, hasPlace := columns[FieldPlace]
		_, hasTitle := columns[FieldTitle]
		if hasDate && (hasPlace || hasTitle) {
			return i, columns
		}
	}
	return -1, nil
}

// matchHeader returns the first field, in fieldOrder, not yet in taken whose
// aliases match the folded header text.
func matchHeader(text string, taken map[Field]int) (Field, bool) {
	for _, f := range fieldOrder {
		if _, dup := taken[f]; dup {
			continue
		}
		for _, alias := range ColumnAliases[f] {
			if text == alias || containsWord(text, alias) {
				return f, true
			}
		}
	}
	return 0, false
}

// isAlias reports whether text is exactly one of f's header aliases.
func isAlias(f Field, text string) bool {
	key := foldKey(text)
	for _, alias := range ColumnAliases[f] {
		if key == alias {
			return true
		}
	}
	return false
}

// fill reads the row's cells. It returns ok=false for rows to skip; warn is
// empty for rows that are skipped silently (blank rows, section headings
// spanning the table, repeated header rows).
func (r *Row) fill(tr *goquery.Selection, columns map[Field]int, base *url.URL) (warn string, ok bool) {
	cells := rowCells(tr, DataCellSelector)
	if len(cells) <= 1 {
		return "", false // blank row or a heading such as "19th century"
	}
	byCol := make(map[int]*goquery.Selection, len(cells))
	for _, c := range cells {
		byCol[c.col] = c.sel
	}

	r.Cells = make(map[Field]string, len(columns))
	empty := true
	for f, col := range columns {
		sel, present := byCol[col]
		if !present {
			continue
		}
		text := sel.Text()
		if f != FieldVisionaries {
			text = CleanText(text)
		}
		if strings.TrimSpace(text) != "" {
			empty = false
			r.Cells[f] = text
		}
	}
	if empty {
		return "", false
	}
	// Some cells carry the title in front of the names.
	if title := labelled(reTitleLabel, r.Cells[FieldVisionaries]); title != "" {
		if r.Cells[FieldTitle] == "" {
			r.Cells[FieldTitle] = shortTitle(title)
		}
		r.Cells[FieldVisionaries] = reTitleLabel.ReplaceAllString(r.Cells[FieldVisionaries], "")
	}
	if isAlias(FieldDate, r.Cells[FieldDate]) {
		return "", false // a header row repeated inside the table
	}
	if r.Cells[FieldDate] == "" {
		return "missing date", false
	}
	if r.Cells[FieldPlace] == "" && r.Cells[FieldTitle] == "" {
		return "missing place and title", false
	}

	r.DetailURL = detailLink(byCol, columns, tr, base)
	return "", true
}

// detailLink returns the absolute URL of the row's link to an apparition
// page: from the title cell, else the place cell, else anywhere in the row.
// Links to other sites and in-page anchors are ignored.
func detailLink(byCol map[int]*goquery.Selection, columns map[Field]int, tr *goquery.Selection, base *url.URL) string {
	var candidates []*goquery.Selection
	for _, f := range []Field{FieldTitle, FieldPlace} {
		if col, ok := columns[f]; ok && byCol[col] != nil {
			candidates = append(candidates, byCol[col])
		}
	}
	candidates = append(candidates, tr)
	for _, sel := range candidates {
		if link := firstLink(sel, base, isUsefulLink); link != "" {
			return link
		}
	}
	return ""
}

// firstLink returns the first link in sel to a page of the same site that
// accept allows, as an absolute URL without fragment.
func firstLink(sel *goquery.Selection, base *url.URL, accept func(*url.URL) bool) string {
	var link string
	sel.Find(DetailLinkSelector).EachWithBreak(func(_ int, a *goquery.Selection) bool {
		href := strings.Trim(a.AttrOr("href", ""), " \t\r\n\\")
		ref, err := url.Parse(href)
		if err != nil || href == "" || strings.HasPrefix(href, "#") {
			return true
		}
		abs := base.ResolveReference(ref)
		if !sameSite(abs.Host, base.Host) || (abs.Scheme != "http" && abs.Scheme != "https") || !accept(abs) {
			return true
		}
		abs.Fragment = ""
		link = abs.String()
		return false
	})
	return link
}

// sameSite reports whether two hosts are the same, ignoring a "www." prefix.
func sameSite(a, b string) bool {
	return strings.TrimPrefix(strings.ToLower(a), "www.") == strings.TrimPrefix(strings.ToLower(b), "www.")
}
