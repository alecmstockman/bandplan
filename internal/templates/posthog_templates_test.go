package templates_test

import (
	"bandplan/internal/auth"
	"bandplan/internal/checklists"
	"bandplan/internal/events"
	"bandplan/internal/files"
	"bandplan/internal/models"
	"bandplan/internal/templates"
	"bandplan/internal/todos"
	"bytes"
	"strings"
	"testing"
)

func TestPostHogUserRendersBeforeInitialization(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	user := models.User{
		UserID:   "bandplan-user-id",
		TimeZone: "UTC",
		Bands:    []models.UserBand{{Name: "Test Band"}},
	}

	for _, page := range []struct {
		name string
		data any
	}{
		{"lyrics.html", models.SongTextPageData{User: user}},
		{"chat-create.html", models.ChatsPageData{User: user}},
		{"setlist.html", models.SetlistPage{User: user}},
	} {
		t.Run(page.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, page.name, page.data); err != nil {
				t.Fatalf("render page: %v", err)
			}
			html := output.String()
			initIndex := strings.Index(html, "posthog.init(")
			if initIndex < 0 {
				t.Fatal("missing PostHog initialization")
			}
			userInfo := "window.bandplanPostHogUser ="
			if strings.Count(html, userInfo) != 1 ||
				!strings.Contains(html[:initIndex], userInfo) ||
				!strings.Contains(html[:initIndex], `"bandplan-user-id"`) ||
				!strings.Contains(html[:initIndex], `"Test Band"`) {
				t.Error("expected one user ID and band profile script before PostHog initialization")
			}
		})
	}
}

func TestPostHogIDOnlyPages(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	user := models.User{
		UserID:   "bandplan-user-id",
		Email:    "private-user@example.invalid",
		TimeZone: "UTC",
		Bands:    []models.UserBand{{Name: "Private Test Band"}},
	}
	menu := models.MenuPageData{User: user}
	notifications := struct {
		models.MenuPageData
		VAPIDPublicKey string
		Subscriptions  []models.PushSubscription
	}{MenuPageData: menu}

	for _, page := range []struct {
		name string
		data any
	}{
		{"calendar.html", menu},
		{"events.html", events.EventsPageData{User: user}},
		{"event-notes.html", events.EventNotesPageData{UserID: user.UserID}},
		{"todo-lists.html", todos.ToDoListsPageData{User: user}},
		{"checklists.html", checklists.ChecklistsPageData{User: user}},
		{"notifications.html", notifications},
		{"files.html", files.FilesPageData{MenuPageData: menu}},
		{"goals.html", menu},
		{"break-notes.html", models.BreakPageData{User: user}},
		{"transition.html", models.TransitionPageData{User: user}},
	} {
		t.Run(page.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, page.name, page.data); err != nil {
				t.Fatalf("render page: %v", err)
			}
			html := output.String()
			userIndex := strings.Index(html, `window.bandplanPostHogUser = { id: "bandplan-user-id" };`)
			initIndex := strings.Index(html, "posthog.init(")
			if userIndex < 0 || initIndex < userIndex ||
				strings.Count(html, "window.bandplanPostHogUser =") != 1 {
				t.Error("expected one UUID-only analytics identity before PostHog initialization")
			}
		})
	}
}

func TestSensitivePagesDoNotLoadPostHog(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()

	for _, page := range []struct {
		name string
		data any
	}{
		{"login.html", models.LoginPageData{}},
		{"password-reset.html", models.LoginPageData{}},
		{"new-password.html", auth.PasswordResetPageData{Token: "test-token"}},
		{"password-settings.html", models.PasswordSettingsPageData{}},
		{"email-verification.html", models.AccountVerificationPage{Token: "test-token"}},
		{"band-email-verification.html", models.BandVerificationPage{Token: "test-token"}},
		{"profile-email-verification.html", models.ProfileVerificationPage{}},
		{"band-email-verification-sent.html", models.BandVerificationPage{}},
		{"calendar-subscribe.html", models.MenuPageData{}},
		{"members.html", models.AdminPageData{}},
		{"bands.html", models.BandsPageData{}},
	} {
		t.Run(page.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, page.name, page.data); err != nil {
				t.Fatalf("render page: %v", err)
			}
			html := output.String()
			if strings.Contains(html, "posthog.init(") || strings.Contains(html, "window.bandplanPostHogUser") {
				t.Error("sensitive page contains browser analytics")
			}
		})
	}
}
