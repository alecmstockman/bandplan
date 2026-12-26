package templates_test

import (
	"bandplan/internal/events"
	"bandplan/internal/models"
	"bandplan/internal/templates"
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestCalendarProfileStyleHeader(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "calendar.html", models.CalendarPageData{
		User: models.User{TimeZone: "UTC"},
	}); err != nil {
		t.Fatal(err)
	}
	html := output.String()
	header := regexp.MustCompile(`(?s)<header class="chat-main-header"[^>]*>.*?</header>`).FindString(html)
	for _, want := range []string{
		`<a class="chat-main-header-left bp-button" href="/" aria-label="Back to home">`,
		`<div class="chat-main-header-center">Calendar</div>`,
		`class="chat-main-header-right bp-button"`,
		`id="open-page-options"`,
		`aria-label="Calendar options"`,
		`aria-haspopup="dialog"`,
		`aria-controls="page-options-dialog"`,
	} {
		if !strings.Contains(header, want) {
			t.Errorf("profile-style header missing %s", want)
		}
	}
	if strings.Contains(html, `class="calendar-page-header"`) {
		t.Error("redundant calendar heading row must be removed")
	}
	for _, want := range []string{
		`id="calendar-toolbar-actions" hidden`,
		`id="open-calendar-filter"`,
		`id="calendar-new-event"`,
		`href="events/create?return=/calendar"`,
		`aria-label="Create event"`,
		`toolbarActions.appendChild(newEventButton)`,
		`toolbarActions.appendChild(filterButton)`,
		`left: "prev title next"`,
		`right: "dayGridMonth,timeGridWeek,timeGridDay,listMonth today"`,
		`titleFormat: { month: "long", year: "numeric" }`,
		`titleFormat: { month: "short", day: "numeric", year: "numeric" }`,
		`titleFormat: formatDayTitle`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("calendar toolbar missing %s", want)
		}
	}
	createEvent := regexp.MustCompile(`(?s)<a\s+id="calendar-new-event"[^>]*>.*?</a>`).FindString(html)
	if !strings.Contains(createEvent, "lucide-plus") || strings.Contains(createEvent, "+ Event") {
		t.Error("calendar create event link should show only a plus icon")
	}
	if header == "" {
		t.Error("missing profile-style header")
	}
	dialog := regexp.MustCompile(`(?s)<dialog id="page-options-dialog"[^>]*>.*?</dialog>`).FindString(html)
	for _, want := range []string{`aria-label="Calendar options"`, `id="page-copy-link"`, `<span aria-live="polite">Copy Link</span>`} {
		if !strings.Contains(dialog, want) {
			t.Errorf("options dialog missing %s", want)
		}
	}
	for _, script := range []string{"copy-link-feedback.js", "page-options.js"} {
		if !strings.Contains(html, `src="/static/js/`+script+`"`) {
			t.Errorf("missing script %s", script)
		}
	}
}

func TestEventPermissionButtons(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	buttonPattern := regexp.MustCompile(`(?s)<button\b[^>]*>`)
	for _, allowed := range []bool{false, true} {
		user := models.User{
			TimeZone: "UTC",
			Permissions: models.Permissions{
				CreateEvents: allowed,
				EditEvents:   allowed,
				DeleteEvents: allowed,
			},
		}
		page := events.EventPageData{User: user, Event: models.Event{EventID: "event-id", EventType: models.EventTypeShow}}
		tests := []struct {
			name string
			data any
		}{
			{"events.html", events.EventsPageData{User: user}},
			{"event.html", page},
			{"event-create.html", events.EventCreatePageData{User: user}},
			{"event-edit.html", events.EventEditPageData{EventPageData: page}},
		}
		for _, test := range tests {
			t.Run(test.name+map[bool]string{false: "/denied", true: "/allowed"}[allowed], func(t *testing.T) {
				var output bytes.Buffer
				if err := tmpl.ExecuteTemplate(&output, test.name, test.data); err != nil {
					t.Fatalf("render template: %v", err)
				}
				checked := 0
				for _, button := range buttonPattern.FindAllString(output.String(), -1) {
					if !strings.Contains(button, "danger") &&
						!strings.Contains(button, `class="setlist-add-header-right"`) {
						continue
					}
					checked++
					if disabled := strings.Contains(button, "disabled"); disabled == allowed {
						t.Errorf("allowed=%v: unexpected disabled state: %s", allowed, button)
					}
				}
				if checked == 0 {
					t.Fatal("no permission-controlled buttons checked")
				}
				if test.name == "events.html" && !allowed &&
					!strings.Contains(output.String(), `<button id="event-options-edit" class="setlists-popup-item" type="button" disabled>`) {
					t.Error("event edit control must be disabled")
				}
			})
		}
	}
}

