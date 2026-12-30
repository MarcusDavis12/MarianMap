package scrape

import "strings"

// Country is a country as stored in the database: its current English name
// and ISO 3166-1 alpha-2 code.
type Country struct {
	Name string
	Code string
}

// countries maps folded (lower-case, accent-free) names to countries. It
// lists current names, common variants, and historical names that appear in
// apparition lists. Choices for historical names:
//
//   - A historical state maps to the present-day country that holds most of
//     its apparition sites: Yugoslavia -> Serbia, USSR -> Russia,
//     Czechoslovakia -> Czech Republic, Austria-Hungary -> Austria. Sites now in
//     a different country are corrected by placeOverrides below (Medjugorje
//     is in Bosnia and Herzegovina, for example).
//   - England, Scotland, Wales and Northern Ireland map to the United Kingdom;
//     the constituent country is kept as the region (see ResolveCountry).
//   - "Holy Land" and "Palestine" map to the State of Palestine (PS); places
//     in today's Israel can be corrected in placeOverrides.
//   - Renamed countries use their current name: Zaire -> DR Congo, Burma ->
//     Myanmar, Ceylon -> Sri Lanka, Persia -> Iran, Formosa -> Taiwan.
var countries = map[string]Country{}

// countryTable is the source for countries; each entry lists the canonical
// name first, then any aliases.
var countryTable = []struct {
	code  string
	names []string
}{
	{"AR", []string{"Argentina", "Later Argentina"}},
	{"AU", []string{"Australia"}},
	{"AT", []string{"Austria", "Austria-Hungary", "Austro-Hungarian Empire", "Autria"}},
	{"BE", []string{"Belgium"}},
	{"BO", []string{"Bolivia"}},
	{"BA", []string{"Bosnia and Herzegovina", "Bosnia-Herzegovina", "Bosnia & Herzegovina", "Bosnia", "Bosnia-Herzegovinia"}},
	{"BR", []string{"Brazil", "Brasil"}},
	{"BG", []string{"Bulgaria"}},
	{"BI", []string{"Burundi"}},
	{"CM", []string{"Cameroon"}},
	{"CA", []string{"Canada", "Canda"}},
	{"CL", []string{"Chile", "Chili"}},
	{"CN", []string{"China", "People's Republic of China"}},
	{"CO", []string{"Colombia", "Columbia"}},
	{"CD", []string{"Democratic Republic of the Congo", "DR Congo", "Congo-Kinshasa", "Zaire", "Belgian Congo"}},
	{"CG", []string{"Republic of the Congo", "Congo-Brazzaville", "Congo"}},
	{"CR", []string{"Costa Rica"}},
	{"CI", []string{"Côte d'Ivoire", "Ivory Coast", "Cote d'Ivoire"}},
	{"HR", []string{"Croatia"}},
	{"CU", []string{"Cuba"}},
	{"CY", []string{"Cyprus"}},
	{"CZ", []string{"Czech Republic", "Czechia", "Czechoslovakia", "Bohemia", "Moravia"}},
	{"DK", []string{"Denmark"}},
	{"DO", []string{"Dominican Republic"}},
	{"EC", []string{"Ecuador"}},
	{"EG", []string{"Egypt"}},
	{"SV", []string{"El Salvador", "San Salvador"}},
	{"ET", []string{"Ethiopia"}},
	{"FI", []string{"Finland"}},
	{"FR", []string{"France", "Francia"}},
	{"DE", []string{"Germany", "West Germany", "East Germany", "Prussia", "Bavaria"}},
	{"GH", []string{"Ghana"}},
	{"GR", []string{"Greece"}},
	{"GT", []string{"Guatemala"}},
	{"HT", []string{"Haiti"}},
	{"HN", []string{"Honduras"}},
	{"HU", []string{"Hungary"}},
	{"IN", []string{"India"}},
	{"ID", []string{"Indonesia"}},
	{"IR", []string{"Iran", "Persia"}},
	{"IQ", []string{"Iraq"}},
	{"IE", []string{"Ireland", "Republic of Ireland", "Eire", "Irelande"}},
	{"IL", []string{"Israel"}},
	{"IT", []string{"Italy", "Papal States", "Italia", "Italiy"}},
	{"JM", []string{"Jamaica"}},
	{"JP", []string{"Japan"}},
	{"JO", []string{"Jordan"}},
	{"KZ", []string{"Kazakhstan"}},
	{"KE", []string{"Kenya"}},
	{"KR", []string{"South Korea", "Korea", "Republic of Korea"}},
	{"LV", []string{"Latvia"}},
	{"LB", []string{"Lebanon"}},
	{"LT", []string{"Lithuania"}},
	{"LU", []string{"Luxembourg"}},
	{"MT", []string{"Malta"}},
	{"MX", []string{"Mexico", "New Spain", "MX"}},
	{"MM", []string{"Myanmar", "Burma"}},
	{"NL", []string{"Netherlands", "The Netherlands", "Holland", "Paesi Bassi"}},
	{"NZ", []string{"New Zealand"}},
	{"NI", []string{"Nicaragua"}},
	{"NG", []string{"Nigeria"}},
	{"MK", []string{"North Macedonia", "Macedonia"}},
	{"NO", []string{"Norway"}},
	{"PK", []string{"Pakistan"}},
	{"PS", []string{"Palestine", "State of Palestine", "Holy Land", "West Bank"}},
	{"PA", []string{"Panama"}},
	{"PY", []string{"Paraguay"}},
	{"PE", []string{"Peru"}},
	{"PH", []string{"Philippines", "The Philippines", "Phillipines", "Phllipines"}},
	{"PL", []string{"Poland"}},
	{"PT", []string{"Portugal"}},
	{"PR", []string{"Puerto Rico"}},
	{"RO", []string{"Romania", "Rumania"}},
	{"RU", []string{"Russia", "Russian Federation", "USSR", "U.S.S.R.", "Soviet Union", "Russian Empire"}},
	{"RW", []string{"Rwanda"}},
	{"SM", []string{"San Marino"}},
	{"RS", []string{"Serbia", "Yugoslavia", "Kingdom of Yugoslavia", "Serbia and Montenegro"}},
	{"SG", []string{"Singapore"}},
	{"SK", []string{"Slovakia"}},
	{"SI", []string{"Slovenia"}},
	{"ZA", []string{"South Africa"}},
	{"ES", []string{"Spain", "España"}},
	{"LK", []string{"Sri Lanka", "Ceylon"}},
	{"SE", []string{"Sweden"}},
	{"CH", []string{"Switzerland"}},
	{"SY", []string{"Syria", "Syroa"}},
	{"TW", []string{"Taiwan", "Formosa"}},
	{"TZ", []string{"Tanzania", "United Republic of Tanzania"}},
	{"TH", []string{"Thailand", "Siam"}},
	{"TR", []string{"Turkey", "Türkiye", "Ottoman Empire"}},
	{"UG", []string{"Uganda"}},
	{"UA", []string{"Ukraine"}},
	{"GB", []string{"United Kingdom", "UK", "U.K.", "Great Britain", "Britain", "England", "Scotland", "Wales", "Northern Ireland", "N. Ireland"}},
	{"US", []string{"United States", "USA", "U.S.A.", "U.S.", "US", "United States of America", "America"}},
	{"UY", []string{"Uruguay"}},
	{"VA", []string{"Vatican City", "Holy See"}},
	{"VE", []string{"Venezuela"}},
	{"VN", []string{"Vietnam", "Viet Nam"}},
	{"ZM", []string{"Zambia"}},
	{"AL", []string{"Albania"}},
	{"DZ", []string{"Algeria"}},
	{"AG", []string{"Antigua and Barbuda", "Antigua"}},
	{"BF", []string{"Burkina Faso"}},
	{"MG", []string{"Madagascar"}},
	{"MA", []string{"Morocco"}},
	{"MZ", []string{"Mozambique"}},
	{"WS", []string{"Samoa"}},
	{"SN", []string{"Senegal"}},
	{"TG", []string{"Togo"}},
	{"ZW", []string{"Zimbabwe", "Rhodesia"}},
}

