package scrape_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marcusdavis12/marianmap/api/internal/scrape"
	"github.com/marcusdavis12/marianmap/api/internal/scrape/scrapetest"
)

const testBase = "https://www.miraclehunter.com"

func parseFixture(t *testing.T, name, pagePath string) scrape.Page {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	page, err := scrape.ParseList(f, testBase+pagePath)
	if err != nil {
		t.Fatalf("scrape.ParseList(%s): %v", name, err)
	}
	return page
}

func TestParseListFindsDataTableInsideLayoutTable(t *testing.T) {
	page := parseFixture(t, "vatican.html", "/marian_apparitions/approved_apparitions/vatican.html")

	var titles []string
	for _, r := range page.Rows {
		titles = append(titles, r.Cells[scrape.FieldTitle])
	}
	want := []string{
		"Our Lady of Guadalupe", "Our Lady of Laus", "Our Lady of La Salette",
		"Our Lady of Lourdes", "Our Lady of Knock", "Our Lady of Fátima", "Our Lady of Beauraing",
	}
	if !slices.Equal(titles, want) {
		t.Fatalf("titles = %q\nwant     %q", titles, want)
	}

	// The Pontmain row has no date: it is skipped with a warning, while the
	// century heading rows are skipped silently.
	if len(page.Warnings) != 1 || !strings.Contains(page.Warnings[0], "missing date") {
		t.Errorf("warnings = %q, want one 'missing date'", page.Warnings)
	}

	lourdes := page.Rows[3]
	if got := lourdes.Cells[scrape.FieldDate]; got != "February 11 – July 16, 1858" {
		t.Errorf("date cell = %q", got)
	}
	if got := lourdes.Cells[scrape.FieldPlace]; got != "Lourdes, Hautes-Pyrénées" {
		t.Errorf("place cell = %q", got)
	}
	if got, want := lourdes.DetailURL, testBase+"/marian_apparitions/approved_apparitions/lourdes/index.html"; got != want {
		t.Errorf("detail url = %q, want %q (resolved, fragment dropped)", got, want)
	}
	if _, ok := lourdes.Cells[scrape.FieldStatus]; ok {
		t.Error("vatican list has no status column, but a status cell was read")
	}

	// <br> inside a cell separates names.
	knock := page.Rows[4]
	if got := scrape.SplitVisionaries(knock.Cells[scrape.FieldVisionaries]); len(got) != 3 {
		t.Errorf("knock visionaries = %q, want 3 names ('others' is not one)", got)
	}
}

func TestParseListHandlesReorderedColumnsAndTheadTbody(t *testing.T) {
	page := parseFixture(t, "bishop.html", "/marian_apparitions/approved_apparitions/bishop.html")
	if len(page.Rows) != 5 {
		t.Fatalf("rows = %d, want 5; warnings %q", len(page.Rows), page.Warnings)
	}
	akita := page.Rows[0]
	if akita.Cells[scrape.FieldDate] != "1973" || akita.Cells[scrape.FieldPlace] != "Akita, Japan" ||
		akita.Cells[scrape.FieldStatus] != "Approved by local bishop (1984)" ||
		akita.Cells[scrape.FieldVisionaries] != "Sr. Agnes Katsuko Sasagawa" {
		t.Errorf("akita cells = %#v", akita.Cells)
	}
	if _, ok := akita.Cells[scrape.FieldCountry]; ok {
		t.Error("bishop list has no country column")
	}
	if got := page.Rows[2].DetailURL; got != "" {
		t.Errorf("row without a link has detail url %q", got)
	}
	if got := page.Rows[4].DetailURL; got != "" {
		t.Errorf("off-site link was kept as detail url: %q", got)
	}
}

func TestParseListIgnoresTablesWithoutHeaders(t *testing.T) {
	page := parseFixture(t, "traditional.html", "/marian_apparitions/approved_apparitions/traditional.html")
	if len(page.Rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(page.Rows))
	}
	if got := page.Rows[0].Cells[scrape.FieldVisionaries]; got != "St. James the Greater" {
		t.Errorf("'Visionary' header not mapped: %q", got)
	}
}

