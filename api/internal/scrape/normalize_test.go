package scrape

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

var itoa = strconv.Itoa

func ptr[T any](v T) *T { return &v }

func TestParseYears(t *testing.T) {
	const now = 2026
	tests := []struct {
		in        string
		start     int
		end       *int
		wantError bool
	}{
		{in: "1858", start: 1858},
		{in: " 1858 ", start: 1858},
		{in: "1981-present", start: 1981, end: ptr(now)},
		{in: "1981 - Present", start: 1981, end: ptr(now)},
		{in: "1981–ongoing", start: 1981, end: ptr(now)},
		{in: "c. 1600", start: 1600},
		{in: "ca. 1600", start: 1600},
		{in: "circa 1600?", start: 1600},
		{in: "May 13 - Oct 13, 1917", start: 1917},
		{in: "February 11 – July 16, 1858", start: 1858},
		{in: "December 9-12, 1531", start: 1531},
		{in: "AD 40", start: 40},
		{in: "A.D. 40", start: 40},
		{in: "40 AD", start: 40},
		{in: "352", start: 352},
		{in: "1945-1959", start: 1945, end: ptr(1959)},
		{in: "1945 to 1959", start: 1945, end: ptr(1959)},
		{in: "1932-33", start: 1932, end: ptr(1933)},
		{in: "1664 - 1718", start: 1664, end: ptr(1718)},
		{in: "1998-02", start: 1998, end: ptr(2002)},
		{in: "1830, 1836", start: 1830, end: ptr(1836)},
		{in: "Nov 27, 1830 – 1831", start: 1830, end: ptr(1831)},
		{in: "17th century", start: 1601, end: ptr(1700)},
		{in: "1600s", start: 1600, end: ptr(1699)},
		{in: "1950s", start: 1950, end: ptr(1959)},
		{in: "1917 - 1917", start: 1917},
		{in: "6th c.", start: 501, end: ptr(600)},
		{in: "End of 16 c.", start: 1501, end: ptr(1600)},
		{in: "40", start: 40},
		{in: "ca. 48", start: 48},
		{in: "", wantError: true},
		{in: "date unknown", wantError: true},
		{in: "May 13", wantError: true},
		{in: "1000 BC", wantError: true},
		{in: "present", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseYears(tt.in, now)
			if tt.wantError {
				if err == nil {
					t.Fatalf("ParseYears(%q) = %+v, want error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseYears(%q) error: %v", tt.in, err)
			}
			if got.Start != tt.start || !equalPtr(got.End, tt.end) {
				t.Errorf("ParseYears(%q) = %d..%s, want %d..%s", tt.in, got.Start, fmtPtr(got.End), tt.start, fmtPtr(tt.end))
			}
		})
	}
}

func TestParseYearsNoYearIsErrNoYear(t *testing.T) {
	if _, err := ParseYears("unknown", 2026); !errors.Is(err, ErrNoYear) {
		t.Fatalf("err = %v, want ErrNoYear", err)
	}
}

func TestNormalizeStatus(t *testing.T) {
	tests := []struct {
		raw, hint, want string
	}{
		{"Vatican approved", "", StatusVatican},
		{"Approved by the Holy See", "", StatusVatican},
		{"Approved by local bishop (1984)", "", StatusBishop},
		{"Approved by Bishop Augustin Misago, 2001", "vatican", StatusBishop},
		{"Approved", "", StatusBishop},
		{"Approved for faith expression (2002)", "", StatusFaithExpression},
		{"Approved by Coptic Orthodox Patriarch", "", StatusCoptic},
		{"Traditional", "", StatusTraditional},
		{"Traditionally recognized", "", StatusTraditional},
		{"Negative: constat de non supernaturalitate", "", StatusNegative},
		{"Not approved", "", StatusNegative},
		{"Unapproved", "", StatusNegative},
		{"Condemned", "", StatusNegative},
		{"No decision (under investigation)", "", StatusNoDecision},
		{"Pending", "bishop", StatusNoDecision},
		{"", "vatican", StatusVatican},
		{"   ", "coptic", StatusCoptic},
		{"something odd", "traditional", StatusTraditional},
		{"something odd", "", StatusNoDecision},
		{"", "bogus", StatusNoDecision},
		{"APPROVED BY THE BISHOP", "", StatusBishop},
		{"Not established as supernatural - Archdiocese of Springfield", "", StatusNoDecision},
		{"Non constat de supernaturalitate (1969) Approved for Faith Expression (1991)", "", StatusFaithExpression},
		{"Established as not supernatural (Diocese of X)", "", StatusNegative},
		{"Negative - Not established as supernatural", "", StatusNegative},
		{"Established as supernatural - the Patriarch", "", StatusBishop},
		{"No official decision - authorities are negative", "", StatusNoDecision},
		{"No deciion", "", StatusNoDecision},
		{"No decision - Imprimatur by the bishop", "", StatusNoDecision},
		{"A church was consecrated by the Archbishop", "", StatusNoDecision},
		{"The Diocese has not expressed approval", "", StatusNoDecision},
	}
	for _, tt := range tests {
		if got := NormalizeStatus(tt.raw, tt.hint); got != tt.want {
			t.Errorf("NormalizeStatus(%q, %q) = %q, want %q", tt.raw, tt.hint, got, tt.want)
		}
	}
}