// ukNations are aliases of GB that are kept as the region, since they are
// more informative than "United Kingdom" alone.
var ukNations = map[string]bool{"england": true, "scotland": true, "wales": true, "northern ireland": true, "n ireland": true}

// regions maps folded names of regions and cities that the source gives in
// place of a country, as in "Cremona (Lombardy)", to the country.
var regions = map[string]string{
	"abruzzo":             "Italy",
	"apulia":              "Italy",
	"calabria":            "Italy",
	"campania":            "Italy",
	"emilia-romagna":      "Italy",
	"friuli":              "Italy",
	"lazio":               "Italy",
	"liguria":             "Italy",
	"lombardia":           "Italy",
	"lombardy":            "Italy",
	"marche":              "Italy",
	"piedmont":            "Italy",
	"piemonte":            "Italy",
	"puglia":              "Italy",
	"sardinia":            "Italy",
	"sicily":              "Italy",
	"trentino":            "Italy",
	"trentino alto adige": "Italy",
	"trento":              "Italy",
	"tuscany":             "Italy",
	"umbria":              "Italy",
	"veneto":              "Italy",
	"venice":              "Italy",
	"florence":            "Italy",
	"alsace":              "France",
	"brittany":            "France",
	"morbihan":            "France",
	"savoy":               "France",
	"flanders":            "Belgium",
	"constantinople":      "Turkey",
	"istanbul":            "Turkey",
	"asia minor":          "Turkey",
	"cilicia":             "Turkey",
	"edessa":              "Turkey",
	"rhodes":              "Greece",
	"dalmatia":            "Croatia",
	"siberia":             "Russia",
	"beirut":              "Lebanon",
	"alexandria":          "Egypt",
	"lower egypt":         "Egypt",
	"lucerne":             "Switzerland",
	"tel aviv":            "Israel",
	"nassau":              "Germany",
}

