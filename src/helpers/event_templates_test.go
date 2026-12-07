package helpers

import (
	"bandplan/src/models"
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestEventPermissionButtons(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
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
		page := models.EventPageData{User: user, Event: models.Event{EventID: "event-id", EventType: models.EventTypeShow}}
		tests := []struct {
			name string
			data any
		}{
			{"events.html", models.EventsPageData{User: user}},
			{"event.html", page},
			{"event-create.html", models.EventCreatePageData{User: user}},
			{"event-edit.html", models.EventEditPageData{EventPageData: page}},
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
