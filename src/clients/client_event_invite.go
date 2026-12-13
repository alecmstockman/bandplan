package clients

import (
	"bandplan/src/models"
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/url"
	"os"
	"time"

	"github.com/resend/resend-go/v4"
)

//go:embed templates/event-invite.html
var eventInviteTemplateFiles embed.FS

var eventInviteTemplate = template.Must(
	template.ParseFS(eventInviteTemplateFiles, "templates/event-invite.html"),
)

func renderEventInviteEmail(data models.EventInviteEmailData) (string, error) {
	eventURL, err := buildAppURL("/event", url.Values{"event-id": {data.Event.EventID}})
	if err != nil {
		return "", fmt.Errorf("build event invite link: %w", err)
	}

	when := "To be confirmed"
	if !data.Event.EventDate.IsZero() {
		when = data.Event.EventDate.Format("January 2, 2006")
		if data.Event.EndDate != nil && !data.Event.EndDate.IsZero() &&
			data.Event.EventDate.Format("2006-01-02") != data.Event.EndDate.Format("2006-01-02") {
			when += " – " + data.Event.EndDate.Format("January 2, 2006")
		}
	}
	if data.Event.StartTime != nil && !data.Event.StartTime.IsZero() {
		location, err := time.LoadLocation(data.Event.Timezone)
		if data.Event.Timezone == "" || err != nil {
			location = time.UTC
		}
		when += " at " + data.Event.StartTime.In(location).Format("3:04 PM MST")
	}

	where := data.Event.Location
	if where == "" {
		where = data.Event.VenueName
	}
	if where == "" {
		where = data.Event.Address
	}
	if where == "" {
		where = "To be confirmed"
	}

	var body bytes.Buffer
	if err := eventInviteTemplate.ExecuteTemplate(&body, "event-invite.html", struct {
		models.EventInviteEmailData
		EventURL string
		When     string
		Where    string
	}{
		EventInviteEmailData: data,
		EventURL:             eventURL,
		When:                 when,
		Where:                where,
	}); err != nil {
		return "", fmt.Errorf("render event invite email: %w", err)
	}
	return body.String(), nil
}

func SendEventInviteEmail(data models.EventInviteEmailData) error {
	body, err := renderEventInviteEmail(data)
	if err != nil {
		return err
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))
	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{data.Recipient.Email},
		Subject: "BandPlan: " + data.Inviter.DisplayName + " invited you to " + data.Event.Name,
		Html:    body,
	})
	if err != nil {
		return fmt.Errorf("send event invite email: %w", err)
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "event_invite",
		"event_id", data.Event.EventID,
		"band_id", data.Band.BandID,
	)
	return nil
}
