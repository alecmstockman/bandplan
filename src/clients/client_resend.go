package clients

import (
	"bandplan/src/helpers"
	"bandplan/src/models"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html"
	"html/template"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/resend/resend-go/v4"
)

func SendTestEmail() error {
	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{"bandplanapp@gmail.com"},
		Subject: "BandPlan email test",
		Html:    "<p>Email sending is working!</p>",
	})
	if err != nil {
		return err
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "test",
	)
	return nil
}

func SendTestVerificationEmail() error {
	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	code, err := helpers.GenerateSessionToken()
	if err != nil {
		return err
	}
	verificationURL, err := buildAppURL(
		"/email/verification/page",
		url.Values{"token": {code}},
	)
	if err != nil {
		return err
	}

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{"bandplanapp@gmail.com"},
		Subject: "BandPlan email test",
		Html: fmt.Sprintf(`  

		<body style="margin: 0; padding: 0; background-color: #111214; color: #eeeeee; font-family: Arial, Helvetica, sans-serif;">
		<table role="presentation" width="100%%" cellspacing="0" cellpadding="0">
			<tr>
			<td align="center" style="padding: 40px 16px;">
				<table role="presentation" width="100%%" cellspacing="0" cellpadding="0"
				style="max-width: 480px; background-color: #1c1e23; border: 1px solid #292d31; border-radius: 12px;">
				<tr>
					<td style="padding: 32px;">
					<p style="margin: 0 0 28px; color: #eeeeee; font-size: 24px; font-weight: bold;">
						Band<span style="color: #C92A2A;">Plan</span>
					</p>

					<h1 style="margin: 0 0 16px; color: #eeeeee; font-size: 26px; line-height: 1.3;">
						You're almost in.
					</h1>

					<p style="margin: 0 0 28px; color: #bfc3c9; font-size: 16px; line-height: 1.6;">
						Verify your email to finish setting up your account
						and get your band organized.
					</p>

					<table role="presentation" cellspacing="0" cellpadding="0">
						<tr>
						<td bgcolor="#C92A2A" style="border-radius: 6px; text-align: center;">
							<a href="%s"
							style="display: inline-block; padding: 15px 24px; border: 1px solid #C92A2A; border-radius: 6px; color: #ffffff; font-size: 16px; font-weight: bold; text-decoration: none;">
							Verify your account
							</a>
						</td>
						</tr>
					</table>

					<p style="margin: 28px 0 0; color: #9ca2ab; font-size: 13px; line-height: 1.6;">
						If you didn't create a BandPlan account, you can ignore this email.
					</p>
					</td>
				</tr>
				</table>

				<p style="margin: 20px 0 0; color: #9ca2ab; font-size: 12px;">
				The app for bands.
				</p>
			</td>
			</tr>
		</table>
		</body>`, html.EscapeString(verificationURL)),
	})
	if err != nil {
		return err
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "test_verification",
	)
	return nil
}

//go:embed templates/new-user-signup.html
var emailTemplateFiles embed.FS

var newUserSignupTemplate = template.Must(
	template.ParseFS(emailTemplateFiles, "templates/new-user-signup.html"),
)

func renderNewUserSignupEmail(data models.NewUserSignupData) (string, error) {
	location, err := time.LoadLocation(data.TimeZone)
	if data.TimeZone == "" || err != nil {
		location = time.UTC
	}

	var body bytes.Buffer

	if err := newUserSignupTemplate.ExecuteTemplate(
		&body,
		"new-user-signup.html",
		struct {
			models.NewUserSignupData
			FormattedCreatedAt string
		}{
			NewUserSignupData: data,
			FormattedCreatedAt: data.CreatedAt.In(location).Format(
				"January 2, 2006 at 3:04 PM MST",
			),
		},
	); err != nil {
		return "", fmt.Errorf("render new-user signup email: %w", err)
	}

	return body.String(), nil
}

func NewUserSignup(data models.NewUserSignupData) error {
	body, err := renderNewUserSignupEmail(data)
	if err != nil {
		return err
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{"bandplanapp@gmail.com"},
		Subject: "BandPlan: New User Signup",
		Html:    body,
	})
	if err != nil {
		return fmt.Errorf("send new-user signup email: %w", err)
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "new_user_signup",
	)
	return nil
}

//go:embed templates/email-verification.html
var emailVerificationTemplateFiles embed.FS

var emailVerificationTemplate = template.Must(
	template.ParseFS(emailVerificationTemplateFiles, "templates/email-verification.html"),
)