func TestParseListSkipsRepeatedHeadersAndEmptyRows(t *testing.T) {
	page := parseFixture(t, "20th_century.html", "/marian_apparitions/unapproved_apparitions/index.html")
	if len(page.Rows) != 8 {
		t.Fatalf("rows = %d, want 8", len(page.Rows))
	}
	if len(page.Warnings) != 1 || !strings.Contains(page.Warnings[0], "missing place and title") {
		t.Errorf("warnings = %q", page.Warnings)
	}
	if got := page.Rows[3].Cells[scrape.FieldStatus]; got != "No decision (under investigation)" {
		t.Errorf("'Church Status' header not mapped: %q", got)
	}
}

func TestParseListWithoutTableWarns(t *testing.T) {
	page, err := scrape.ParseList(strings.NewReader("<html><body><p>Moved</p></body></html>"), testBase+"/x.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 0 || len(page.Warnings) != 1 {
		t.Fatalf("page = %+v, want no rows and one warning", page)
	}
}

func TestParseListToleratesMissingCells(t *testing.T) {
	html := `<table>
		<tr><th>Year</th><th>Location</th><th>Country</th><th>Visionaries</th></tr>
		<tr><td>1900</td><td>Short Row</td></tr>
		<tr><td colspan="2">1901</td><td>Spain</td><td>X</td></tr>
	</table>`
	page, err := scrape.ParseList(strings.NewReader(html), testBase+"/x.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 {
		t.Fatalf("rows = %d (%q), want 1", len(page.Rows), page.Warnings)
	}
	if got := page.Rows[0].Cells[scrape.FieldPlace]; got != "Short Row" {
		t.Errorf("place = %q", got)
	}
	if len(page.Warnings) != 1 {
		t.Errorf("warnings = %q, want the colspan row reported (no place)", page.Warnings)
	}
}