// usStates are the postal codes of the US states, matched in capitals only.
const usStates = " AL AK AZ AR CA CO CT DE FL GA HI ID IL IN IA KS KY LA ME MD MA MI MN MS MO MT NE NV NH NJ NM NY NC ND OH OK OR PA RI SC SD TN TX UT VT VA WA WV WI WY "

// regionCountry returns the name of the country a region belongs to.
func regionCountry(name string) (string, bool) {
	if len(name) == 2 && strings.Contains(usStates, " "+name+" ") {
		return "United States", true
	}
	if foldKey(name) == "florida" {
		return "United States", true
	}
	c, ok := regions[foldKey(name)]
	return c, ok
}

// placeOverrides fixes the country of places listed under a historical
// state whose territory is now split, or under the wrong country. Keys are folded place names.
var placeOverrides = map[string]Country{
	"medjugorje":      {Name: "Bosnia and Herzegovina", Code: "BA"},
	"medugorje":       {Name: "Bosnia and Herzegovina", Code: "BA"},
	"hrushiv":         {Name: "Ukraine", Code: "UA"},
	"hrushiw":         {Name: "Ukraine", Code: "UA"},
	"zarvanytsia":     {Name: "Ukraine", Code: "UA"},
	"pochaiv":         {Name: "Ukraine", Code: "UA"},
	"siluva":          {Name: "Lithuania", Code: "LT"},
	"sluva":           {Name: "Lithuania", Code: "LT"},
	"kharkov":         {Name: "Ukraine", Code: "UA"},
	"maastricht":      {Name: "Netherlands", Code: "NL"},
	"aglona":          {Name: "Latvia", Code: "LV"},
	"marija bistrica": {Name: "Croatia", Code: "HR"},
	"trsat":           {Name: "Croatia", Code: "HR"},
	"zagreb":          {Name: "Croatia", Code: "HR"},
	"beirut":          {Name: "Lebanon", Code: "LB"},
	"nazareth":        {Name: "Israel", Code: "IL"},
}

func init() {
	for _, c := range countryTable {
		canonical := Country{Name: c.names[0], Code: c.code}
		for _, n := range c.names {
			countries[countryKey(n)] = canonical
		}
	}
}

// countryKey folds a country name for lookup: accents, case, a leading
// "the" and punctuation other than letters, digits and spaces are ignored.
func countryKey(s string) string {
	k := foldKey(s)
	k = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == ' ':
			return r
		case r == '-' || r == '&' || r == '\'':
			return r
		}
		return -1
	}, k)
	k = strings.TrimPrefix(CleanText(k), "the ")
	return k
}

// LookupCountry returns the country for a name, or false if it is unknown.
func LookupCountry(name string) (Country, bool) {
	c, ok := countries[countryKey(name)]
	return c, ok
}

// ResolveCountry returns the country to store for an apparition at place
// whose source country text is raw. It applies placeOverrides first, then
// the name table. ok is false when raw is not a known country; the caller
// then keeps raw as the name and leaves the code empty. nation is set when
// raw named a UK constituent country, for use as the region.
func ResolveCountry(place, raw string) (c Country, nation string, ok bool) {
	if c, ok := placeOverrides[foldKey(place)]; ok {
		return c, "", true
	}
	c, ok = LookupCountry(raw)
	if ok && ukNations[countryKey(raw)] {
		nation = CleanText(raw)
	}
	return c, nation, ok
}
