package api

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// reStartDate finds a month name, with the number after it, before any other
// number: in "1919, Feb 22, 1938" the month is not that of the start.
var reStartDate = regexp.MustCompile(`(?i)^[^\d]*?\b(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\b\.?\s*(\d*)`)

var monthNumbers = map[string]time.Month{
	"jan": time.January, "feb": time.February, "mar": time.March, "apr": time.April,
	"may": time.May, "jun": time.June, "jul": time.July, "aug": time.August,
	"sep": time.September, "oct": time.October, "nov": time.November, "dec": time.December,
}

// startMonthDay reads the month and day an apparition began from the source's
// date text. Either is nil when the text does not give it; a day is never
// returned without its month.
func startMonthDay(dateText *string) (month, day *int32) {
	if dateText == nil {
		return nil, nil
	}
	match := reStartDate.FindStringSubmatch(*dateText)
	if match == nil {
		return nil, nil
	}
	m := monthNumbers[strings.ToLower(match[1][:3])]
	monthValue := int32(m)
	// A longer number is the year: "May 1988".
	if len(match[2]) == 0 || len(match[2]) > 2 {
		return &monthValue, nil
	}
	d, err := strconv.Atoi(match[2])
	// 2000 is a leap year, so 29 February counts as possible.
	if err != nil || d < 1 || time.Date(2000, m, d, 0, 0, 0, 0, time.UTC).Month() != m {
		return &monthValue, nil
	}
	dayValue := int32(d)
	return &monthValue, &dayValue
}