// TestParseCache runs the whole pipeline over the fixtures laid out the way
// the fetch command caches pages.
func TestParseCache(t *testing.T) {
	dir := t.TempDir()
	sources := scrapetest.Install(t, dir)
	res, err := scrape.ParseCache(dir, testBase, append(sources, scrape.Source{Name: "missing", Path: "/nope.html"}), 2026)
	if err != nil {
		t.Fatal(err)
	}
	if res.Pages != 5 {
		t.Errorf("pages = %d, want 5", res.Pages)
	}

	bySlug := map[string]scrape.Apparition{}
	for _, a := range res.Apparitions {
		if _, dup := bySlug[a.Slug]; dup {
			t.Errorf("duplicate slug %q", a.Slug)
		}
		bySlug[a.Slug] = a
	}

	wantSlugs := []string{
		"akita-1973", "amsterdam-1945", "assiut-2000", "aylesford-1251", "beauraing-1932",
		"betania-1976", "champion-1859", "fatima-1917", "garabandal-1961", "kibeho-1981",
		"knock-1879", "la-salette-1846", "lourdes-1858", "medjugorje-1981", "mexico-city-1531",
		"necedah-1950", "rome-352", "saint-etienne-le-laus-1664", "syracuse-1953",
		"vailankanni-1580", "warraq-al-hadar-2009", "zaragoza-40", "zeitoun-1968",
	}
	var gotSlugs []string
	for s := range bySlug {
		gotSlugs = append(gotSlugs, s)
	}
	slices.Sort(gotSlugs)
	if !slices.Equal(gotSlugs, wantSlugs) {
		t.Fatalf("slugs =\n%q\nwant\n%q", gotSlugs, wantSlugs)
	}

	checks := []struct {
		slug   string
		check  func(scrape.Apparition) bool
		reason string
	}{
		{"fatima-1917", func(a scrape.Apparition) bool {
			return a.ApprovalStatus == scrape.StatusVatican && a.Title == "Our Lady of Fátima" &&
				len(a.Visionaries) == 3 && slices.Equal(a.Lists, []string{"vatican", "1900-present"})
		}, "merged from vatican and year lists, vatican wins"},
		{"lourdes-1858", func(a scrape.Apparition) bool {
			return a.Place == "Lourdes" && a.Region == "Hautes-Pyrénées" && a.CountryCode == "FR" &&
				a.EndYear == nil && a.ApprovalNote == "" &&
				a.SourceURL == testBase+"/marian_apparitions/approved_apparitions/lourdes/index.html"
		}, "region split from place, detail url"},
		{"medjugorje-1981", func(a scrape.Apparition) bool {
			return a.CountryCode == "BA" && a.Country == "Bosnia and Herzegovina" &&
				a.EndYear != nil && *a.EndYear == 2026 && a.ApprovalStatus == scrape.StatusNoDecision &&
				a.ApprovalNote == "No decision (under investigation)" && len(a.Visionaries) == 6
		}, "historic country override, open range"},
		{"akita-1973", func(a scrape.Apparition) bool {
			return a.ApprovalStatus == scrape.StatusBishop && a.ApprovalNote == "Approved by local bishop (1984)"
		}, "first note kept for equal status"},
		{"zeitoun-1968", func(a scrape.Apparition) bool {
			return a.ApprovalStatus == scrape.StatusCoptic && a.Title == "Zeitoun" && a.Region == "Cairo" &&
				*a.EndYear == 1971 && a.SourceURL == testBase+"/marian_apparitions/approved_apparitions/coptic.html"
		}, "status from list hint, title from place, list page as source"},
		{"aylesford-1251", func(a scrape.Apparition) bool {
			return a.Country == "United Kingdom" && a.CountryCode == "GB" && a.Region == "Kent" &&
				a.ApprovalStatus == scrape.StatusTraditional
		}, "England -> GB, existing region kept"},
		{"garabandal-1961", func(a scrape.Apparition) bool { return a.ApprovalStatus == scrape.StatusNegative }, "negative"},
		{"amsterdam-1945", func(a scrape.Apparition) bool {
			return a.CountryCode == "NL" && a.EndYear != nil && *a.EndYear == 1959
		}, "Holland -> NL"},
		{"necedah-1950", func(a scrape.Apparition) bool {
			return a.Country == "Narnia" && a.CountryCode == "" && *a.EndYear == 1959
		}, "unknown country kept without code"},
		{"assiut-2000", func(a scrape.Apparition) bool { return a.Visionaries != nil && len(a.Visionaries) == 0 }, "'-' means no visionaries"},
	}
	for _, c := range checks {
		a, ok := bySlug[c.slug]
		if !ok {
			continue
		}
		if !c.check(a) {
			t.Errorf("%s (%s): got %+v", c.slug, c.reason, a)
		}
	}

	// Skipped rows are reported: Pontmain (no date), Atlantis (no year),
	// the BC row, the century list's empty row, and the missing page.
	joined := strings.Join(res.Warnings, "\n")
	for _, want := range []string{"missing date", "date unknown", "BC dates", "missing place and title", "nope.html", `unknown country "Narnia"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings missing %q:\n%s", want, joined)
		}
	}
}

func TestParseCacheIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	sources := scrapetest.Install(t, dir)
	first, err := scrape.ParseCache(dir, testBase, sources, 2026)
	if err != nil {
		t.Fatal(err)
	}
	reversed := slices.Clone(sources)
	slices.Reverse(reversed)
	second, err := scrape.ParseCache(dir, testBase, reversed, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Apparitions) != len(second.Apparitions) {
		t.Fatalf("lengths differ")
	}
	for i := range first.Apparitions {
		if first.Apparitions[i].Slug != second.Apparitions[i].Slug {
			t.Errorf("slug %d differs: %q vs %q", i, first.Apparitions[i].Slug, second.Apparitions[i].Slug)
		}
	}
}