func TestEventScheduleVisibility(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	start := time.Date(2026, time.December, 16, 19, 0, 0, 0, time.UTC)
	call := start.Add(-30 * time.Minute)

	for _, test := range []struct {
		name         string
		eventType    models.EventType
		callTime     *time.Time
		wantSchedule bool
		wantTickets  bool
	}{
		{"rehearsal with schedule", models.EventTypeRehearsal, &call, true, false},
		{"rehearsal with only a start time", models.EventTypeRehearsal, nil, false, false},
		{"practice with schedule", models.EventTypePractice, &call, true, false},
		{"practice with only a start time", models.EventTypePractice, nil, false, false},
		{"show with only a start time", models.EventTypeShow, nil, true, true},
		{"meeting with schedule", models.EventTypeMeeting, &call, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, "event.html", events.EventPageData{
				User: models.User{TimeZone: "UTC"},
				Event: models.Event{
					EventID: "event-id", EventType: test.eventType, Timezone: "UTC",
					StartTime: &start, CallTime: test.callTime,
				},
			}); err != nil {
				t.Fatal(err)
			}
			html := output.String()
			if got := strings.Contains(html, `<dl class="event-schedule">`); got != test.wantSchedule {
				t.Errorf("schedule visible = %t, want %t", got, test.wantSchedule)
			}
			if got := strings.Contains(html, `<dl class="event-tickets">`); got != test.wantTickets {
				t.Errorf("tickets visible = %t, want %t", got, test.wantTickets)
			}
			if test.wantSchedule && test.callTime != nil {
				if !strings.Contains(html, "<dt>Call Time:</dt>") || !strings.Contains(html, "6:30 PM UTC") {
					t.Error("populated Call Time is missing")
				}
				if strings.Contains(html, "<dt>Doors:</dt>") || strings.Contains(html, "<dt>Event End:</dt>") {
					t.Error("blank schedule fields are visible")
				}
			}
		})
	}
}

func TestEventNotesPage(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	for _, test := range []struct {
		name             string
		editing, canEdit bool
	}{
		{"view", false, true},
		{"read only", false, false},
		{"edit", true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			err := tmpl.ExecuteTemplate(&output, "event-notes.html", events.EventNotesPageData{
				Event: models.Event{
					EventID: "event-id", Name: "Event & Name",
					Notes: "First line\n<script>unsafe</script>",
				},
				CSRFToken: "csrf-token", CanEdit: test.canEdit, Editing: test.editing,
			})
			if err != nil {
				t.Fatal(err)
			}
			html := output.String()
			for _, want := range []string{
				"<!DOCTYPE html>", `<h1>Notes</h1>`,
				`id="event-notes-page"`, `hx-history="false"`,
				`href="/event?event-id=event-id"`,
				`class="event-notes-event-title">Event &amp; Name</h2>`,
				`/static/js/song-text.js`, `&lt;script&gt;unsafe&lt;/script&gt;`,
			} {
				if !strings.Contains(html, want) {
					t.Errorf("missing content %q", want)
				}
			}
			if got := strings.Contains(html, `aria-label="Edit Notes"`); got != (test.canEdit && !test.editing) {
				t.Error("unexpected header edit action")
			}
			if test.editing {
				for _, want := range []string{
					`hx-post="/event/notes/update"`, `hx-select="#event-notes-page"`,
					`name="event-id" value="event-id"`,
					`name="gorilla.csrf.Token" value="csrf-token"`,
					`data-text-editor`, `aria-label="Notes"`, `type="submit"`,
					`href="/event/notes?event-id=event-id"`,
				} {
					if !strings.Contains(html, want) {
						t.Errorf("missing editor content %q", want)
					}
				}
			} else if strings.Contains(html, "<textarea") {
				t.Error("read-only page contains an editor")
			}
		})
	}
}

