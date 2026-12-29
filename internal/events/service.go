package events

import (
	"bandplan/internal/checklists"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	"bandplan/internal/images"
	"bandplan/internal/models"
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"bandplan/internal/storage"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store         *Store
	storage       *storage.R2Storage
	images        *images.Service
	notifications *notifications.Service
	hub           *realtime.Hub
	checklists    *checklists.Store
}

type Store struct {
	db *sql.DB
}

func NewService(
	store *Store,
	r2 *storage.R2Storage,
	imageService *images.Service,
	notifications *notifications.Service,
	hub *realtime.Hub,
	checklistStore *checklists.Store,
) *Service {
	return &Service{
		store:         store,
		storage:       r2,
		images:        imageService,
		notifications: notifications,
		hub:           hub,
		checklists:    checklistStore,
	}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type EventValidationError struct {
	Field   string
	Message string
	Err     error
}

func (e *EventValidationError) Error() string {
	return e.Message
}

func (e *EventValidationError) Unwrap() error {
	return e.Err
}

func (s *Service) validateEventChecklistTemplates(ctx context.Context, attachments []models.EventChecklistTemplate, bandID, userID string) error {
	if len(attachments) > 32 {
		return &EventValidationError{Field: "event-checklist-template", Message: "At most 32 checklist templates can be added at once"}
	}
	for _, attachment := range attachments {
		if len([]rune(attachment.Name)) > 120 {
			return &EventValidationError{Field: "event-checklist-name", Message: "Checklist name is too long"}
		}
		template, err := s.checklists.ChecklistListsTableGetChecklistByID(ctx, attachment.TemplateID, bandID, userID)
		if errors.Is(err, checklists.ErrChecklistNotFound) ||
			(err == nil && (!template.IsTemplate || template.BandID == nil || *template.BandID != bandID)) {
			return &EventValidationError{Field: "event-checklist-template", Message: "Choose a band checklist template"}
		}
		if err != nil {
			return fmt.Errorf("validate event checklist template: %w", err)
		}
	}
	return nil
}

func (s *Service) ListPage(ctx context.Context, bandID, userID string) (EventsPageData, error) {
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return EventsPageData{}, fmt.Errorf("unable to load notifications: %w", err)
	}

	events, err := s.store.getAllEventsByBandIDAndUserID(ctx, bandID, userID)
	if err != nil {
		return EventsPageData{}, fmt.Errorf("unable to load events")
	}

	upcoming, past := splitEvents(events)

	data := EventsPageData{
		UpcomingEvents: upcoming,
		PastEvents:     past,
		Notifications:  notifications,
	}

	return data, nil
}

func (s *Service) CreatePage(ctx context.Context, userID string, band models.Band) (EventCreatePageData, error) {

	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, band.BandID, userID)
	if err != nil {
		return EventCreatePageData{}, fmt.Errorf("load event-create notifications: %w", err)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, s.store.db, band.BandID, userID)
	if err != nil {
		return EventCreatePageData{}, fmt.Errorf("load event-create setlists: %w", err)
	}

	todoLists, err := s.store.availableTodoLists(ctx, band.BandID, userID)
	if err != nil {
		return EventCreatePageData{}, fmt.Errorf("load event-create todo lists: %w", err)
	}

	checklists, err := s.store.eventChecklistTemplatesGetBand(ctx, band.BandID)
	if err != nil {
		return EventCreatePageData{}, fmt.Errorf("load event-create checklists: %w", err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, band.BandID, userID)
	if err != nil {
		return EventCreatePageData{}, fmt.Errorf("load event-create members: %w", err)
	}

	invitees := EventInviteFields{BandName: band.Name}
	for _, member := range members {
		if member.UserID != userID {
			invitees.Members = append(invitees.Members, EventInvitee{User: member, Selected: true})
		}
	}

	data := EventCreatePageData{
		Setlists:      setlists,
		TodoLists:     todoLists,
		Checklists:    checklists,
		Notifications: notifications,
		Invitees:      invitees,
	}

	return data, nil
}

