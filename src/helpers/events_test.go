package helpers

import (
	"strings"
	"testing"
	"time"
)

func TestParseEventDatesRejectsEndTimeWithoutStartTime(t *testing.T) {
	_, _, _, _, err := ParseEventDates(
		"2026-11-29",
		"",
		"",
		"21:00",
		time.UTC,
	)
	if err == nil {
		t.Fatal("ParseEventDates() error = nil; want an end-time-without-start-time error")
	}
	if !strings.Contains(err.Error(), "start time is required") {
		t.Fatalf("ParseEventDates() error = %q; want start time is required", err)
	}
}

func TestSetLengthToSeconds(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		wantSeconds int
		wantError   bool
	}{
		{name: "empty", value: "", wantSeconds: 0},
		{name: "zero", value: "0", wantSeconds: 0},
		{name: "regular set", value: "90", wantSeconds: 5400},
		{name: "maximum", value: "1440", wantSeconds: 86400},
		{name: "negative", value: "-1", wantError: true},
		{name: "over maximum", value: "1441", wantError: true},
		{name: "not a number", value: "abc", wantError: true},
		{name: "integer overflow", value: "999999999999999999999999", wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := SetLengthToSeconds(test.value)
			if test.wantError {
				if err == nil {
					t.Fatalf("SetLengthToSeconds(%q) error = nil; want error", test.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("SetLengthToSeconds(%q) error = %v", test.value, err)
			}
			if got != test.wantSeconds {
				t.Fatalf("SetLengthToSeconds(%q) = %d; want %d", test.value, got, test.wantSeconds)
			}
		})
	}
}
