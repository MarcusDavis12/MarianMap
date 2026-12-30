package scrape

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// CleanText trims s and collapses every run of whitespace (including
// non-breaking spaces, tabs and newlines from the HTML source) to a single
// space.
func CleanText(s string) string {
	s = strings.ReplaceAll(s, "\u00ad", "") // soft hyphens
	return strings.Join(strings.FieldsFunc(s, isSpace), " ")
}

func isSpace(r rune) bool {
	return unicode.IsSpace(r) || r == '\u00a0' || r == '\u200b'
}

// foldSpecial covers letters that do not decompose into a base letter plus
// a combining mark, so norm.NFD alone would drop or keep them.
var foldSpecial = strings.NewReplacer(
	"ß", "ss", "æ", "ae", "Æ", "AE", "œ", "oe", "Œ", "OE",
	"ø", "o", "Ø", "O", "ł", "l", "Ł", "L", "đ", "d", "Đ", "D",
	"ð", "d", "Ð", "D", "þ", "th", "Þ", "Th", "ı", "i",
	"\u2019", "'", "\u2018", "'", "\u201c", "\"", "\u201d", "\"",
)

// ASCIIFold strips accents and replaces special letters with their closest
// ASCII spelling: "Fátima" -> "Fatima", "Međugorje" -> "Medugorje".
// Characters with no ASCII equivalent are kept.
func ASCIIFold(s string) string {
	s = foldSpecial.Replace(s)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return out
}

// foldKey is the comparison form used for lookups: accent-folded, lower
// case, whitespace-collapsed.
func foldKey(s string) string {
	return strings.ToLower(CleanText(ASCIIFold(s)))
}