func (s *Service) CreateEvent(ctx context.Context, event CreateEventInput, band models.Band, userID string) (models.Event, error) {

	if strings.TrimSpace(event.Name) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-name",
			Message: "Event name is required",
		}
	}

	if len([]rune(event.Name)) > 120 {
		return models.Event{}, &EventValidationError{
			Field:   "event-name",
			Message: "Event Name is too long",
		}
	}

	if len([]rune(event.ImageID)) > eventImageIDMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "artwork-path",
			Message: "Event image ID is too long",
		}
	}

	if len([]rune(event.ImagePath)) > eventImagePathMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "artwork-path",
			Message: "Event image path is too long",
		}
	}

	validatedEventType, err := validateEventType(event.EventType)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-type",
			Message: "Invalid event type",
			Err:     err,
		}
	}

	if event.EventDate == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-date",
			Message: "Event date is required",
		}
	}

	if strings.TrimSpace(event.Timezone) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-timezone",
			Message: "Event timezone is required",
		}
	}

	location, err := time.LoadLocation(event.Timezone)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-timezone",
			Message: "Invalid event timezone",
			Err:     err,
		}
	}

	eventDate, parsedStartTime, parsedEndDate, parsedEndTime, err := parseEventDates(
		event.EventDate,
		event.StartTime,
		event.EndDate,
		event.EndTime,
		location,
	)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-schedule",
			Message: err.Error(),
			Err:     err,
		}
	}

	eventAges := strings.TrimSpace(string(event.Ages))
	validatedEventAges, err := validateEventAges(models.EventAges(eventAges))
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-ages",
			Message: "Invalid event ages",
			Err:     err,
		}
	}

	validatedRecurrence, err := validateRecurrence(models.EventRecurrence(event.Recurrence))
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-recurrence",
			Message: "Invalid event recurrence type",
			Err:     err,
		}
	}

	recurrenceCount := 0
	if validatedRecurrence != models.EventRecurrenceNone {
		recurrenceCountValue := strings.TrimSpace(event.RecurrenceCount)

		recurrenceCount, err = strconv.Atoi(recurrenceCountValue)
		if err != nil || recurrenceCount < 0 || recurrenceCount > 32 {
			return models.Event{}, &EventValidationError{
				Field:   "event-recurrence-count",
				Message: "Invalid event recurrence count",
				Err:     err,
			}
		}
	}

	setlistID := strings.TrimSpace(event.SetlistID)
	if setlistID != "" {
		validSetlist, err := s.store.setlistBelongsToBandAndUser(ctx, setlistID, band.BandID, userID)
		if err != nil {
			return models.Event{}, fmt.Errorf("validate event setlist: %w", err)
		}
		if !validSetlist {
			return models.Event{}, &EventValidationError{
				Field:   "event-setlist",
				Message: "Invalid setlist",
			}
		}
	}

	todoListID := strings.TrimSpace(event.TodoListID)
	if todoListID != "" {
		_, err := s.store.getTodoListByID(ctx, todoListID, band.BandID, userID)
		if errors.Is(err, database.ErrTodoListNotFound) {
			return models.Event{}, &EventValidationError{
				Field:   "event-todo-list",
				Message: "Invalid todo list",
				Err:     err,
			}
		}
		if err != nil {
			return models.Event{}, fmt.Errorf("validate event todo list: %w", err)
		}
	}

	if err := s.validateEventChecklistTemplates(ctx, event.ChecklistTemplates, band.BandID, userID); err != nil {
		return models.Event{}, err
	}

	if len([]rune(event.VenueName)) > eventVenueNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-venue-name",
			Message: "Venue name is too long",
		}
	}

	if len([]rune(event.AddressOne)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-address-one",
			Message: "Address line 1 is too long",
		}
	}

	if len([]rune(event.AddressTwo)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-address-two",
			Message: "Address line 2 is too long",
		}
	}

	if len([]rune(event.City)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-city",
			Message: "City is too long",
		}
	}

	if len([]rune(event.State)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-state",
			Message: "State is too long",
		}
	}

	if len([]rune(event.ZipCode)) > eventZipCodeMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-zip",
			Message: "Zipcode is too long",
		}
	}

	if len([]rune(event.SetLocation)) > eventSetLocationMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-location",
			Message: "Set location name is too long",
		}
	}

	if len([]rune(event.LoadInInstructions)) > eventLoadInInstructionsMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "load-in-instructions",
			Message: "Load-in instructions are too long",
		}
	}

	loadUpDate := event.LoadUpDate
	if loadUpDate == "" {
		loadUpDate = event.EventDate
	}
	parsedLoadUpTime, err := parseEventTimeInLocation(event.LoadUpTime, loadUpDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-up-time",
			Message: "Invalid load-up time",
			Err:     err,
		}
	}
	if event.LoadUpDate == "" && parsedLoadUpTime != nil && parsedStartTime != nil && parsedLoadUpTime.After(*parsedStartTime) {
		adjusted := parsedLoadUpTime.AddDate(0, 0, -1)
		parsedLoadUpTime = &adjusted
	}
	parsedDoorTime, err := parseEventTimeInLocation(event.DoorTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-door-time",
			Message: "Invalid door time",
			Err:     err,
		}
	}
	loadOutDate := event.LoadOutDate
	if loadOutDate == "" {
		loadOutDate = event.EventDate
	}
	parsedLoadOutTime, err := parseEventTimeInLocation(event.LoadOutTime, loadOutDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-out-time",
			Message: "Invalid load-out time",
			Err:     err,
		}
	}
	if event.LoadOutDate == "" && parsedLoadOutTime != nil && parsedStartTime != nil && parsedLoadOutTime.Before(*parsedStartTime) {
		adjusted := parsedLoadOutTime.AddDate(0, 0, 1)
		parsedLoadOutTime = &adjusted
	}
	parsedCallTime, err := parseEventTimeInLocation(event.CallTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-call-time",
			Message: "Invalid call time",
			Err:     err,
		}
	}
	parsedLoadInTime, err := parseEventTimeInLocation(event.LoadInTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-in-time",
			Message: "Invalid load-in time",
			Err:     err,
		}
	}
	parsedSoundCheckTime, err := parseEventTimeInLocation(event.SoundCheckTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-sound-check-time",
			Message: "Invalid sound check time",
			Err:     err,
		}
	}
	parsedSetTime, err := parseEventTimeInLocation(event.SetTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-time",
			Message: "Invalid set time",
			Err:     err,
		}
	}
	setLengthSeconds, err := setLengthToSeconds(event.SetLength)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-length",
			Message: "Invalid set length",
			Err:     err,
		}
	}

	if len([]rune(event.TicketLink)) > eventTicketLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-link",
			Message: "Ticket link is too long",
		}
	}

	validatedTicketLink, err := validateEventLinks(event.TicketLink)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-link",
			Message: "invalid ticket link",
			Err:     err,
		}
	}

	if len([]rune(event.LinkOneName)) > eventLinkNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-one-name",
			Message: "Link one name is too long",
		}
	}

	if len([]rune(event.LinkOne)) > eventLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-one",
			Message: "Link one is too long",
		}
	}

	validatedLinkOne, err := validateEventLinks(event.LinkOne)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "link-one",
			Message: "invalid link one",
			Err:     err,
		}
	}

	if validatedLinkOne != "" && strings.TrimSpace(event.LinkOneName) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "link-one-name",
			Message: "Link one name is required when a URL is provided",
		}
	}

	if len([]rune(event.LinkTwoName)) > eventLinkNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-two-name",
			Message: "Link two name is too long",
		}
	}

	if len([]rune(event.LinkTwo)) > eventLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-two",
			Message: "Link two is too long",
		}
	}

	validatedLinkTwo, err := validateEventLinks(event.LinkTwo)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "link-two",
			Message: "invalid link two",
			Err:     err,
		}
	}

	if validatedLinkTwo != "" && strings.TrimSpace(event.LinkTwoName) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "link-two-name",
			Message: "Link two name is required when a URL is provided",
		}
	}

	if len([]rune(event.Notes)) > eventNotesMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-notes",
			Message: "Event notes are too long",
		}
	}

	newEvent := models.Event{
		EventID: uuid.NewString(),
		BandID:  band.BandID,

		Name:        event.Name,
		Slug:        helpers.MakeSlug(event.Name),
		ImageID:     event.ImageID,
		ImagePath:   event.ImagePath,
		EventStatus: models.EventStatusActive,
		EventType:   validatedEventType,
		Ages:        validatedEventAges,

		EventDate: eventDate,
		StartTime: parsedStartTime,
		EndDate:   parsedEndDate,
		EndTime:   parsedEndTime,
		Timezone:  event.Timezone,

		ReminderTimeOf:          event.RemindAt.TimeOf,
		ReminderFiveMinBefore:   parsedStartTime != nil && event.RemindAt.FiveMinBefore,
		ReminderThirtyMinBefore: parsedStartTime != nil && event.RemindAt.ThirtyMinBefore,
		ReminderHourBefore:      parsedStartTime != nil && event.RemindAt.HourBefore,
		ReminderDayBefore:       event.RemindAt.DayBefore,

		Recurrence:      validatedRecurrence,
		RecurrenceCount: recurrenceCount,

		SetlistID:          setlistID,
		TodoListID:         todoListID,
		ChecklistTemplates: event.ChecklistTemplates,

		VenueName:  event.VenueName,
		AddressOne: event.AddressOne,
		AddressTwo: event.AddressTwo,
		City:       event.City,
		State:      event.State,
		ZipCode:    event.ZipCode,

		SetLocation:        event.SetLocation,
		LoadInTime:         parsedLoadInTime,
		LoadUpTime:         parsedLoadUpTime,
		DoorTime:           parsedDoorTime,
		LoadOutTime:        parsedLoadOutTime,
		CallTime:           parsedCallTime,
		SoundCheckTime:     parsedSoundCheckTime,
		SetTime:            parsedSetTime,
		LoadInInstructions: event.LoadInInstructions,
		SetLengthSeconds:   setLengthSeconds,

		TicketLink:         validatedTicketLink,
		TicketPrice:        event.TicketPrice,
		PresaleTicketPrice: event.PresaleTicketPrice,

		LinkOneName: event.LinkOneName,
		LinkOne:     validatedLinkOne,
		LinkTwoName: event.LinkTwoName,
		LinkTwo:     validatedLinkTwo,

		Notes: event.Notes,

		CreatedBy: userID,
		UpdatedBy: userID,
	}

	if validatedRecurrence != models.EventRecurrenceNone {
		newEvent.RecurrenceID = uuid.NewString()
		newEvent.SeriesID = uuid.NewString()
	}

	if validatePriceEntry(event.TicketPrice) {
		newEvent.TicketPrice = event.TicketPrice
	} else {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-price",
			Message: "Invalid ticket price",
			Err:     fmt.Errorf("invalid ticket price"),
		}
	}

	if validatePriceEntry(event.PresaleTicketPrice) {
		newEvent.PresaleTicketPrice = event.PresaleTicketPrice
	} else {
		return models.Event{}, &EventValidationError{
			Field:   "event-presale-ticket-price",
			Message: "Invalid presale ticket price",
			Err:     fmt.Errorf("invalid presale ticket price"),
		}
	}

	attendance := make([]models.EventAttendance, 0, len(event.InviteeIDs)+1)
	attendance = append(attendance, models.EventAttendance{
		EventAttendanceID: uuid.NewString(),
		EventID:           newEvent.EventID,
		UserID:            userID,
		Status:            models.EventAttendanceConfirmed,
	})

	for _, inviteeID := range event.InviteeIDs {
		attendance = append(attendance, models.EventAttendance{
			EventAttendanceID: uuid.NewString(),
			EventID:           newEvent.EventID,
			UserID:            inviteeID,
			Status:            models.EventAttendanceUnseen,
		})
	}

	createdEvent, err := s.store.createEventWithAttendance(ctx, newEvent, attendance)
	if err != nil {
		return models.Event{}, fmt.Errorf("create event with attendance: %w", err)
	}

	return createdEvent, nil
}

