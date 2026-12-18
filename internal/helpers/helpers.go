package helpers

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

func MakeSlug(text string) string {
	name := strings.ToLower(strings.TrimSpace(text))

	var b strings.Builder
	lastDash := false

	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	id := "-" + uuid.NewString()[:12]

	return strings.Trim(b.String(), "-") + id
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmail(email string) bool {

	if email == "" || len(email) > 254 || strings.Count(email, "@") != 1 {
		return false
	}

	address, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	if address.Address != email {
		return false
	}

	parts := strings.SplitN(email, "@", 2)
	return strings.Contains(parts[1], ".")
}

func SmallImagePath(dir string) string {
	return dir + "/small.webp"
}

func MediumImagePath(dir string) string {
	return dir + "/medium.webp"
}

func LargeImagePath(dir string) string {
	return dir + "/large.webp"
}

func ParseOptionalDueFields(dateValue, timeValue, timezoneValue string) (*time.Time, *time.Time, *string, error) {
	if dateValue == "" && timeValue == "" {
		return nil, nil, nil, nil
	}

	location, err := time.LoadLocation(timezoneValue)
	if err != nil {
		return nil, nil, nil, errors.New("Invalid due timezone")
	}

	var dueDate *time.Time
	if dateValue != "" {
		parsedDate, err := time.ParseInLocation("2006-01-02", dateValue, location)
		if err != nil {
			return nil, nil, nil, errors.New("Invalid due date")
		}
		dueDate = &parsedDate
	}

	var dueTime *time.Time
	if timeValue != "" {
		parsedTime, err := time.ParseInLocation("15:04", timeValue, location)
		if err != nil {
			return nil, nil, nil, errors.New("Invalid due time")
		}
		dueTime = &parsedTime
	}

	return dueDate, dueTime, &timezoneValue, nil
}
