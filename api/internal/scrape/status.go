package scrape

import (
	"regexp"
	"slices"
	"strings"

	"github.com/marcusdavis12/marianmap/api/internal/db"
)

// Normalized approval statuses (docs/contract.md).
const (
	StatusVatican         = "vatican"
	StatusBishop          = "bishop"
	StatusFaithExpression = "faith_expression"
	StatusCoptic          = "coptic"
	StatusTraditional     = "traditional"
	StatusNegative        = "negative"
	StatusNoDecision      = "no_decision"
)

// statusRules are tried in order against the folded, lower-case status text;
// the first match wins. They err towards "no decision": which apparitions are
// approved is decided by the site's own approval lists (see Normalize), so a
// remark that merely mentions a bishop, an imprimatur or a new church must not
// be read as approval. The order matters:
//
//   - Approval for faith expression comes first because it is often reported
//     after an earlier "not established as supernatural".
//   - Text that opens with "no decision" is settled by that opening, whatever
//     detail follows.
//   - Negative wording is caught before any wording of approval.
//   - "Not established as supernatural" (non constat) leaves the question open,
//     unlike "established as not supernatural" (constat de non), so it counts
//     as no decision. The wording itself is kept as the note.
var statusRules = []struct {
	status string
	re     *regexp.Regexp
}{
	{StatusFaithExpression, regexp.MustCompile(`\bfaith expression\b|\bexpressions? of faith\b|\bprae oculis\b`)},
	{StatusNoDecision, regexp.MustCompile(`^(?:no (?:deci|official|formal|investigation)|not (?:yet )?investigated|not yet|uninvestigated|undecided|pending|unknown|under (?:investigation|review))`)},
	{StatusNegative, regexp.MustCompile(`\bnegative\b|\bnot supernatural\b|\bconstat de non\b|\b(?:not |un|dis)approved\b|\bcondemned\b|\brejected\b|\bprohibited\b`)},
	{StatusNoDecision, regexp.MustCompile(`\bnot established as super|\bnon constat\b|\binvestigation\b|\bunder review\b|\bcommission\b`)},
	{StatusCoptic, regexp.MustCompile(`\bcoptic\b.*\bapproved\b|\bapproved by (?:the )?coptic\b`)},
	{StatusVatican, regexp.MustCompile(`\bvatican approved\b|\bapproved by (?:the )?(?:vatican|holy see|pope)\b`)},
	{StatusBishop, regexp.MustCompile(`^approved$|\bapproved by (?:the )?(?:local )?(?:arch)?bishop\b|\bestablished as supernatural\b|^approval by\b|\brecognized by the bishop\b`)},
	{StatusTraditional, regexp.MustCompile(`^traditional`)},
}

// NormalizeStatus maps raw approval-status text from the source to one of
// the contract's statuses. When the text is empty or unrecognised, hint (the
// status implied by the list the row came from) is used, and failing that
// StatusNoDecision. The raw text is kept by callers as approval_note.
func NormalizeStatus(raw, hint string) string {
	if key := foldKey(raw); key != "" {
		for _, rule := range statusRules {
			if rule.re.MatchString(key) {
				return rule.status
			}
		}
	}
	if IsStatus(hint) {
		return hint
	}
	return StatusNoDecision
}

// IsStatus reports whether s is a contract approval status.
func IsStatus(s string) bool {
	_, ok := db.ApprovalStatusLabel(s)
	return ok
}

// statusRank orders statuses from most to least specific for merging the
// same apparition found on several lists: a definite decision beats "no
// decision", and a higher authority beats a lower one. It follows the order
// of db.ApprovalStatuses; unknown values rank last.
func statusRank(s string) int {
	i := slices.IndexFunc(db.ApprovalStatuses, func(a db.ApprovalStatus) bool { return a.Value == s })
	if i < 0 {
		return len(db.ApprovalStatuses)
	}
	return i
}

// containsWord reports whether phrase occurs in s on word boundaries, so
// "rome" does not match "chromed" and "approved" does not match "unapproved".
func containsWord(s, phrase string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], phrase)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(phrase)
		if (start == 0 || !isWordByte(s[start-1])) && (end == len(s) || !isWordByte(s[end])) {
			return true
		}
		i = start + 1
	}
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}