func TestStatusRank(t *testing.T) {
	order := []string{StatusVatican, StatusBishop, StatusFaithExpression, StatusCoptic, StatusTraditional, StatusNegative, StatusNoDecision, "bogus"}
	for i := 1; i < len(order); i++ {
		if statusRank(order[i-1]) >= statusRank(order[i]) {
			t.Errorf("statusRank(%q) should be below statusRank(%q)", order[i-1], order[i])
		}
	}
}

func TestResolveCountry(t *testing.T) {
	tests := []struct {
		place, raw   string
		name, code   string
		nation       string
		wantResolved bool
	}{
		{"Lourdes", "France", "France", "FR", "", true},
		{"Fátima", "portugal", "Portugal", "PT", "", true},
		{"Champion", "USA", "United States", "US", "", true},
		{"Champion", "U.S.A.", "United States", "US", "", true},
		{"Champion", "the United States", "United States", "US", "", true},
		{"Amsterdam", "Holland", "Netherlands", "NL", "", true},
		{"Medjugorje", "Yugoslavia", "Bosnia and Herzegovina", "BA", "", true},
		{"Međugorje", "Yugoslavia", "Bosnia and Herzegovina", "BA", "", true},
		{"Belgrade", "Yugoslavia", "Serbia", "RS", "", true},
		{"Hrushiv", "USSR", "Ukraine", "UA", "", true},
		{"Kibeho", "Rwanda", "Rwanda", "RW", "", true},
		{"Walsingham", "England", "United Kingdom", "GB", "England", true},
		{"Rome", "Papal States", "Italy", "IT", "", true},
		{"Kinshasa", "Zaire", "Democratic Republic of the Congo", "CD", "", true},
		{"Somewhere", "Côte d’Ivoire", "Côte d'Ivoire", "CI", "", true},
		{"Somewhere", "Narnia", "", "", "", false},
		{"Somewhere", "", "", "", "", false},
	}
	for _, tt := range tests {
		c, nation, ok := ResolveCountry(tt.place, tt.raw)
		if ok != tt.wantResolved || c.Name != tt.name || c.Code != tt.code || nation != tt.nation {
			t.Errorf("ResolveCountry(%q, %q) = %+v, %q, %v; want {%s %s}, %q, %v",
				tt.place, tt.raw, c, nation, ok, tt.name, tt.code, tt.nation, tt.wantResolved)
		}
	}
}

func TestCountryTableCodesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range countryTable {
		if len(c.code) != 2 || seen[c.code] {
			t.Errorf("bad or duplicate code %q", c.code)
		}
		seen[c.code] = true
	}
}

