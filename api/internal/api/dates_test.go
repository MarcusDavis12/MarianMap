package api

import "testing"

func TestStartMonthDay(t *testing.T) {
	// 0 stands for nil.
	tests := []struct {
		text       string
		month, day int32
	}{
		{"Aug 4, 1933", 8, 4},
		{"Sept 15, 1967", 9, 15},
		{"May 13, 1917 - October 13, 1917", 5, 13},
		{"Feb 7th, 1991", 2, 7},
		{"March 29,1939", 3, 29},
		{"c. March 24, 1150", 3, 24},
		{"Sat. Aug 21, 1982 - November 1982", 8, 21},
		{"August 10, 258", 8, 10},
		{"May 1988", 5, 0},
		{"October 1859 - October 9, 1859", 10, 0},
		{"Feb 29, 1948", 2, 29},
		{"Feb 30, 1948", 2, 0},
		{"1919 , Feb 22, 1938", 0, 0},
		{"Pentecost 1513", 0, 0},
		{"Mayence 1513", 0, 0},
		{"1958", 0, 0},
		{"", 0, 0},
	}
	value := func(p *int32) int32 {
		if p == nil {
			return 0
		}
		return *p
	}
	for _, tt := range tests {
		month, day := startMonthDay(&tt.text)
		if value(month) != tt.month || value(day) != tt.day {
			t.Errorf("startMonthDay(%q) = %d, %d, want %d, %d", tt.text, value(month), value(day), tt.month, tt.day)
		}
	}
	if month, day := startMonthDay(nil); month != nil || day != nil {
		t.Error("startMonthDay(nil) is not nil")
	}
}
