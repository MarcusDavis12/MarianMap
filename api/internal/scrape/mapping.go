package scrape

// This file is the single place that maps the header wording of Miracle
// Hunter's list tables to fields. The list pages that have no header row are
// read by layouts.go instead. If the site changes, run
// `go run ./cmd/ingest load -dry-run` and read the warnings: rows skipped as
// malformed usually mean a column was not recognised.
//
// Nothing outside this file should hard-code column positions or wording.

// Field is a logical column the parser knows how to use.
type Field int

// The logical columns of an apparition list. Only FieldDate and one of
// FieldPlace or FieldTitle are required for a table to be parsed; every other
// column is optional.
const (
	FieldDate        Field = iota // year or date range, e.g. "1858", "1981-present"
	FieldTitle                    // name of the apparition, e.g. "Our Lady of Lourdes"
	FieldPlace                    // locality, possibly "Place, Region, Country"
	FieldCountry                  // country, when it has its own column
	FieldVisionaries              // seers, comma/"and" separated
	FieldStatus                   // approval status text
)

func (f Field) String() string {
	switch f {
	case FieldDate:
		return "date"
	case FieldTitle:
		return "title"
	case FieldPlace:
		return "place"
	case FieldCountry:
		return "country"
	case FieldVisionaries:
		return "visionaries"
	case FieldStatus:
		return "status"
	}
	return "unknown"
}

// ColumnAliases maps each Field to the header texts that identify it. Header
// cells are lower-cased, whitespace-collapsed and accent-folded before
// matching; a header matches when it equals an alias or contains it as a
// whole word. Earlier aliases win when one header matches several fields, and
// fields are tried in the order of fieldOrder, so put specific words before
// generic ones ("country" is checked before "location").
var ColumnAliases = map[Field][]string{
	FieldDate:        {"year", "years", "date", "dates", "when"},
	FieldTitle:       {"title", "apparition", "name", "approved apparition", "marian apparition"},
	FieldCountry:     {"country", "nation"},
	FieldPlace:       {"location", "place", "site", "city", "town", "where"},
	FieldVisionaries: {"visionaries", "visionary", "people involved", "seers", "seer", "witnesses", "witness"},
	FieldStatus:      {"status", "approval", "church status", "decision", "verdict", "recognition"},
}

// fieldOrder is the order in which header cells are tested against
// ColumnAliases. Country is tested before place so a "Country" header is not
// taken for a location, and status before title so "Approval status" is not
// read as a name.
var fieldOrder = []Field{FieldDate, FieldCountry, FieldVisionaries, FieldStatus, FieldPlace, FieldTitle}

// TableSelector selects candidate tables on a list page. Every match is
// examined; tables whose header row does not identify the required columns
// (layout tables, navigation, footers) are ignored.
const TableSelector = "table"

// HeaderCellSelector and DataCellSelector select the cells of a header row
// and of a data row. A row is treated as the header when it is the first row
// whose cells identify the required columns; rows before it are skipped.
const (
	HeaderCellSelector = "th, td"
	DataCellSelector   = "td, th"
)

// DetailLinkSelector finds the link to an apparition's own page inside a row.
// The link in the title cell is preferred, then the place cell, then any
// link in the row.
const DetailLinkSelector = "a[href]"
