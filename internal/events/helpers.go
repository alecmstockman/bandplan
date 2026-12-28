package events

import (
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

func validateEventType(eventType models.EventType) (models.EventType, error) {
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

func validateEventAges(eventAges models.EventAges) (models.EventAges, error) {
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

func validateRecurrence(recurrenceType models.EventRecurrence) (models.EventRecurrence, error) {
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

func parseEventTimeInLocation(value, date string, location *time.Location) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.ParseInLocation("2006-01-02 15:04", date+" "+value, location)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

const maxSetLengthMinutes = 24 * 60

func setLengthToSeconds(setLength string) (int, error) {
	if setLength == "" {
		return 0, nil
	}

	setLengthMinutes, err := strconv.Atoi(setLength)
	if err != nil || setLengthMinutes < 0 || setLengthMinutes > maxSetLengthMinutes {
		return 0, fmt.Errorf("set length must be between 0 and %d minutes", maxSetLengthMinutes)
	}

	return setLengthMinutes * 60, nil
}

func parseEventDates(startDateValue, startTimeValue, endDateValue, endTimeValue string, location *time.Location) (time.Time, *time.Time, *time.Time, *time.Time, error) {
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

func validateEventLinks(link string) (string, error) {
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

func eventIsPast(event models.Event) bool {
	now := time.Now()
	location, err := time.LoadLocation(event.Timezone)
	if err != nil {
		location = now.Location()
	}
	localNow := now.In(location)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location)

	lastDate := event.EventDate
	if event.EndDate != nil {
		lastDate = *event.EndDate
	}
	eventDate := time.Date(lastDate.Year(), lastDate.Month(), lastDate.Day(), 0, 0, 0, 0, location)

	return eventDate.Before(today)
}

func splitEvents(events []models.Event) (upcoming, past []models.Event) {
	for _, event := range events {
		if eventIsPast(event) {
			past = append(past, event)
		} else {
			upcoming = append(upcoming, event)
		}
	}
	slices.SortStableFunc(upcoming, compareEventStarts)
	slices.SortStableFunc(past, func(a, b models.Event) int {
		return compareEventStarts(b, a)
	})
	return upcoming, past
}

func compareEventStarts(a, b models.Event) int {
	if order := a.EventDate.Compare(b.EventDate); order != 0 {
		return order
	}
	// Events without a start time sort at the beginning of their date.
	switch {
	case a.StartTime == nil && b.StartTime == nil:
		return 0
	case a.StartTime == nil:
		return -1
	case b.StartTime == nil:
		return 1
	default:
		return a.StartTime.Compare(*b.StartTime)
	}
}

func validatePriceEntry(price string) bool {
	decimalCount := 0

	for _, r := range price {
		if r == '.' && len(price) == 1 {
			return false
		}
		if r == '.' {
			decimalCount++

			if decimalCount > 1 {
				return false
			}
			continue
		}

		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (h *Handler) readEventInvitees(w http.ResponseWriter, r *http.Request, bandID, userID, excludedID string, inviteBand bool) ([]string, bool) {
	members, err := database.BandMembersGetMemberNameAndID(r.Context(), h.service.store.db, bandID, userID)
	if err != nil {
		slog.Error(
			"unable to validate event invitees",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to validate invitees", http.StatusInternalServerError)
		return nil, false
	}

	inviteeIDs := make([]string, 0, len(members))
	eligibleIDs := make(map[string]bool, len(members))

	for _, member := range members {
		if member.UserID != excludedID {
			eligibleIDs[member.UserID] = true
			if inviteBand {
				inviteeIDs = append(inviteeIDs, member.UserID)
			}
		}
	}
	if inviteBand {
		return inviteeIDs, true
	}

	for _, memberID := range r.PostForm["invitee-user-id"] {
		memberID = strings.TrimSpace(memberID)
		if memberID == "" || memberID == excludedID {
			continue
		}
		eligible, found := eligibleIDs[memberID]
		if !found {
			http.Error(w, "Invalid event invitee", http.StatusBadRequest)
			return nil, false
		}
		if eligible {
			inviteeIDs = append(inviteeIDs, memberID)
			eligibleIDs[memberID] = false
		}
	}
	return inviteeIDs, true
}

func readEventChecklistTemplates(r *http.Request) []models.EventChecklistTemplate {
	attachments := []models.EventChecklistTemplate{}
	names := r.PostForm["event-checklist-name"]
	for i, id := range r.PostForm["event-checklist-template"] {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		attachment := models.EventChecklistTemplate{TemplateID: id}
		if i < len(names) {
			attachment.Name = strings.TrimSpace(names[i])
		}
		attachments = append(attachments, attachment)
	}
	return attachments
}
