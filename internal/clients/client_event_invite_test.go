package clients

import (
	"bandplan/internal/models"
	"strings"
	"testing"
	"time"
)

func TestRenderEventInviteEmail(t *testing.T) {
	t.Setenv("APP_BASE_URL", "https://app.bandplan.app")
	start := time.Date(2026, time.December, 20, 20, 30, 0, 0, time.UTC)
	body, err := renderEventInviteEmail(models.EventInviteEmailData{
		Recipient: models.User{FirstName: "<Alex>"},
		Band:      models.Band{Name: "Rock & Roll"},
		Event: models.Event{
			EventID:   "event-123",
			Name:      "Winter <Show>",
			EventDate: start,
			StartTime: &start,
			Timezone:  "America/New_York",
			Location:  "Studio & Stage",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Hi &lt;Alex&gt;,", "Winter &lt;Show&gt;", "Rock &amp; Roll",
		"December 20, 2026 at 3:30 PM EST", "Studio &amp; Stage",
		`href="https://app.bandplan.app/event?event-id=event-123"`,
		"View event and RSVP", "— BandPlan",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("email missing %q: %s", want, body)
		}
	}
}

func TestRenderEventInviteEmailFallbacks(t *testing.T) {
	t.Setenv("APP_BASE_URL", "https://app.bandplan.app")
	body, err := renderEventInviteEmail(models.EventInviteEmailData{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "Hi,") || strings.Count(body, "To be confirmed") != 2 {
		t.Errorf("expected greeting and missing-detail fallbacks: %s", body)
	}
}

func TestRenderEventInviteEmailRequiresAppURL(t *testing.T) {
	t.Setenv("APP_BASE_URL", "")
	if _, err := renderEventInviteEmail(models.EventInviteEmailData{}); err == nil {
		t.Fatal("expected missing APP_BASE_URL error")
	}
}
