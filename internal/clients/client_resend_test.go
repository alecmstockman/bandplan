package clients

import (
	"bandplan/internal/models"
	"strings"
	"testing"
	"time"
)

func TestRenderNewUserSignupEmail(t *testing.T) {
	data := models.NewUserSignupData{
		UserID:      "user-123",
		FirstName:   "Alex",
		LastName:    "Smith",
		DisplayName: "<Alex>",
		Email:       "alex@example.com",
		TimeZone:    "America/New_York",
		IsAdmin:     true,
		BandName:    "Rock & Roll",
		BandID:      "band-456",
		CreatedAt:   time.Date(2026, time.December, 6, 20, 4, 0, 0, time.UTC),
	}

	body, err := renderNewUserSignupEmail(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Alex Smith", "&lt;Alex&gt;", "user-123", "alex@example.com",
		"America/New_York", "Yes", "Rock &amp; Roll", "band-456",
		"December 6, 2026 at 3:04 PM EST",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("email missing %q: %s", want, body)
		}
	}
}

func TestRenderNewUserSignupEmailTimezoneFallback(t *testing.T) {
	for _, timezone := range []string{"", "Invalid/Timezone"} {
		t.Run(timezone, func(t *testing.T) {
			body, err := renderNewUserSignupEmail(models.NewUserSignupData{
				TimeZone:  timezone,
				CreatedAt: time.Date(2026, time.December, 6, 20, 4, 0, 0, time.UTC),
			})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(body, "December 6, 2026 at 8:04 PM UTC") {
				t.Errorf("expected timestamp in UTC: %s", body)
			}
			if !strings.Contains(body, "<strong>Band admin:</strong> No") {
				t.Errorf("expected non-admin status: %s", body)
			}
		})
	}
}
