package main

import (
	"slices"
	"testing"
)

func TestParseOrigins(t *testing.T) {
	tests := []struct {
		raw  string
		want []string
	}{
		{"http://localhost:5173", []string{"http://localhost:5173"}},
		{" http://a.test/ , https://b.test,, ", []string{"http://a.test", "https://b.test"}},
		{"*", []string{"*"}},
		{"", nil},
	}
	for _, tt := range tests {
		if got := parseOrigins(tt.raw); !slices.Equal(got, tt.want) {
			t.Errorf("parseOrigins(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