func (s *Service) EditPage(ctx context.Context, userID, eventID string, band models.Band) (EventEditPageData, error) {
	event, err := s.store.getEventByEventIDAndBandID(ctx, eventID, band.BandID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit event: %w", err)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, s.store.db, band.BandID, userID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit setlists: %w", err)
	}

	todoLists, err := s.store.availableTodoLists(ctx, band.BandID, userID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit todo lists: %w", err)
	}

	checklists, err := s.store.eventChecklistTemplatesGetBand(ctx, band.BandID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit checklists: %w", err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, band.BandID, userID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit members: %w", err)
	}

	attendance, err := s.store.eventAttendanceGetByEventID(ctx, eventID, band.BandID)
	if err != nil {
		return EventEditPageData{}, fmt.Errorf("load event-edit attendance: %w", err)
	}

	selected := make(map[string]bool, len(attendance))
	for _, attendee := range attendance {
		selected[attendee.UserID] = true
	}

	invitees := EventInviteFields{BandName: band.Name}
	for _, member := range members {
		invitees.Members = append(invitees.Members, EventInvitee{
			User:     member,
			Selected: selected[member.UserID],
		})
	}

	data := EventEditPageData{
		EventPageData: EventPageData{
			Event:      event,
			Setlists:   setlists,
			TodoLists:  todoLists,
			Checklists: checklists,
		},
		Invitees: invitees,
	}

	return data, nil
}

