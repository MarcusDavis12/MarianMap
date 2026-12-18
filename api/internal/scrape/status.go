package scrape

import (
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

// statusRule maps raw status text containing any of the phrases to a status.
type statusRule struct {
	status  string
	phrases []string
}

// statusRules are tried in order against the folded, lower-case status text;
// the first rule with a matching phrase wins. The order matters: negative
// wording ("not approved", "constat de non supernaturalitate") must be caught
// before the generic "approved", and specific approvers (Coptic, Vatican)
// before the bishop rule.
var statusRules = []statusRule{
	{StatusNoDecision, []string{"no decision", "no official decision", "undecided", "under investigation", "investigation ongoing", "pending", "unknown", "not yet"}},
	{StatusNegative, []string{"negative", "not approved", "unapproved", "disapproved", "condemned", "rejected", "constat de non", "non constat", "not supernatural", "false"}},
	{StatusCoptic, []string{"coptic"}},
	{StatusFaithExpression, []string{"faith expression", "expression of faith", "expressions of faith", "prae oculis", "nihil obstat"}},
	{StatusVatican, []string{"vatican", "holy see", "papal", "pope", "rome", "congregation for the doctrine", "dicastery"}},
	{StatusBishop, []string{"bishop", "diocesan", "local ordinary", "archbishop", "approved", "constat de supernaturalitate", "worthy of belief"}},
	{StatusTraditional, []string{"traditional", "tradition", "ancient", "devotion", "cult permitted", "recognized"}},
}

// NormalizeStatus maps raw approval-status text from the source to one of
// the contract's statuses. When the text is empty or unrecognised, hint (the
// status implied by the list the row came from) is used, and failing that
// StatusNoDecision. The raw text is kept by callers as approval_note.
func NormalizeStatus(raw, hint string) string {
	if key := foldKey(raw); key != "" {
		for _, rule := range statusRules {
			for _, p := range rule.phrases {
				if containsWord(key, p) {
					return rule.status
				}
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
