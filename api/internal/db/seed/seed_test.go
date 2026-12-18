package seed

import "testing"

func TestApparitionsAreValid(t *testing.T) {
	params, err := Apparitions()
	if err != nil {
		t.Fatalf("Apparitions: %v", err)
	}
	if len(params) < 15 {
		t.Fatalf("got %d seed apparitions, want at least 15", len(params))
	}
	for _, p := range params {
		if p.Summary != nil {
			t.Errorf("%s: summary must be empty for now", p.Slug)
		}
		if p.Lat == nil || p.Lon == nil {
			t.Errorf("%s: missing coordinates", p.Slug)
		}
	}
}
