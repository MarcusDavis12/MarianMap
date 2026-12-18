package api

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

const (
	// maxQueryLength caps the free-text search, in characters.
	maxQueryLength = 100
	// minYear and maxYear bound the from/to parameters. They are generous:
	// the point is to reject nonsense, not to second-guess the dataset.
	minYear = 1
	maxYear = 9999
)

// queryError is a client mistake in the query string; handlers turn it into
// a 400 response carrying its message.
type queryError struct{ msg string }

func (e *queryError) Error() string { return e.msg }

func badQuery(format string, args ...any) error {
	return &queryError{msg: fmt.Sprintf(format, args...)}
}

// parseApparitionQuery validates the query parameters of GET /api/apparitions
// (see docs/contract.md) and converts them into ListApparitions parameters.
// Unknown parameters are ignored; malformed known ones are a *queryError.
func parseApparitionQuery(values url.Values) (db.ListApparitionsParams, error) {
	var p db.ListApparitionsParams

	if raw, ok, err := single(values, "bbox"); err != nil {
		return p, err
	} else if ok {
		bbox, err := parseBBox(raw)
		if err != nil {
			return p, err
		}
		p.MinLon, p.MinLat, p.MaxLon, p.MaxLat = &bbox[0], &bbox[1], &bbox[2], &bbox[3]
	}

	var err error
	if p.YearFrom, err = parseYear(values, "from"); err != nil {
		return p, err
	}
	if p.YearTo, err = parseYear(values, "to"); err != nil {
		return p, err
	}
	if p.YearFrom != nil && p.YearTo != nil && *p.YearFrom > *p.YearTo {
		return p, badQuery("from (%d) must not be later than to (%d)", *p.YearFrom, *p.YearTo)
	}

	if p.Countries, err = parseCountries(values["country"]); err != nil {
		return p, err
	}
	if p.Statuses, err = parseStatuses(values["status"]); err != nil {
		return p, err
	}

	if raw, ok, err := single(values, "q"); err != nil {
		return p, err
	} else if ok {
		q := strings.TrimSpace(raw)
		if n := utf8.RuneCountInString(q); n > maxQueryLength {
			return p, badQuery("q must be at most %d characters, got %d", maxQueryLength, n)
		}
		if q != "" {
			p.Q = &q
		}
	}

	return p, nil
}

// single returns the value of a parameter that may appear at most once.
// ok is false when the parameter is absent.
func single(values url.Values, name string) (value string, ok bool, err error) {
	all, present := values[name]
	switch {
	case !present:
		return "", false, nil
	case len(all) > 1:
		return "", false, badQuery("%s must be given at most once", name)
	default:
		return all[0], true, nil
	}
}

// parseBBox parses "minLon,minLat,maxLon,maxLat" in WGS 84 degrees.
// Boxes crossing the antimeridian (minLon > maxLon) are not supported.
func parseBBox(raw string) ([4]float64, error) {
	var box [4]float64
	parts := strings.Split(raw, ",")
	if len(parts) != len(box) {
		return box, badQuery("bbox must be minLon,minLat,maxLon,maxLat")
	}
	names := [...]string{"minLon", "minLat", "maxLon", "maxLat"}
	for i, part := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return box, badQuery("bbox %s must be a number, got %q", names[i], part)
		}
		box[i] = v
	}

	minLon, minLat, maxLon, maxLat := box[0], box[1], box[2], box[3]
	switch {
	case minLon < -180 || maxLon > 180:
		return box, badQuery("bbox longitudes must be between -180 and 180")
	case minLat < -90 || maxLat > 90:
		return box, badQuery("bbox latitudes must be between -90 and 90")
	case minLon > maxLon:
		return box, badQuery("bbox minLon must not exceed maxLon")
	case minLat > maxLat:
		return box, badQuery("bbox minLat must not exceed maxLat")
	}
	return box, nil
}

// parseYear parses an optional single year parameter.
func parseYear(values url.Values, name string) (*int32, error) {
	raw, ok, err := single(values, name)
	if err != nil || !ok {
		return nil, err
	}
	year, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
	if err != nil {
		return nil, badQuery("%s must be a whole year, got %q", name, raw)
	}
	if year < minYear || year > maxYear {
		return nil, badQuery("%s must be between %d and %d", name, minYear, maxYear)
	}
	y := int32(year)
	return &y, nil
}

// parseCountries validates repeated country parameters as ISO 3166-1
// alpha-2 codes, upper-casing them to match the stored codes. It returns nil
// (no filter) when the parameter is absent.
func parseCountries(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	codes := make([]string, 0, len(raw))
	for _, r := range raw {
		code := strings.ToUpper(strings.TrimSpace(r))
		if !isAlpha2(code) {
			return nil, badQuery("country must be a two-letter ISO 3166-1 code, got %q", r)
		}
		codes = append(codes, code)
	}
	return codes, nil
}

func isAlpha2(code string) bool {
	return len(code) == 2 &&
		code[0] >= 'A' && code[0] <= 'Z' &&
		code[1] >= 'A' && code[1] <= 'Z'
}

// parseStatuses validates repeated status parameters against the normalized
// approval statuses. It returns nil (no filter) when the parameter is absent.
func parseStatuses(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	statuses := make([]string, 0, len(raw))
	for _, r := range raw {
		status := strings.TrimSpace(r)
		if _, ok := db.ApprovalStatusLabel(status); !ok {
			return nil, badQuery("unknown status %q", r)
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}