func AccountVericationEmail(data models.AccountVerificationPage) error {
	verificationURL, err := buildAppURL(
		"/email/verification/page",
		url.Values{"token": {data.Token}},
	)
	if err != nil {
		return fmt.Errorf("build account verification URL: %w", err)
	}

	var body bytes.Buffer

	if err := emailVerificationTemplate.ExecuteTemplate(
		&body,
		"email-verification.html",
		struct {
			models.AccountVerificationPage
			VerificationURL string
		}{
			AccountVerificationPage: data,
			VerificationURL:         verificationURL,
		},
	); err != nil {
		return fmt.Errorf("render new-user signup email: %w", err)
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{data.Email},
		Subject: "BandPlan: Please verify your email",
		Html:    body.String(),
	})
	if err != nil {
		return fmt.Errorf("send new-user verification email: %w", err)
	}

	slog.Info(
		"email sent",
		"email_id", sent.Id,
		"email_type", "account_verification",
	)

	return nil
}

//go:embed templates/band-email-verification.html
var bandEmailVerificationTemplateFiles embed.FS

var bandEmailVerificationTemplate = template.Must(
	template.ParseFS(bandEmailVerificationTemplateFiles, "templates/band-email-verification.html"),
)

func SendBandEmailVerification(data models.BandVerificationPage) error {
	verificationURL, err := buildAppURL(
		"/band/email/verification/page",
		url.Values{"token": {data.Token}},
	)
	if err != nil {
		return fmt.Errorf("build band email verification URL: %w", err)
	}

	var body bytes.Buffer
	if err := bandEmailVerificationTemplate.ExecuteTemplate(
		&body,
		"band-email-verification.html",
		struct {
			models.BandVerificationPage
			VerificationURL string
		}{
			BandVerificationPage: data,
			VerificationURL:      verificationURL,
		},
	); err != nil {
		return fmt.Errorf("render band email verification: %w", err)
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))
	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{data.Email},
		Subject: "BandPlan: Verify " + data.BandName + "'s email",
		Html:    body.String(),
	})
	if err != nil {
		return fmt.Errorf("send band email verification: %w", err)
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "band_verification",
	)
	return nil
}

func buildAppURL(path string, query url.Values) (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/")
	if baseURL == "" {
		return "", errors.New("APP_BASE_URL environment variable is not set")
	}

	appURL, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse APP_BASE_URL: %w", err)
	}
	if (appURL.Scheme != "http" && appURL.Scheme != "https") || appURL.Host == "" {
		return "", errors.New("APP_BASE_URL must be an absolute HTTP or HTTPS URL")
	}
	if appURL.RawQuery != "" || appURL.Fragment != "" {
		return "", errors.New("APP_BASE_URL must not contain a query or fragment")
	}

	appURL.Path = strings.TrimRight(appURL.Path, "/") + path
	appURL.RawQuery = query.Encode()
	return appURL.String(), nil
}

func SendFeedbackEmail(user models.User, bandID, feedback string) error {
	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	body := fmt.Sprintf(`
		<h1>User BandPlan User Feedback </h1>

		<p>User Name: %s</p>
		<p>User ID: %s</p>
		<p>User email: %s</p>
		<p>User bandID: %s</p>
		<p>Feedback: %s</p>
	`,
		html.EscapeString(user.DisplayName),
		html.EscapeString(user.UserID),
		html.EscapeString(user.Email),
		html.EscapeString(bandID),
		html.EscapeString(feedback),
	)

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{"bandplanapp@gmail.com"},
		Subject: "BandPlan User Feedback",
		Html:    body,
	})
	if err != nil {
		return err
	}

	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "feedback",
		"user_id", user.UserID,
		"band_id", bandID,
	)
	return nil
}

//go:embed templates/setlist-email.html
var setlistEmailTemplateFiles embed.FS

var setlistEmailTemplate = template.Must(
	template.New("setlist-email.html").Funcs(template.FuncMap{
		"linkifyNotes": helpers.LinkifyNotes,
	}).ParseFS(setlistEmailTemplateFiles, "templates/setlist-email.html"),
)

func SendSetlistEmail(data models.SetlistEmailData) error {
	var body bytes.Buffer
	if err := setlistEmailTemplate.ExecuteTemplate(
		&body,
		"setlist-email.html",
		data,
	); err != nil {
		return fmt.Errorf("render setlist email: %w", err)
	}

	for _, email := range data.Emails {
		client := resend.NewClient(os.Getenv("RESEND_API_KEY"))
		sent, err := client.Emails.Send(&resend.SendEmailRequest{
			From:    os.Getenv("EMAIL_FROM"),
			To:      []string{email},
			Subject: "BandPlan: " + data.Band.Name + "'s Setlist: " + data.Setlist.Name,
			Html:    body.String(),
		})
		if err != nil {
			return fmt.Errorf("send setlist email to %s: %w", email, err)
		}
		slog.Info("email sent",
			"email_id", sent.Id,
			"email_type", "setlist_share",
			"setlist_id", data.Setlist.SetlistID,
			"band_id", data.Band.BandID,
		)
	}

	return nil
}

//go:embed templates/event-email.html
var eventEmailTemplateFiles embed.FS

