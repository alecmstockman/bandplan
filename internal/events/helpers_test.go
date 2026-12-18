package events

import (
	"bandplan/internal/models"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseEventDatesRejectsEndTimeWithoutStartTime(t *testing.T) {
	_, _, _, _, err := parseEventDates(
		"2026-11-29",
		"",
		"",
		"21:00",
		time.UTC,
	)
	if err == nil {
		t.Fatal("parseEventDates() error = nil; want an end-time-without-start-time error")
	}
	if !strings.Contains(err.Error(), "start time is required") {
		t.Fatalf("parseEventDates() error = %q; want start time is required", err)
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
			got, err := setLengthToSeconds(test.value)
			if test.wantError {
				if err == nil {
					t.Fatalf("setLengthToSeconds(%q) error = nil; want error", test.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("setLengthToSeconds(%q) error = %v", test.value, err)
			}
			if got != test.wantSeconds {
				t.Fatalf("setLengthToSeconds(%q) = %d; want %d", test.value, got, test.wantSeconds)
			}
		})
	}
}

func TestSplitEventsOrdersByStart(t *testing.T) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	future := today.AddDate(0, 0, 2)
	previous := today.AddDate(0, 0, -2)
	futureMorning, futureEvening := future.Add(9*time.Hour), future.Add(19*time.Hour)
	previousMorning, previousEvening := previous.Add(9*time.Hour), previous.Add(19*time.Hour)

	upcoming, past := splitEvents([]models.Event{
		{Name: "Future evening", EventDate: future, StartTime: &futureEvening, Timezone: "UTC"},
		{Name: "Older event", EventDate: previous.AddDate(0, 0, -1), Timezone: "UTC"},
		{Name: "Previous morning", EventDate: previous, StartTime: &previousMorning, Timezone: "UTC"},
		{Name: "Later event", EventDate: future.AddDate(0, 0, 1), Timezone: "UTC"},
		{Name: "Previous all day", EventDate: previous, Timezone: "UTC"},
		{Name: "Future morning", EventDate: future, StartTime: &futureMorning, Timezone: "UTC"},
		{Name: "Previous evening", EventDate: previous, StartTime: &previousEvening, Timezone: "UTC"},
		{Name: "Future all day", EventDate: future, Timezone: "UTC"},
	})

	names := func(events []models.Event) []string {
		var names []string
		for _, event := range events {
			names = append(names, event.Name)
		}
		return names
	}
	if got, want := names(upcoming), []string{"Future all day", "Future morning", "Future evening", "Later event"}; !slices.Equal(got, want) {
		t.Errorf("upcoming events = %v, want %v", got, want)
	}
	if got, want := names(past), []string{"Previous evening", "Previous morning", "Previous all day", "Older event"}; !slices.Equal(got, want) {
		t.Errorf("past events = %v, want %v", got, want)
	}
}

func TestEventIsPast(t *testing.T) {

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)
	twoDaysAgo := today.AddDate(0, 0, -2)
	tomorrow := today.AddDate(0, 0, 1)

	tests := []struct {
		name     string
		input    models.Event
		expected bool
	}{
		{
			name: "event yesterday",
			input: models.Event{
				EventDate: yesterday,
				Timezone:  "UTC",
			},
			expected: true,
		},
		{
			name: "event today",
			input: models.Event{
				EventDate: today,
				Timezone:  "UTC",
			},
			expected: false,
		},
		{
			name: "event tomorrow",
			input: models.Event{
				EventDate: tomorrow,
				Timezone:  "UTC",
			},
			expected: false,
		},
		{
			name: "time earlier today is ignored",
			input: models.Event{
				EventDate: today.Add(time.Hour),
				Timezone:  "UTC",
			},
			expected: false,
		},
		{
			name: "multi-day event ended yesterday",
			input: models.Event{
				EventDate: twoDaysAgo,
				EndDate:   &yesterday,
				Timezone:  "UTC",
			},
			expected: true,
		},
		{
			name: "multi-day event ends today",
			input: models.Event{
				EventDate: yesterday,
				EndDate:   &today,
				Timezone:  "UTC",
			},
			expected: false,
		},
		{
			name: "multi-day event ends tomorrow",
			input: models.Event{
				EventDate: yesterday,
				EndDate:   &tomorrow,
				Timezone:  "UTC",
			},
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := eventIsPast(tt.input)

			if got != tt.expected {
				t.Errorf(
					"eventIsPast(%v) = %t; want %t",
					tt.input,
					got,
					tt.expected,
				)
			}
		})
	}
}
