package scrape

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The HTML below imitates the markup of the real pages with invented content.

const cardPage = `<html><head><meta http-equiv="Content-Type" content="text/html; charset=iso-8859-1"></head><body><table>
<tr><td><a href="exville/index.html">More Information</a></td><td><table>
 <tr><td colspan="2"><b>Exville, France (1858) </b>(</td></tr>
 <tr><td colspan="2"><strong>Title:</strong> <a href="exville/index.html">Our Lady of
   Exville</a></td></tr>
 <tr><td><b>Investigated:</b> 1860</td><td><b>First Apparition:</b><br /> Feb 11, 1858</td></tr>
 <tr><td><b>Approved: </b>1862 by the Pope</td><td><b>Last Apparition:</b><br /> July 16, 1858 (101 in all, reported until 1999)</td></tr>
 <tr><td><b>Visionaries: </b>Am\xe9lie Rossi (14), Bea Rossi</td><td><b>Number of Apparitions:</b> 18</td></tr>
 <tr><td colspan="2"><strong>Summary:</strong> Prose that must not be stored.</td></tr>
</table></td></tr></table></body></html>`

const yearPage = `<html><body><table>
<tr><td>1849</td><td>Oldtown (Italy)</td><td><strong>Visionary:</strong> two shepherdesses<br><strong>Title:</strong> Our Lady of the Oak<br><br>Prose about 1901.</td></tr>
<tr><td>1858</td><td><a href="exville/index.html">Ex Ville (France)</a></td><td><strong>Visonary:</strong> Amelie Rossi</td></tr>
<tr><td>c. 1870</td><td>LONG TOWN (SPAIN)</td><td>Prose only.</td></tr>
<tr><td></td><td>Rome (Italy)</td><td><b>Visionary:</b> Carl Fox</td></tr>
<tr><td></td><td>Rome (Italy)</td><td><b>Visionary:</b> Dora Lund</td></tr>
<tr><td></td><td></td></tr>
</table></body></html>`

func parseSiteLayouts(t *testing.T) (Result, map[string]Apparition) {
	t.Helper()
	dir := t.TempDir()
	sources := []Source{
		{Name: "vatican", Path: "/m/approved_apparitions/vatican.html", StatusHint: StatusVatican},
		{Name: "1800-1899", Path: "/m/approved_apparitions/1800.html", FirstYear: 1800, LastYear: 1899},
	}
	for i, page := range []string{cardPage, yearPage} {
		path := CachePath(dir, sources[i].Path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.ReplaceAll(page, `\xe9`, "\xe9")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := ParseCache(dir, "https://example.org", sources, 2026)
	if err != nil {
		t.Fatal(err)
	}
	bySlug := map[string]Apparition{}
	for _, a := range res.Apparitions {
		bySlug[a.Slug] = a
	}
	return res, bySlug
}

func TestCardsAndYearListsAreParsedAndMerged(t *testing.T) {
	res, got := parseSiteLayouts(t)
	if len(got) != 5 || len(res.Warnings) != 0 {
		t.Fatalf("got %d apparitions, warnings %q; want 5 and none: %+v", len(got), res.Warnings, res.Apparitions)
	}

	// The card and the year-list row name the place differently but link to
	// the same page. The card's names win, decoded from ISO-8859-1.
	ex := got["exville-1858"]
	if ex.Title != "Our Lady of Exville" || ex.ApprovalStatus != StatusVatican || ex.CountryCode != "FR" ||
		ex.EndYear != nil || ex.DateText != "Feb 11, 1858 - July 16, 1858" ||
		ex.SourceURL != "https://example.org/m/approved_apparitions/exville/index.html" ||
		!slices.Equal(ex.Visionaries, []string{"Amélie Rossi", "Bea Rossi"}) ||
		!slices.Equal(ex.Lists, []string{"vatican", "1800-1899"}) {
		t.Errorf("exville = %+v", ex)
	}

	old := got["oldtown-1849"]
	if old.Title != "Our Lady of the Oak" || !slices.Equal(old.Visionaries, []string{"two shepherdesses"}) ||
		old.ApprovalStatus != StatusNoDecision || old.EndYear != nil {
		t.Errorf("oldtown = %+v", old)
	}
	if a := got["long-town-1870"]; a.Place != "Long Town" || a.Title != "Long Town" {
		t.Errorf("long town = %+v", a)
	}
}

func TestUndatedRowsTakeThePagesYearsAndStaySeparate(t *testing.T) {
	res, _ := parseSiteLayouts(t)
	n := 0
	for _, a := range res.Apparitions {
		if a.Place != "Rome" {
			continue
		}
		n++
		if a.StartYear != 1800 || a.EndYear == nil || *a.EndYear != 1899 || a.DateText != "" {
			t.Errorf("rome = %+v, want 1800-1899 without a date text", a)
		}
	}
	if n != 2 {
		t.Errorf("rome entries = %d, want 2", n)
	}
}

func TestProseIsNeverStored(t *testing.T) {
	res, _ := parseSiteLayouts(t)
	for _, a := range res.Apparitions {
		for _, s := range append([]string{a.Title, a.Place, a.Region, a.DateText, a.ApprovalNote}, a.Visionaries...) {
			if strings.Contains(s, "Prose") {
				t.Errorf("%s holds prose: %q", a.Slug, s)
			}
		}
	}
}

func TestMergeKeepsSeparateApparitionsOfOneList(t *testing.T) {
	mk := func(list string, card bool, place string, year int, seers ...string) Apparition {
		return Apparition{Title: place, Place: place, CountryCode: "IT", StartYear: year, Visionaries: seers,
			Lists: []string{list}, fromCard: card, Key: Slugify(place) + "|IT|" + itoa(year)}
	}
	got := Merge([]Apparition{
		mk("faith", true, "Bruxelles", 1911, "Berta Klein"),
		mk("years", false, "Brussels", 1912, "Berta Klein"), // same person, other spelling
		mk("years", false, "Rome", 1587, "Carl Fox"),
		mk("years", false, "Rome", 1587, "Dora Lund"), // another apparition
		mk("years", false, "Rome", 1587, "Carl Fox"),  // repeated row
	})
	var slugs []string
	for _, a := range got {
		slugs = append(slugs, a.Slug)
	}
	if len(got) != 3 || !slices.Contains(slugs, "bruxelles-1911") {
		t.Errorf("slugs = %q, want bruxelles-1911 and two for rome", slugs)
	}
}