func TestSplitVisionaries(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"Bernadette Soubirous", []string{"Bernadette Soubirous"}},
		{"Lúcia dos Santos, Francisco Marto and Jacinta Marto", []string{"Lúcia dos Santos", "Francisco Marto", "Jacinta Marto"}},
		{"Maximin Giraud & Mélanie Calvat", []string{"Maximin Giraud", "Mélanie Calvat"}},
		{"A; B; C", []string{"A", "B", "C"}},
		{"Vicka, Mirjana, and Jakov", []string{"Vicka", "Mirjana", "Jakov"}},
		{"Mary Byrne, Patrick Hill,\n  Margaret Beirne", []string{"Mary Byrne", "Patrick Hill", "Margaret Beirne"}},
		{"St. Juan Diego", []string{"St. Juan Diego"}},
		{"Alexandra Andrews", []string{"Alexandra Andrews"}},
		{"Ann, ann, ANN", []string{"Ann"}},
		{"Ada Rossi (12), Bea Rossi, 9, and Carl Fox, SJ (+ 1636)", []string{"Ada Rossi", "Bea Rossi", "Carl Fox"}},
		{"Simone Adami, a blind beggar", []string{"Simone Adami"}},
		{"two shepherdesses", []string{"two shepherdesses"}},
		{"More than 200,000 (Christians and Muslims)", []string{"More than 200000"}},
		{"Jean Dupont - shepherd", []string{"Jean Dupont"}},
		{"N.A.", []string{}},
		{"unknown", []string{}},
		{"-", []string{}},
		{"", []string{}},
	}
	for _, tt := range tests {
		got := SplitVisionaries(tt.in)
		if got == nil {
			t.Errorf("SplitVisionaries(%q) returned nil, want non-nil", tt.in)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("SplitVisionaries(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"Lourdes":                    "lourdes",
		"Fátima":                     "fatima",
		"Saint-Étienne-le-Laus":      "saint-etienne-le-laus",
		"Gietrzwałd":                 "gietrzwald",
		"Paris (Rue du Bac)":         "paris-rue-du-bac",
		"  Our Lady  of   Akita  ":   "our-lady-of-akita",
		"Notre-Dame d’Espérance":     "notre-dame-d-esperance",
		"Straße":                     "strasse",
		"!!!":                        "",
		"Warraq al-Hadar, Giza 2009": "warraq-al-hadar-giza-2009",
	}
	for in, want := range tests {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBaseSlug(t *testing.T) {
	if got := BaseSlug("Lourdes", "Our Lady of Lourdes", 1858); got != "lourdes-1858" {
		t.Errorf("got %q", got)
	}
	if got := BaseSlug("", "Our Lady of Lourdes", 1858); got != "our-lady-of-lourdes-1858" {
		t.Errorf("got %q", got)
	}
	if got := BaseSlug("", "", 40); got != "apparition-40" {
		t.Errorf("got %q", got)
	}
}

func TestAssignSlugsIsDeterministicAndUnique(t *testing.T) {
	mk := func(place, cc string, year int) Apparition {
		return Apparition{Place: place, Title: "T", CountryCode: cc, StartYear: year,
			Key: Slugify(place) + "|" + cc + "|" + itoa(year)}
	}
	input := []Apparition{
		mk("San José", "CR", 1950),
		mk("Lourdes", "FR", 1858),
		mk("San Jose", "US", 1950),
		mk("San José", "", 1950),
	}
	reversed := slices.Clone(input)
	slices.Reverse(reversed)

	AssignSlugs(input)
	AssignSlugs(reversed)

	got := map[string]string{}
	for _, a := range input {
		got[a.Key] = a.Slug
	}
	for _, a := range reversed {
		if got[a.Key] != a.Slug {
			t.Errorf("slug for %s depends on order: %q vs %q", a.Key, got[a.Key], a.Slug)
		}
	}
	want := map[string]string{
		"lourdes|FR|1858":  "lourdes-1858",
		"san-jose|CR|1950": "san-jose-1950-cr",
		"san-jose|US|1950": "san-jose-1950-us",
		"san-jose||1950":   "san-jose-1950",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("slug for %s = %q, want %q", k, got[k], w)
		}
	}
}

func TestSplitLocation(t *testing.T) {
	tests := []struct {
		location, country          string
		place, region, wantCountry string
		wantError                  bool
	}{
		{"Lourdes", "France", "Lourdes", "", "France", false},
		{"Lourdes, Hautes-Pyrénées", "France", "Lourdes", "Hautes-Pyrénées", "France", false},
		{"Lourdes, France", "France", "Lourdes", "", "France", false},
		{"Akita, Japan", "", "Akita", "", "Japan", false},
		{"Betania, Miranda, Venezuela", "", "Betania", "Miranda", "Venezuela", false},
		{"Kibeho (Rwanda)", "", "Kibeho", "", "Rwanda", false},
		{"Paris (Rue du Bac)", "France", "Paris", "Rue du Bac", "France", false},
		{"Zeitoun, Cairo", "", "Zeitoun", "Cairo", "", false},
		{"", "Spain", "", "", "Spain", false},
		{"PALMA DE MALLORCA (SPAIN)", "", "Palma de Mallorca", "", "Spain", false},
		{"Cremona (Lombardy)", "", "Cremona", "Lombardy", "Italy", false},
		{"Bonito (Campania/Italy)", "", "Bonito", "Campania", "Italy", false},
		{"Basella, Lombardy, Diocese of Bergamo (Italy)", "", "Basella", "Lombardy", "Italy", false},
		{"Ft. Worth, Texas USA", "", "Ft. Worth", "Texas", "USA", false},
		{"Eastpointe, MI", "", "Eastpointe", "MI", "United States", false},
		{"Adana (Cilicia", "", "Adana", "Cilicia", "Turkey", false},
		{"Baltimore (USA).", "", "Baltimore", "", "Usa", false},
		{"", "", "", "", "", true},
	}
	for _, tt := range tests {
		place, region, country, err := splitLocation(tt.location, tt.country)
		if (err != nil) != tt.wantError {
			t.Errorf("splitLocation(%q, %q) error = %v, wantError %v", tt.location, tt.country, err, tt.wantError)
			continue
		}
		if place != tt.place || region != tt.region || country != tt.wantCountry {
			t.Errorf("splitLocation(%q, %q) = %q, %q, %q; want %q, %q, %q",
				tt.location, tt.country, place, region, country, tt.place, tt.region, tt.wantCountry)
		}
	}
}

func TestMergePrefersMostSpecificStatus(t *testing.T) {
	century := Apparition{
		Key: "fatima|PT|1917", Title: "Fatima", Place: "Fatima", StartYear: 1917,
		ApprovalStatus: StatusNoDecision, ApprovalNote: "", DateText: "1917",
		Visionaries: []string{"Lucia dos Santos"}, SourceURL: "https://x/list.html",
		Lists: []string{"20th-century"},
	}
	vatican := Apparition{
		Key: "fatima|PT|1917", Title: "Our Lady of Fátima", Place: "Fátima", StartYear: 1917,
		ApprovalStatus: StatusVatican, ApprovalNote: "Vatican approved", DateText: "May 13 - Oct 13, 1917",
		Visionaries: []string{"Lúcia dos Santos", "Jacinta Marto"}, SourceURL: "https://x/fatima.html",
		hasDetailURL: true, Lists: []string{"vatican"},
	}
	got := Merge([]Apparition{century, vatican})
	if len(got) != 1 {
		t.Fatalf("Merge returned %d records, want 1", len(got))
	}
	m := got[0]
	if m.ApprovalStatus != StatusVatican || m.ApprovalNote != "Vatican approved" {
		t.Errorf("status = %q (%q), want vatican", m.ApprovalStatus, m.ApprovalNote)
	}
	if m.SourceURL != "https://x/fatima.html" {
		t.Errorf("source = %q, want detail page", m.SourceURL)
	}
	if m.DateText != "May 13 - Oct 13, 1917" {
		t.Errorf("date text = %q", m.DateText)
	}
	if !slices.Equal(m.Visionaries, []string{"Lucia dos Santos", "Jacinta Marto"}) {
		t.Errorf("visionaries = %q", m.Visionaries)
	}
	if !slices.Equal(m.Lists, []string{"20th-century", "vatican"}) {
		t.Errorf("lists = %q", m.Lists)
	}
	if m.Slug != "fatima-1917" {
		t.Errorf("slug = %q", m.Slug)
	}
}

func equalPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func fmtPtr(p *int) string {
	if p == nil {
		return "nil"
	}
	return itoa(*p)
}
