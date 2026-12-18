package db

// ApprovalStatus is a normalized approval_status value from docs/contract.md.
type ApprovalStatus struct {
	Value string
	Label string
}

// ApprovalStatuses lists every allowed approval_status, in display order. It
// mirrors the CHECK constraint on apparitions.approval_status.
var ApprovalStatuses = []ApprovalStatus{
	{Value: "vatican", Label: "Vatican approved"},
	{Value: "bishop", Label: "Approved by local bishop"},
	{Value: "faith_expression", Label: "Approved for faith expression"},
	{Value: "coptic", Label: "Approved by Coptic Orthodox Church"},
	{Value: "traditional", Label: "Traditionally recognized"},
	{Value: "negative", Label: "Negative decision"},
	{Value: "no_decision", Label: "No decision / unknown"},
}

// ApprovalStatusLabel returns the human-readable label for an approval_status
// value, and false if the value is not one of ApprovalStatuses.
func ApprovalStatusLabel(value string) (string, bool) {
	for _, s := range ApprovalStatuses {
		if s.Value == value {
			return s.Label, true
		}
	}
	return "", false
}