var eventEmailTemplate = template.Must(
	template.New("event-email.html").Funcs(template.FuncMap{
		"linkifyNotes": helpers.LinkifyNotes,
		"add": func(a, b int) int {
			return a + b
		},
		"formatDuration": func(totalSeconds int) string {
			return fmt.Sprintf("%d:%02d", totalSeconds/60, totalSeconds%60)
		},
		"formatEventDateRange": func(start time.Time, end *time.Time) string {
			if start.IsZero() {
				return ""
			}
			if end == nil || end.IsZero() || start.Format("2006-01-02") == end.Format("2006-01-02") {
				return start.Format("Jan 2, 2006")
			}
			if start.Year() == end.Year() {
				return fmt.Sprintf("%s – %s", start.Format("Jan 2"), end.Format("Jan 2, 2006"))
			}
			return fmt.Sprintf("%s – %s", start.Format("Jan 2, 2006"), end.Format("Jan 2, 2006"))
		},
		"formatEventTime": func(value *time.Time, timezone string, layouts ...string) string {
			if value == nil || value.IsZero() {
				return ""
			}
			layout := "3:04 PM"
			if len(layouts) > 0 {
				layout = layouts[0]
			}
			location, err := time.LoadLocation(timezone)
			if err != nil {
				return value.Format(layout)
			}
			return value.In(location).Format(layout)
		},
		"humanize": func(value any) string {
			text := fmt.Sprint(value)
			switch text {
			case "allages":
				return "All Ages"
			case "21plus":
				return "21+"
			case "18plus":
				return "18+"
			case "N/A", "none", "":
				return ""
			}

			text = strings.ReplaceAll(text, "_", " ")
			text = strings.ReplaceAll(text, "-", " ")
			return strings.Title(text)
		},
		"formatAddress": func(lineOne, lineTwo, city, state, zip string) string {
			var parts []string
			if lineOne != "" {
				parts = append(parts, lineOne)
			}
			if lineTwo != "" {
				parts = append(parts, lineTwo)
			}

			var cityState string
			switch {
			case city != "" && state != "":
				cityState = city + ", " + state
			case city != "":
				cityState = city
			default:
				cityState = state
			}
			if zip != "" {
				if cityState != "" {
					cityState += " "
				}
				cityState += zip
			}
			if cityState != "" {
				parts = append(parts, cityState)
			}
			return strings.Join(parts, ", ")
		},
	}).ParseFS(eventEmailTemplateFiles, "templates/event-email.html"),
)

func SendEventEmail(data models.EventEmailData) error {
	eventURL, err := buildAppURL("/event", url.Values{"event-id": {data.Event.EventID}})
	if err != nil {
		return fmt.Errorf("build event email link: %w", err)
	}

	var setlistURL string
	if data.Setlist != nil {
		setlistURL, err = buildAppURL("/setlist", url.Values{"setlist-id": {data.Setlist.SetlistID}})
		if err != nil {
			return fmt.Errorf("build event email setlist link: %w", err)
		}
	}

	templateData := struct {
		models.EventEmailData
		EventURL   string
		SetlistURL string
	}{
		EventEmailData: data,
		EventURL:       eventURL,
		SetlistURL:     setlistURL,
	}

	var body bytes.Buffer
	if err := eventEmailTemplate.ExecuteTemplate(
		&body,
		"event-email.html",
		templateData,
	); err != nil {
		return fmt.Errorf("render event email: %w", err)
	}

	for _, email := range data.Emails {
		client := resend.NewClient(os.Getenv("RESEND_API_KEY"))
		sent, err := client.Emails.Send(&resend.SendEmailRequest{
			From:    os.Getenv("EMAIL_FROM"),
			To:      []string{email},
			Subject: "BandPlan: " + data.Band.Name + "'s Event: " + data.Event.Name,
			Html:    body.String(),
		})
		if err != nil {
			return fmt.Errorf("send event email to %s: %w", email, err)
		}

		slog.Info("email sent",
			"email_id", sent.Id,
			"email_type", "event_share",
			"event_id", data.Event.EventID,
			"band_id", data.Band.BandID,
		)
	}

	return nil
}

//go:embed templates/password-reset.html
var passwordResetTemplateFiles embed.FS

var passwordResetEmailTemplate = template.Must(
	template.ParseFS(passwordResetTemplateFiles, "templates/password-reset.html"),
)

func SendPasswordResetEmail(data models.PasswordResetEmailData) error {

	var body bytes.Buffer
	if err := passwordResetEmailTemplate.ExecuteTemplate(
		&body,
		"password-reset.html",
		data,
	); err != nil {
		return fmt.Errorf("render password reset email: %w", err)
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))
	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{data.Email},
		Subject: "BandPlan: Password Reset: ",
		Html:    body.String(),
	})
	if err != nil {
		return fmt.Errorf("send password reset email to %s: %w", data.Email, err)
	}
	slog.Info("email sent",
		"email_id", sent.Id,
		"email_type", "password_reset",
	)

	return nil
}
