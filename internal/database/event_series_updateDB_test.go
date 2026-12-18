package database

import (
	"bandplan/internal/models"
	"testing"
	"time"
)

func TestEventRecurrenceDate(t *testing.T) {
	anchor := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		recurrence models.EventRecurrence
		offset     int
		want       time.Time
	}{
		{
			name:       "weekly future",
			recurrence: models.EventRecurrenceWeekly,
			offset:     2,
			want:       time.Date(2026, time.February, 14, 0, 0, 0, 0, time.UTC),
		},
		{
			name:       "monthly clamps end of month",
			recurrence: models.EventRecurrenceMonthly,
			offset:     1,
			want:       time.Date(2026, time.February, 28, 0, 0, 0, 0, time.UTC),
		},
		{
			name:       "monthly previous",
			recurrence: models.EventRecurrenceMonthly,
			offset:     -1,
			want:       time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := eventRecurrenceDate(anchor, test.recurrence, test.offset)
			if !got.Equal(test.want) {
				t.Fatalf("eventRecurrenceDate() = %v; want %v", got, test.want)
			}
		})
	}
}

func TestApplyEventSchedulePreservesLocalTimeAcrossDST(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	eventDate := time.Date(2026, time.March, 1, 0, 0, 0, 0, location)
	start := time.Date(2026, time.March, 1, 19, 30, 0, 0, location)
	loadOut := time.Date(2026, time.March, 2, 1, 0, 0, 0, location)
	template := models.Event{
		EventDate:   eventDate,
		StartTime:   &start,
		LoadUpTime:  &start,
		DoorTime:    &start,
		LoadOutTime: &loadOut,
		CallTime:    &start,
		Timezone:    "America/New_York",
	}
	occurrenceDate := time.Date(2026, time.March, 15, 0, 0, 0, 0, location)

	var event models.Event
	applyEventSchedule(&event, template, occurrenceDate)

	if event.StartTime == nil {
		t.Fatal("start time is nil")
	}
	if event.StartTime.Hour() != 19 || event.StartTime.Minute() != 30 {
		t.Fatalf("start time = %v; want 19:30 local", event.StartTime)
	}
	if event.StartTime.Location().String() != location.String() {
		t.Fatalf("start location = %v; want %v", event.StartTime.Location(), location)
	}
	for name, got := range map[string]*time.Time{
		"load up": event.LoadUpTime,
		"doors":   event.DoorTime,
		"call":    event.CallTime,
	} {
		want := time.Date(2026, time.March, 15, 19, 30, 0, 0, location)
		if got == nil || !got.Equal(want) {
			t.Errorf("%s time = %v; want %v", name, got, want)
		}
	}
	wantLoadOut := time.Date(2026, time.March, 16, 1, 0, 0, 0, location)
	if event.LoadOutTime == nil || !event.LoadOutTime.Equal(wantLoadOut) {
		t.Errorf("load out time = %v; want %v", event.LoadOutTime, wantLoadOut)
	}
}