func (s *Service) UpdateEvent(ctx context.Context, event UpdateEventInput, existingEvent models.Event, band models.Band, userID string) (models.Event, error) {

	if strings.TrimSpace(event.Name) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-name",
			Message: "Event name is required",
		}
	}

	if len([]rune(event.Name)) > 120 {
		return models.Event{}, &EventValidationError{
			Field:   "event-name",
			Message: "Event Name is too long",
		}
	}

	if len([]rune(event.ImageID)) > eventImageIDMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "artwork-path",
			Message: "Event image ID is too long",
		}
	}

	if len([]rune(event.ImagePath)) > eventImagePathMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "artwork-path",
			Message: "Event image path is too long",
		}
	}

	validatedEventType, err := validateEventType(event.EventType)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-type",
			Message: "Invalid event type",
			Err:     err,
		}
	}

	switch event.EventStatus {
	case models.EventStatusActive,
		models.EventStatusCompleted,
		models.EventStatusCancelled:
	default:
		return models.Event{}, &EventValidationError{
			Field:   "event-status",
			Message: "Invalid event status",
		}
	}

	if event.EventDate == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-date",
			Message: "Event date is required",
		}
	}

	if strings.TrimSpace(event.Timezone) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "event-timezone",
			Message: "Event timezone is required",
		}
	}

	location, err := time.LoadLocation(event.Timezone)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-timezone",
			Message: "Invalid event timezone",
			Err:     err,
		}
	}

	eventDate, parsedStartTime, parsedEndDate, parsedEndTime, err := parseEventDates(
		event.EventDate,
		event.StartTime,
		event.EndDate,
		event.EndTime,
		location,
	)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-schedule",
			Message: err.Error(),
			Err:     err,
		}
	}

	eventAges := strings.TrimSpace(string(event.Ages))
	validatedEventAges, err := validateEventAges(models.EventAges(eventAges))
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-ages",
			Message: "Invalid event ages",
			Err:     err,
		}
	}

	validatedRecurrence, err := validateRecurrence(models.EventRecurrence(event.Recurrence))
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-recurrence",
			Message: "Invalid event recurrence type",
			Err:     err,
		}
	}

	recurrenceCount := 0
	if validatedRecurrence != models.EventRecurrenceNone {
		recurrenceCountValue := strings.TrimSpace(event.RecurrenceCount)

		recurrenceCount, err = strconv.Atoi(recurrenceCountValue)
		if err != nil || recurrenceCount < 0 || recurrenceCount > 32 {
			return models.Event{}, &EventValidationError{
				Field:   "event-recurrence-count",
				Message: "Invalid event recurrence count",
				Err:     err,
			}
		}
	}

	setlistID := strings.TrimSpace(event.SetlistID)
	if setlistID != "" {
		validSetlist, err := s.store.setlistBelongsToBandAndUser(ctx, setlistID, band.BandID, userID)
		if err != nil {
			return models.Event{}, fmt.Errorf("validate event setlist: %w", err)
		}
		if !validSetlist {
			return models.Event{}, &EventValidationError{
				Field:   "event-setlist",
				Message: "Invalid setlist",
			}
		}
	}

	todoListID := strings.TrimSpace(event.TodoListID)
	if todoListID != "" {
		_, err := s.store.getTodoListByID(ctx, todoListID, band.BandID, userID)
		if errors.Is(err, database.ErrTodoListNotFound) {
			return models.Event{}, &EventValidationError{
				Field:   "event-todo-list",
				Message: "Invalid todo list",
				Err:     err,
			}
		}
		if err != nil {
			return models.Event{}, fmt.Errorf("validate event todo list: %w", err)
		}
	}

	if len([]rune(event.VenueName)) > eventVenueNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-venue-name",
			Message: "Venue name is too long",
		}
	}

	if len([]rune(event.AddressOne)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "address-one",
			Message: "Address line 1 is too long",
		}
	}

	if len([]rune(event.AddressTwo)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "address-two",
			Message: "Address line 2 is too long",
		}
	}

	if len([]rune(event.City)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "city",
			Message: "City is too long",
		}
	}

	if len([]rune(event.State)) > eventAddressMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "state",
			Message: "State is too long",
		}
	}

	if len([]rune(event.ZipCode)) > eventZipCodeMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "zip-code",
			Message: "Zipcode is too long",
		}
	}

	if len([]rune(event.SetLocation)) > eventSetLocationMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-location",
			Message: "Set location name is too long",
		}
	}

	if len([]rune(event.LoadInInstructions)) > eventLoadInInstructionsMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "load-in-instructions",
			Message: "Load-in instructions are too long",
		}
	}

	loadUpDate := event.LoadUpDate
	if loadUpDate == "" {
		loadUpDate = event.EventDate
	}
	parsedLoadUpTime, err := parseEventTimeInLocation(event.LoadUpTime, loadUpDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-up-time",
			Message: "Invalid load-up time",
			Err:     err,
		}
	}
	if event.LoadUpDate == "" && parsedLoadUpTime != nil && parsedStartTime != nil && parsedLoadUpTime.After(*parsedStartTime) {
		adjusted := parsedLoadUpTime.AddDate(0, 0, -1)
		parsedLoadUpTime = &adjusted
	}
	parsedDoorTime, err := parseEventTimeInLocation(event.DoorTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-door-time",
			Message: "Invalid door time",
			Err:     err,
		}
	}
	loadOutDate := event.LoadOutDate
	if loadOutDate == "" {
		loadOutDate = event.EventDate
	}
	parsedLoadOutTime, err := parseEventTimeInLocation(event.LoadOutTime, loadOutDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-out-time",
			Message: "Invalid load-out time",
			Err:     err,
		}
	}
	if event.LoadOutDate == "" && parsedLoadOutTime != nil && parsedStartTime != nil && parsedLoadOutTime.Before(*parsedStartTime) {
		adjusted := parsedLoadOutTime.AddDate(0, 0, 1)
		parsedLoadOutTime = &adjusted
	}
	parsedCallTime, err := parseEventTimeInLocation(event.CallTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-call-time",
			Message: "Invalid call time",
			Err:     err,
		}
	}
	parsedLoadInTime, err := parseEventTimeInLocation(event.LoadInTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-load-in-time",
			Message: "Invalid load-in time",
			Err:     err,
		}
	}
	parsedSoundCheckTime, err := parseEventTimeInLocation(event.SoundCheckTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-sound-check-time",
			Message: "Invalid sound check time",
			Err:     err,
		}
	}
	parsedSetTime, err := parseEventTimeInLocation(event.SetTime, event.EventDate, location)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-time",
			Message: "Invalid set time",
			Err:     err,
		}
	}
	setLengthSeconds, err := setLengthToSeconds(event.SetLength)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-set-length",
			Message: "Invalid set length",
			Err:     err,
		}
	}

	if len([]rune(event.TicketLink)) > eventTicketLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-link",
			Message: "Ticket link is too long",
		}
	}

	validatedTicketLink, err := validateEventLinks(event.TicketLink)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-link",
			Message: "invalid ticket link",
			Err:     err,
		}
	}

	if len([]rune(event.LinkOneName)) > eventLinkNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-one-name",
			Message: "Link one name is too long",
		}
	}

	if len([]rune(event.LinkOne)) > eventLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-one",
			Message: "Link one is too long",
		}
	}

	validatedLinkOne, err := validateEventLinks(event.LinkOne)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "link-one",
			Message: "invalid link one",
			Err:     err,
		}
	}

	if validatedLinkOne != "" && strings.TrimSpace(event.LinkOneName) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "link-one-name",
			Message: "Link one name is required when a URL is provided",
		}
	}

	if len([]rune(event.LinkTwoName)) > eventLinkNameMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-two-name",
			Message: "Link two name is too long",
		}
	}

	if len([]rune(event.LinkTwo)) > eventLinkMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "link-two",
			Message: "Link two is too long",
		}
	}

	validatedLinkTwo, err := validateEventLinks(event.LinkTwo)
	if err != nil {
		return models.Event{}, &EventValidationError{
			Field:   "link-two",
			Message: "invalid link two",
			Err:     err,
		}
	}

	if validatedLinkTwo != "" && strings.TrimSpace(event.LinkTwoName) == "" {
		return models.Event{}, &EventValidationError{
			Field:   "link-two-name",
			Message: "Link two name is required when a URL is provided",
		}
	}

	if len([]rune(event.Notes)) > eventNotesMaxLength {
		return models.Event{}, &EventValidationError{
			Field:   "event-notes",
			Message: "Event notes are too long",
		}
	}

	recurrenceUpdate := event.RecurrenceUpdate
	if existingEvent.SeriesID == "" {
		recurrenceUpdate = models.EventRecurrenceUpdateThis
		if validatedRecurrence != models.EventRecurrenceNone {
			recurrenceUpdate = models.EventRecurrenceUpdateAll
		}
	} else {
		switch recurrenceUpdate {
		case models.EventRecurrenceUpdateThis,
			models.EventRecurrenceUpdateFuture,
			models.EventRecurrenceUpdateAll:
		default:
			return models.Event{}, &EventValidationError{
				Field:   "event-recurrence-update",
				Message: "Invalid recurring event update scope",
			}
		}
	}

	if recurrenceUpdate == models.EventRecurrenceUpdateThis &&
		(validatedRecurrence != existingEvent.Recurrence || recurrenceCount != existingEvent.RecurrenceCount) {
		return models.Event{}, &EventValidationError{
			Field:   "event-recurrence-update",
			Message: "Choose future or all events to change recurrence settings",
		}
	}

	updatedEvent := existingEvent
	if event.Name != existingEvent.Name {
		updatedEvent.Slug = helpers.MakeSlug(event.Name)
	}

	updatedEvent.Name = event.Name
	updatedEvent.ImageID = event.ImageID
	updatedEvent.ImagePath = event.ImagePath
	updatedEvent.EventStatus = event.EventStatus
	updatedEvent.EventType = validatedEventType
	updatedEvent.Ages = validatedEventAges

	updatedEvent.EventDate = eventDate
	updatedEvent.StartTime = parsedStartTime
	updatedEvent.EndDate = parsedEndDate
	updatedEvent.EndTime = parsedEndTime
	updatedEvent.Timezone = event.Timezone

	updatedEvent.ReminderTimeOf = event.RemindAt.TimeOf
	updatedEvent.ReminderFiveMinBefore = parsedStartTime != nil && event.RemindAt.FiveMinBefore
	updatedEvent.ReminderThirtyMinBefore = parsedStartTime != nil && event.RemindAt.ThirtyMinBefore
	updatedEvent.ReminderHourBefore = parsedStartTime != nil && event.RemindAt.HourBefore
	updatedEvent.ReminderDayBefore = event.RemindAt.DayBefore

	updatedEvent.Recurrence = validatedRecurrence
	updatedEvent.RecurrenceCount = recurrenceCount

	updatedEvent.SetlistID = setlistID
	updatedEvent.TodoListID = todoListID

	updatedEvent.VenueName = event.VenueName
	updatedEvent.AddressOne = event.AddressOne
	updatedEvent.AddressTwo = event.AddressTwo
	updatedEvent.City = event.City
	updatedEvent.State = event.State
	updatedEvent.ZipCode = event.ZipCode

	updatedEvent.SetLocation = event.SetLocation
	updatedEvent.LoadInTime = parsedLoadInTime
	updatedEvent.LoadUpTime = parsedLoadUpTime
	updatedEvent.DoorTime = parsedDoorTime
	updatedEvent.LoadOutTime = parsedLoadOutTime
	updatedEvent.CallTime = parsedCallTime
	updatedEvent.SoundCheckTime = parsedSoundCheckTime
	updatedEvent.SetTime = parsedSetTime
	updatedEvent.LoadInInstructions = event.LoadInInstructions
	updatedEvent.SetLengthSeconds = setLengthSeconds

	updatedEvent.TicketLink = validatedTicketLink
	updatedEvent.TicketPrice = event.TicketPrice
	updatedEvent.PresaleTicketPrice = event.PresaleTicketPrice

	updatedEvent.LinkOneName = event.LinkOneName
	updatedEvent.LinkOne = validatedLinkOne
	updatedEvent.LinkTwoName = event.LinkTwoName
	updatedEvent.LinkTwo = validatedLinkTwo

	updatedEvent.Notes = event.Notes
	updatedEvent.UpdatedBy = userID

	if validatedRecurrence != models.EventRecurrenceNone {
		if updatedEvent.RecurrenceID == "" {
			updatedEvent.RecurrenceID = uuid.NewString()
		}
		if updatedEvent.SeriesID == "" {
			updatedEvent.SeriesID = uuid.NewString()
		}
	} else {
		updatedEvent.RecurrenceID = ""
		updatedEvent.SeriesID = ""
	}

	if validatePriceEntry(event.TicketPrice) {
		updatedEvent.TicketPrice = event.TicketPrice
	} else {
		return models.Event{}, &EventValidationError{
			Field:   "event-ticket-price",
			Message: "Invalid ticket price",
			Err:     fmt.Errorf("invalid ticket price"),
		}
	}

	if validatePriceEntry(event.PresaleTicketPrice) {
		updatedEvent.PresaleTicketPrice = event.PresaleTicketPrice
	} else {
		return models.Event{}, &EventValidationError{
			Field:   "event-presale-ticket-price",
			Message: "Invalid presale ticket price",
			Err:     fmt.Errorf("invalid presale ticket price"),
		}
	}

	var updated models.Event
	if recurrenceUpdate != models.EventRecurrenceUpdateThis {
		updated, err = s.store.updateEventSeries(
			ctx,
			updatedEvent,
			existingEvent,
			recurrenceUpdate,
			event.InviteeIDs,
			event.EditAttendance,
		)
	} else if event.EditAttendance {
		updated, err = s.store.updateEventWithAttendance(ctx, updatedEvent, event.InviteeIDs)
	} else {
		updated, err = s.store.updateEvent(ctx, updatedEvent)
	}
	if errors.Is(err, ErrEventRecurrenceCountTooSmall) {
		return models.Event{}, &EventValidationError{
			Field:   "event-recurrence-count",
			Message: "Recurrence count is too small to retain the selected event",
			Err:     err,
		}
	}
	if err != nil {
		return models.Event{}, fmt.Errorf("update event: %w", err)
	}

	return updated, nil
}
