package geocode

import "strings"

// corrections replaces the place queries of records whose place name is
// misspelled, outdated or shared with a better-known namesake, so Nominatim
// finds nothing or the wrong town. Keys are "place|country" in lower case.
// Only places whose identity is clear belong here. A value naming just the
// region or country marks a place that cannot be found, which keeps the
// point approximate rather than wrong.
var corrections = map[string]string{
	"ancienne lorette|canada":    "L'Ancienne-Lorette, Quebec, Canada",
	"assiut|egypt":               "Asyut, Egypt",
	"betania|venezuela":          "Finca Betania, Miranda, Venezuela",
	"bopfingen|germany":          "Flochberg, Bopfingen, Germany",
	"cacerces|spain":             "Cáceres, Spain",
	"calabro di mileto|italy":    "Mileto, Vibo Valentia, Italy",
	"cenusco sul naviglio|italy": "Cernusco sul Naviglio, Italy",
	"chiogga|italy":              "Chioggia, Italy",
	"clermont-ferramd|france":    "Clermont-Ferrand, France",
	"dong lu|china":              "China", // Donglu, Hebei; Nominatim finds a namesake
	"edenvale|south africa":      "Edenvale, Gauteng, South Africa",
	"faenza|italy":               "Faenza, Italy",
	"filippsdorf|czech republic": "Filipov, Jiříkov, Czech Republic",
	"finstad|sweden":             "Finsta, Norrtälje, Sweden",
	"fontgombault abbey|france":  "Fontgombault, France",
	"gabal dronka|egypt":         "درنكة, أسيوط, Egypt",
	"guáitara canyon|colombia":   "Santuario de Las Lajas, Ipiales, Colombia",
	"hazelton|united states":     "Hazleton, Luzerne County, PA, United States",
	"hrushiv|ukraine":            "Грушів, Дрогобицький район, Ukraine",
	"lavang|vietnam":             "La Vang, Quảng Trị, Vietnam",
	"lichen|poland":              "Licheń Stary, Poland",
	"liguria|italy":              "Liguria, Italy",
	"lyons|france":               "Lyon, France",
	"marienfried|germany":        "Pfaffenhofen an der Roth, Germany",
	"monaco von bayern|germany":  "München, Germany",
	"monte virgine|italy":        "Santuario di Montevergine, Italy",
	"montserrat|spain":           "Monestir de Montserrat, Spain",
	"mozul|iraq":                 "Mosul, Iraq",
	"natividade|brazil":          "Natividade, Rio de Janeiro, Brazil",
	"nursia|italy":               "Norcia, Italy",
	"peñablanca|chile":           "Peñablanca, Villa Alemana, Chile",
	"porto-san-stefano|italy":    "Porto Santo Stefano, Italy",
	"querrien|france":            "Querrien, La Prénessaye, France",
	"shoubra|egypt":              "Shubra, Cairo, Egypt",
	"vailankanni|india":          "Velankanni, Nagapattinam, Tamil Nadu, India",
	"wu fung chi|taiwan":         "五峰旗, 礁溪鄉, Taiwan",
	"zarvanytsia|ukraine":        "Зарваниця, Тернопільська область, Ukraine",
	"zo-se|china":                "佘山, 松江区, China",
}

func correction(loc Location) (string, bool) {
	q, ok := corrections[strings.ToLower(strings.TrimSpace(loc.Place)+"|"+strings.TrimSpace(loc.Country))]
	return q, ok
}