func TestEventNotesViewLink(t *testing.T) {
	t.Chdir("../..")
	var output bytes.Buffer
	err := templates.Parse().ExecuteTemplate(&output, "event.html", events.EventPageData{
		User:  models.User{TimeZone: "UTC"},
		Event: models.Event{EventID: "event-id", EventType: models.EventTypeShow, Notes: "Event notes preview"},
	})
	if err != nil {
		t.Fatal(err)
	}
	section := regexp.MustCompile(`(?s)<section id="event-notes-card".*?</section>`).FindString(output.String())
	if section == "" {
		t.Fatal("missing event notes section")
	}
	for _, want := range []string{
		`class="event-display-card"`, `class="event-notes-card-header"`,
		`class="event-section-icon"`, `<svg`, `Notes`,
		`class="event-notes-view"`, `class="event-display-field-copy"`,
		`aria-label="Copy event notes"`, `class="event-notes-preview"`,
		`copyToClipboard('Event notes preview', this)`,
		`class="song-display-lyrics">Event notes preview</p>`,
		`href="/event/notes?event-id=event-id"`,
		`hx-get="/event/notes?event-id=event-id"`,
		`hx-target=".content-box"`, `hx-select="#event-notes-page"`,
	} {
		if !strings.Contains(section, want) {
			t.Errorf("missing notes navigation %q", want)
		}
	}
}

func TestEventAttendanceRoster(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()

	for _, test := range []struct {
		name      string
		total     int
		confirmed int
		summary   string
	}{
		{name: "empty"},
		{name: "single confirmation", total: 1, confirmed: 1, summary: "1 member confirmed"},
		{name: "everyone confirmed", total: 5, confirmed: 5, summary: "All 5 members confirmed"},
		{name: "pending response", total: 5, confirmed: 4},
	} {
		t.Run(test.name, func(t *testing.T) {
			attendance := make([]models.EventAttendance, test.total)
			for i := range attendance {
				attendance[i].DisplayName = "Band member"
				attendance[i].Status = models.EventAttendanceUnseen
				if i < test.confirmed {
					attendance[i].Status = models.EventAttendanceConfirmed
				}
			}

			data := events.EventPageData{
				User:            models.User{TimeZone: "UTC"},
				Event:           models.Event{EventID: "event-id", EventType: models.EventTypeShow},
				Attendance:      attendance,
				AttendanceCount: test.total,
				ConfirmedCount:  test.confirmed,
			}
			if len(attendance) > 0 {
				data.CurrentAttendance = &attendance[0]
			}
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, "event.html", data); err != nil {
				t.Fatal(err)
			}

			card := regexp.MustCompile(`(?s)<section id="event-attendance".*?</section>`).FindString(output.String())
			if (card != "") != (test.total > 0) {
				t.Fatal("unexpected attendance card visibility")
			}
			if got := strings.Count(card, `class="event-attendance-member"`); got != test.total {
				t.Errorf("got %d attendance rows, want %d", got, test.total)
			}
			if strings.Contains(card, `id="open-attendance-dialog"`) != (test.total > 0) {
				t.Error("unexpected Update button visibility")
			}
			if test.summary != "" {
				roster := regexp.MustCompile(`(?s)<details class="event-attendance-roster">.*?</details>`).FindString(card)
				if !strings.Contains(roster, test.summary) || !strings.Contains(roster, `class="event-attendance-list"`) {
					t.Errorf("closed roster must contain the summary %q and the member list", test.summary)
				}
			} else if strings.Contains(card, "<details") {
				t.Error("attendance rows must be visible when a response is pending")
			}
		})
	}
}
