package helpers

import (
	"bandplan/src/models"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func ValidateEventType(eventType models.EventType) (models.EventType, error) {
	switch eventType {
	case models.EventTypeNone,
		models.EventTypeShow,
		models.EventTypeGig,
		models.EventTypeFestival,
		models.EventTypeRehearsal,
		models.EventTypePractice,
		models.EventTypeWriting,
		models.EventTypeRecording,
		models.EventTypeMeeting,
		models.EventTypePhotos,
		models.EventTypePress,
		models.EventTypeUnavailable,
		models.EventTypeOther:
		return eventType, nil
	default:
		return models.EventType(""), fmt.Errorf("unable to validate event type")
	}
}

func ValidateEventAges(eventAges models.EventAges) (models.EventAges, error) {
	switch eventAges {
	case models.EventNA,
		models.EventAllAges,
		models.Event18Plus,
		models.Event21Plus:
		return eventAges, nil
	default:
		return models.EventAges(""), fmt.Errorf("Unable to validate event ages")
	}
}

func ValidateRecurrence(recurrenceType models.EventRecurrence) (models.EventRecurrence, error) {
	switch recurrenceType {
	case models.EventRecurrenceNone,
		models.EventRecurrenceDaily,
		models.EventRecurrenceWeekly,
		models.EventRecurrenceBiweekly,
		models.EventRecurrenceMonthly,
		models.EventRecurrenceYearly:
		return recurrenceType, nil
	default:
		return models.EventRecurrence(""), fmt.Errorf("unable to validate recurrence type")
	}
}

func ParseEventTimeInLocation(value, date string, location *time.Location) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.ParseInLocation("2006-01-02 15:04", date+" "+value, location)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

const MaxSetLengthMinutes = 24 * 60

func SetLengthToSeconds(setLength string) (int, error) {
	if setLength == "" {
		return 0, nil
	}

	setLengthMinutes, err := strconv.Atoi(setLength)
	if err != nil || setLengthMinutes < 0 || setLengthMinutes > MaxSetLengthMinutes {
		return 0, fmt.Errorf("set length must be between 0 and %d minutes", MaxSetLengthMinutes)
	}

	return setLengthMinutes * 60, nil
}

func ReturnRecurrence(EventRecurrence string) models.EventRecurrence {

	switch EventRecurrence {
	case "daily":
		return models.EventRecurrenceDaily
	case "weekly":
		return models.EventRecurrenceWeekly
	case "biweekly":
		return models.EventRecurrenceBiweekly
	case "monthly":
		return models.EventRecurrenceMonthly
	case "yearly":
		return models.EventRecurrenceYearly
	default:
		return models.EventRecurrenceNone
	}
}

func ParseEventDates(startDateValue, startTimeValue, endDateValue, endTimeValue string, location *time.Location) (time.Time, *time.Time, *time.Time, *time.Time, error) {
	startDate, err := time.ParseInLocation("2006-01-02", startDateValue, location)
	if err != nil {
		return time.Time{}, nil, nil, nil, errors.New("Invalid event start date")
	}

	if endTimeValue != "" && startTimeValue == "" {
		return time.Time{}, nil, nil, nil, errors.New("Event start time is required when an end time is provided")
	}

	var endDate *time.Time
	if endDateValue != "" {
		parsedEndDate, err := time.ParseInLocation("2006-01-02", endDateValue, location)
		if err != nil {
			return time.Time{}, nil, nil, nil, errors.New("Invalid event end date")
		}
		if parsedEndDate.Before(startDate) {
			return time.Time{}, nil, nil, nil, errors.New("Event end date cannot be before start date")
		}
		endDate = &parsedEndDate
	}

	parseTime := func(date time.Time, value string) (*time.Time, error) {
		if value == "" {
			return nil, nil
		}
		parsed, err := time.ParseInLocation("2006-01-02 15:04", date.Format("2006-01-02")+" "+value, location)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}

	startTime, err := parseTime(startDate, startTimeValue)
	if err != nil {
		return time.Time{}, nil, nil, nil, errors.New("Invalid event start time")
	}

	effectiveEndDate := startDate
	if endDate != nil {
		effectiveEndDate = *endDate
	}
	endTime, err := parseTime(effectiveEndDate, endTimeValue)
	if err != nil {
		return time.Time{}, nil, nil, nil, errors.New("Invalid event end time")
	}

	if startTime != nil && endTime != nil && endTime.Before(*startTime) {
		if endDate != nil {
			return time.Time{}, nil, nil, nil, errors.New("Event end time cannot be before start time")
		}
		adjustedEndTime := endTime.AddDate(0, 0, 1)
		adjustedEndDate := startDate.AddDate(0, 0, 1)
		endTime = &adjustedEndTime
		endDate = &adjustedEndDate
	}

	if endTime != nil && endDate == nil {
		derivedEndDate := effectiveEndDate
		endDate = &derivedEndDate
	}

	return startDate, startTime, endDate, endTime, nil
}

func ValidateEventLinks(link string) (string, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return "", nil
	}

	if len(link) > 2048 {
		return "", errors.New("link is too long")
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("parse link: %w", err)
	}

	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
	default:
		return "", errors.New("link must use http or https")
	}

	if parsed.Hostname() == "" {
		return "", errors.New("link must include a hostname")
	}

	if parsed.User != nil {
		return "", errors.New("link cannot contain credentials")
	}

	return parsed.String(), nil
}
