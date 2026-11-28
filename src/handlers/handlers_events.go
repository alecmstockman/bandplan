package handlers

import (
	"bandplan/src/clients"
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func parseEventSchedule(startDateValue, startTimeValue, endDateValue, endTimeValue string, location *time.Location) (time.Time, *time.Time, *time.Time, *time.Time, error) {
	startDate, err := time.ParseInLocation("2006-01-02", startDateValue, location)
	if err != nil {
		return time.Time{}, nil, nil, nil, errors.New("Invalid event start date")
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

func (h Handler) HandlerEventsPage(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	events, err := database.EventsTableGetAllEventsByBandIDAndUserID(band.BandID, user.UserID)
	if err != nil {
		log.Println("   Unable to get events: ", err)
		slog.Error(
			"unable to get all events",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to get events: ", http.StatusInternalServerError)
		return
	}

	upcoming, past := helpers.SplitEvents(events)

	data := models.EventsPageData{
		CSRFToken:      csrf.Token(r),
		User:           user,
		Band:           band,
		UpcomingEvents: upcoming,
		PastEvents:     past,
		Notifications:  notifications,
	}

	err = h.Tmpl.ExecuteTemplate(w, "events.html", data)
	if err != nil {
		slog.Error(
			"unable to execute events.html template",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		return
	}
}

func (h Handler) HandlerEventCreate(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand
	returnTo := r.URL.Query().Get("return")

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get setlist names and ids",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load setlists", http.StatusInternalServerError)
		return
	}

	todoLists, err := database.TodoListsTableGetListsByUserID(user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to get todo lists", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load todo lists", http.StatusInternalServerError)
		return
	}

	checklists, err := database.ChecklistListsTableGetChecklists(user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to get checklists", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load checklists", http.StatusInternalServerError)
		return
	}

	members, err := database.BandMembersGetMemberNameAndID(user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to get band members",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	invitees := models.EventInviteFields{BandName: band.Name}
	for _, member := range members {
		if member.UserID != user.UserID {
			invitees.Members = append(invitees.Members, models.EventInvitee{User: member, Selected: true})
		}
	}

	data := models.EventCreatePageData{
		CSRFToken:     csrf.Token(r),
		BackURL:       returnTo,
		User:          user,
		Band:          band,
		Setlists:      setlists,
		TodoLists:     todoLists,
		Checklists:    checklists,
		Notifications: notifications,
		Invitees:      invitees,
	}

	err = h.Tmpl.ExecuteTemplate(w, "event-create.html", data)
	if err != nil {
		slog.Error(
			"unable to execute event-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load event creation page", http.StatusInternalServerError)
		return
	}
}

func readEventInvitees(w http.ResponseWriter, r *http.Request, userID, bandID, excludedID string, inviteBand bool) ([]string, bool) {
	members, err := database.BandMembersGetMemberNameAndID(userID, bandID)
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

func (h Handler) HandlerEventSave(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		slog.Error(
			"unable to upload file, too large",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	inviteeIDs, ok := readEventInvitees(w, r, user.UserID, band.BandID, user.UserID, r.PostFormValue("invite-band") == "true")
	if !ok {
		return
	}

	setlistID := strings.TrimSpace(r.FormValue("event-setlist"))
	if setlistID != "" {
		validSetlist, err := database.SetlistsTableSetlistBelongsToBandAndUser(
			setlistID,
			band.BandID,
			auth.User.UserID,
		)
		if err != nil {
			slog.Error(
				"unable to validate event setlist",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
			http.Error(w, "Unable to validate setlist", http.StatusInternalServerError)
			return
		}
		if !validSetlist {
			http.Error(w, "Invalid setlist", http.StatusBadRequest)
			return
		}
	}

	todoListID := strings.TrimSpace(r.FormValue("event-todo-list"))
	if todoListID != "" {
		_, err := database.TodoListsTableGetListByID(todoListID, user.UserID, band.BandID)
		if errors.Is(err, database.ErrTodoListNotFound) {
			http.Error(w, "Invalid todo list", http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("unable to validate event todo list", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
			http.Error(w, "Unable to validate todo list", http.StatusInternalServerError)
			return
		}
	}

	checklistID := strings.TrimSpace(r.FormValue("event-checklist"))
	if checklistID != "" {
		_, err := database.ChecklistListsTableGetChecklistByID(checklistID, user.UserID, band.BandID)
		if errors.Is(err, database.ErrChecklistNotFound) {
			http.Error(w, "Invalid checklist", http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("unable to validate event checklist", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
			http.Error(w, "Unable to validate checklist", http.StatusInternalServerError)
			return
		}
	}

	imagePath := ""
	imageID := ""
	temporaryImageID := r.FormValue("temporary-artwork-id")

	if temporaryImageID != "" {
		imageID = temporaryImageID
		imagePath, err = h.Services.ServiceCreatePermEventImage(
			r.Context(),
			imageID,
			band.Slug,
		)
		if err != nil {
			slog.Error(
				"unable to save image versions",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			http.Error(w, "could not save image versions", http.StatusInternalServerError)
			return
		}
	} else {
		file, _, fileErr := r.FormFile("image-path")
		if fileErr == nil {
			defer file.Close()

			imageID = uuid.NewString()
			imagePath, err = h.Services.ServiceSaveEventImageVersions(r.Context(), file, imageID, band.Slug)
			if err != nil {
				slog.Error(
					"unable to save temp image",
					"request_id", requestlog.GetRequestID(r.Context()),
					"path", r.URL.Path,
					"error", err,
				)
				writeImageUploadError(w, err)
				return
			}
		} else if !errors.Is(fileErr, http.ErrMissingFile) {
			slog.Error(
				"unable to read event image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			http.Error(w, "could not read event image", http.StatusBadRequest)
			return
		}
	}

	name := strings.TrimSpace(r.FormValue("event-name"))
	date := strings.TrimSpace(r.FormValue("event-date"))
	eventType := strings.TrimSpace(r.FormValue("event-type"))
	// eventStatus := strings.TrimSpace(r.FormValue("event-status"))
	eventAges := strings.TrimSpace(r.FormValue("event-ages"))
	venueName := strings.TrimSpace(r.FormValue("venue-name"))
	addressOne := strings.TrimSpace(r.FormValue("event-address-one"))
	addressTwo := strings.TrimSpace(r.FormValue("event-address-two"))
	city := strings.TrimSpace(r.FormValue("event-city"))
	state := strings.TrimSpace(r.FormValue("event-state"))
	zipCode := strings.TrimSpace(r.FormValue("event-zip"))

	startTime := strings.TrimSpace(r.FormValue("event-start-time"))
	endDate := strings.TrimSpace(r.FormValue("event-end-date"))
	endTime := strings.TrimSpace(r.FormValue("event-end-time"))
	timeZone := strings.TrimSpace(r.FormValue("event-timezone"))
	recurrence := strings.TrimSpace((r.FormValue("event-recurrence")))

	ticketLink := strings.TrimSpace(r.FormValue("event-ticket-link"))
	presaleTicketPrice := strings.TrimSpace(r.FormValue("event-presale-ticket-price"))
	ticketPrice := strings.TrimSpace(r.FormValue("event-ticket-price"))

	setLocation := strings.TrimSpace(r.FormValue("event-set-location"))
	loadInTime := strings.TrimSpace(r.FormValue("event-load-in-time"))
	soundCheckTime := strings.TrimSpace(r.FormValue("event-sound-check-time"))
	setTime := strings.TrimSpace(r.FormValue("event-set-time"))
	setLength := strings.TrimSpace(r.FormValue("event-set-length"))
	loadInInstructions := strings.TrimSpace(r.FormValue("load-in-instructions"))

	linkOneName := strings.TrimSpace(r.FormValue("link-one-name"))
	linkOne := strings.TrimSpace(r.FormValue("link-one"))
	linkTwoName := strings.TrimSpace(r.FormValue("link-two-name"))
	linkTwo := strings.TrimSpace(r.FormValue("link-two"))

	eventNotes := strings.TrimSpace(r.FormValue("event-notes"))

	if name == "" {
		http.Error(w, "Event name is required", http.StatusBadRequest)
		return
	}
	if date == "" {
		http.Error(w, "Event date is required", http.StatusBadRequest)
		return
	}

	validatedEventType := models.EventType(eventType)
	switch validatedEventType {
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
	default:
		http.Error(w, "Invalid event type", http.StatusBadRequest)
		return
	}

	// validatedEventStatus := models.EventStatus(eventStatus)
	// switch validatedEventStatus {
	// case models.EventStatusActive,
	// 	models.EventStatusCompleted,
	// 	models.EventStatusCancelled:
	// default:
	// 	http.Error(w, "Invalid event status", http.StatusBadRequest)
	// 	return
	// }

	validatedEventAges := models.EventAges(eventAges)
	switch validatedEventAges {
	case models.EventNA,
		models.EventAllAges,
		models.Event18Plus,
		models.Event21Plus:
	default:
		http.Error(w, "Invalid event ages", http.StatusBadRequest)
		return
	}

	validatedRecurrence := models.EventRecurrence(recurrence)
	switch validatedRecurrence {
	case models.EventRecurrenceNone,
		models.EventRecurrenceDaily,
		models.EventRecurrenceWeekly,
		models.EventRecurrenceBiweekly,
		models.EventRecurrenceMonthly,
		models.EventRecurrenceYearly:
	default:
		http.Error(w, "Invalid event recurrence", http.StatusBadRequest)
		return
	}

	recurrenceCount := 0
	if validatedRecurrence != models.EventRecurrenceNone {
		recurrenceCountValue := strings.TrimSpace(r.FormValue("event-recurrence-count"))
		recurrenceCount, err = strconv.Atoi(recurrenceCountValue)
		if err != nil || recurrenceCount < 0 || recurrenceCount > 20 {
			http.Error(w, "Invalid event recurrence count", http.StatusBadRequest)
			return
		}
	}

	location, err := time.LoadLocation(timeZone)
	if err != nil {
		http.Error(w, "Invalid event timezone", http.StatusBadRequest)
		return
	}
	eventDate, parsedStartTime, parsedEndDate, parsedEndTime, err := parseEventSchedule(date, startTime, endDate, endTime, location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	parseEventTime := func(value string) (*time.Time, error) {
		if value == "" {
			return nil, nil
		}
		parsed, err := time.ParseInLocation("2006-01-02 15:04", date+" "+value, location)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}

	parsedLoadInTime, err := parseEventTime(loadInTime)
	if err != nil {
		http.Error(w, "Invalid load-in time", http.StatusBadRequest)
		return
	}
	parsedSoundCheckTime, err := parseEventTime(soundCheckTime)
	if err != nil {
		http.Error(w, "Invalid sound check time", http.StatusBadRequest)
		return
	}
	parsedSetTime, err := parseEventTime(setTime)
	if err != nil {
		http.Error(w, "Invalid set time", http.StatusBadRequest)
		return
	}

	setLengthSeconds := 0
	if setLength != "" {
		setLengthMinutes, err := strconv.Atoi(setLength)
		if err != nil || setLengthMinutes < 0 {
			http.Error(w, "Invalid set length", http.StatusBadRequest)
			return
		}
		setLengthSeconds = setLengthMinutes * 60
	}

	eventID := uuid.NewString()

	newEvent := models.Event{
		EventID: eventID,
		BandID:  auth.CurrentBand.BandID,

		Name:      name,
		Slug:      helpers.MakeSlug(name),
		ImageID:   imageID,
		ImagePath: imagePath,

		EventDate:       eventDate,
		EndDate:         parsedEndDate,
		EventType:       validatedEventType,
		Ages:            validatedEventAges,
		Recurrence:      validatedRecurrence,
		RecurrenceCount: recurrenceCount,
		EventStatus:     models.EventStatusActive,

		StartTime: parsedStartTime,
		EndTime:   parsedEndTime,
		Timezone:  timeZone,

		SetlistID:          setlistID,
		TodoListID:         todoListID,
		ChecklistID:        checklistID,
		SetLocation:        setLocation,
		LoadInTime:         parsedLoadInTime,
		LoadInInstructions: loadInInstructions,
		SoundCheckTime:     parsedSoundCheckTime,
		SetTime:            parsedSetTime,
		SetLengthSeconds:   setLengthSeconds,

		VenueName:  venueName,
		AddressOne: addressOne,
		AddressTwo: addressTwo,
		City:       city,
		State:      state,
		ZipCode:    zipCode,

		PresaleTicketPrice: presaleTicketPrice,
		TicketPrice:        ticketPrice,
		TicketLink:         ticketLink,

		Notes: eventNotes,

		LinkOneName: linkOneName,
		LinkOne:     linkOne,
		LinkTwoName: linkTwoName,
		LinkTwo:     linkTwo,

		CreatedBy: auth.User.UserID,
		UpdatedBy: auth.User.UserID,
	}

	if validatedRecurrence != models.EventRecurrenceNone {
		newEvent.RecurrenceID = uuid.NewString()
		newEvent.SeriesID = uuid.NewString()
	}

	attendance := make([]models.EventAttendance, 0, len(inviteeIDs)+1)
	attendance = append(attendance, models.EventAttendance{
		EventAttendanceID: uuid.NewString(),
		EventID:           eventID,
		UserID:            user.UserID,
		Status:            models.EventAttendanceConfirmed,
	})

	for _, inviteeID := range inviteeIDs {
		attendance = append(attendance, models.EventAttendance{
			EventAttendanceID: uuid.NewString(),
			EventID:           eventID,
			UserID:            inviteeID,
			Status:            models.EventAttendanceUnseen,
		})
	}

	_, err = database.EventsTableCreateEventWithAttendance(newEvent, attendance)
	if err != nil {
		log.Println("   Unable to save event to database: ", err)
		http.Error(w, "Unable to save event to database", http.StatusInternalServerError)
		return
	}

	notification := models.Notification{
		BandID:    &band.BandID,
		UserID:    user.UserID,
		Type:      models.NotificationEventCreated,
		ItemID:    newEvent.EventID,
		Body:      models.NotifBodyEventCreated,
		CreatedBy: user.UserID,
	}

	recipientIDs, err := h.Services.CreateMemberNotifications(r.Context(), notification, inviteeIDs)
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"type", notification.Type,
			"error", err,
		)
	} else {
		for _, recipientID := range recipientIDs {
			if h.Hub != nil {
				h.Hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				if err := h.Services.SendPushToUser(ctx, userID, models.PushEventCreated, eventID); err != nil {
					slog.Warn(
						"unable to send event created push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h Handler) HandlerEventDelete(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	eventID := r.URL.Query().Get("event-id")

	err = database.EventsTableDeleteEvent(eventID, user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to delete event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event-id", eventID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h Handler) HandlerEventPage(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	eventID := r.URL.Query().Get("event-id")
	returnTo := r.URL.Query().Get("return")

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, band.BandID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.Error(
			"unable to get event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "2 Unable to get event", http.StatusInternalServerError)
		return
	}

	attendance, err := database.EventAttendanceGetByEventID(r.Context(), eventID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to get event attendance",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"error", err,
		)
		http.Error(w, "Unable to get event attendance", http.StatusInternalServerError)
		return
	}

	var currentAttendance *models.EventAttendance
	confirmedCount := 0
	for i := range attendance {
		if attendance[i].Status == models.EventAttendanceConfirmed {
			confirmedCount++
		}
		if attendance[i].UserID == user.UserID {
			currentAttendance = &attendance[i]
		}
	}

	if returnTo == "" {
		returnTo = "/"
	}

	data := models.EventPageData{
		CSRFToken:         csrf.Token(r),
		BackURL:           returnTo,
		User:              user,
		Band:              band,
		Event:             event,
		Time:              time.Now(),
		GoogleCalendarURL: helpers.GoogleCalendarURL(event),
		Attendance:        attendance,
		CurrentAttendance: currentAttendance,
		ConfirmedCount:    confirmedCount,
		AttendanceCount:   len(attendance),
	}

	if returnTo == "calendar" {
		data.BackURL = "/calendar"
	}

	err = h.Tmpl.ExecuteTemplate(w, "event.html", data)
	if err != nil {
		log.Println("   Unable to open events page: ", err)
		return
	}
}

func (h Handler) HandlerEventAttendanceUpdate(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\n- HandlerEventAttendanceUpdate")

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	eventID := strings.TrimSpace(r.PostFormValue("event-id"))
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	status := models.EventAttendanceStatus(strings.TrimSpace(r.PostFormValue("status")))
	switch status {
	case models.EventAttendanceUnseen,
		models.EventAttendanceMaybe,
		models.EventAttendanceConfirmed,
		models.EventAttendanceCannot:
	default:
		http.Error(w, "Invalid attendance status", http.StatusBadRequest)
		return
	}

	updated, allConfirmed, err := database.EventAttendanceUpdateStatus(
		r.Context(),
		eventID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
		status,
	)
	if err != nil {
		slog.Error(
			"unable to update event attendance",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"error", err,
		)
		http.Error(w, "Unable to update attendance", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "You are not invited to this event", http.StatusForbidden)
		return
	}

	if allConfirmed == true {

		notification := models.Notification{
			BandID:    &band.BandID,
			UserID:    user.UserID,
			Type:      models.NotificationEventAllConfirmed,
			ItemID:    eventID,
			Body:      models.NotifBodyEventAllConfirmed,
			CreatedBy: user.UserID,
		}

		recipientIDs, err := h.Services.CreateBandNotification(r.Context(), notification)

		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notification.Type,
				"error", err,
			)
		} else {
			for _, recipientID := range recipientIDs {
				if h.Hub != nil {
					h.Hub.PublishNotification(band.BandID, recipientID)
				}
			}

			go func(userIDs []string) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()

				for _, userID := range userIDs {
					if err := h.Services.SendPushToUser(ctx, userID, models.PushEventAllConfirmed, eventID); err != nil {
						slog.Warn(
							"unable to send event updated push",
							"user_id", userID,
							"error", err,
						)
					}
				}
			}(recipientIDs)
		}
	}

	params := url.Values{"event-id": {eventID}}
	http.Redirect(w, r, "/event?"+params.Encode(), http.StatusSeeOther)
}

func (h Handler) HandlerEventEdit(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	eventID := r.URL.Query().Get("event-id")
	returnTo := r.URL.Query().Get("return")

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, band.BandID)
	if err != nil {
		log.Println("   Unable to get event: ", err)
		http.Error(w, "3 Unable to get event", http.StatusInternalServerError)
		return
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get setlist names and ids",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load setlists", http.StatusInternalServerError)
		return
	}

	todoLists, err := database.TodoListsTableGetListsByUserID(user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to get todo lists", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load todo lists", http.StatusInternalServerError)
		return
	}

	checklists, err := database.ChecklistListsTableGetChecklists(user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to get checklists", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load checklists", http.StatusInternalServerError)
		return
	}

	members, err := database.BandMembersGetMemberNameAndID(user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to get event invitees", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	attendance, err := database.EventAttendanceGetByEventID(r.Context(), eventID, band.BandID)
	if err != nil {
		slog.Error("unable to get event attendance", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to load event attendance", http.StatusInternalServerError)
		return
	}
	selected := make(map[string]bool, len(attendance))
	for _, attendee := range attendance {
		selected[attendee.UserID] = true
	}

	invitees := models.EventInviteFields{BandName: band.Name}
	for _, member := range members {
		invitees.Members = append(invitees.Members, models.EventInvitee{User: member, Selected: selected[member.UserID]})
	}

	data := models.EventEditPageData{
		EventPageData: models.EventPageData{
			CSRFToken:  csrf.Token(r),
			BackURL:    returnTo,
			User:       user,
			Band:       band,
			Event:      event,
			Setlists:   setlists,
			TodoLists:  todoLists,
			Checklists: checklists,
		},
		Invitees: invitees,
	}

	err = h.Tmpl.ExecuteTemplate(w, "event-edit.html", data)
	if err != nil {
		log.Println("   Unable to open events page: ", err)
		return
	}
}

func (h Handler) HandlerEventUpdate(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	eventID := r.FormValue("event-id")

	if eventID == "" {
		slog.Error(
			"No event ID on event update form",
			"request_id", requestlog.GetRequestID(r.Context()),
		)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	band := auth.CurrentBand

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to get event from database",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to update event", http.StatusInternalServerError)
		return
	}

	editAttendance := r.PostFormValue("edit-attendance") == "true"
	var inviteeIDs []string
	if editAttendance {
		var ok bool
		inviteeIDs, ok = readEventInvitees(w, r, user.UserID, band.BandID, "", false)
		if !ok {
			return
		}
	}

	setlistID := strings.TrimSpace(r.FormValue("event-setlist"))
	if setlistID != "" {
		validSetlist, err := database.SetlistsTableSetlistBelongsToBandAndUser(
			setlistID,
			band.BandID,
			auth.User.UserID,
		)
		if err != nil {
			slog.Error(
				"unable to validate event setlist",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
			http.Error(w, "Unable to validate setlist", http.StatusInternalServerError)
			return
		}
		if !validSetlist {
			http.Error(w, "Invalid setlist", http.StatusBadRequest)
			return
		}
	}
	event.SetlistID = setlistID

	todoListID := strings.TrimSpace(r.FormValue("event-todo-list"))
	if todoListID != "" {
		_, err := database.TodoListsTableGetListByID(todoListID, user.UserID, band.BandID)
		if errors.Is(err, database.ErrTodoListNotFound) {
			http.Error(w, "Invalid todo list", http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("unable to validate event todo list", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
			http.Error(w, "Unable to validate todo list", http.StatusInternalServerError)
			return
		}
	}
	event.TodoListID = todoListID

	checklistID := strings.TrimSpace(r.FormValue("event-checklist"))
	if checklistID != "" {
		_, err := database.ChecklistListsTableGetChecklistByID(checklistID, user.UserID, band.BandID)
		if errors.Is(err, database.ErrChecklistNotFound) {
			http.Error(w, "Invalid checklist", http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("unable to validate event checklist", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
			http.Error(w, "Unable to validate checklist", http.StatusInternalServerError)
			return
		}
	}
	event.ChecklistID = checklistID

	oldImageID := event.ImageID
	imageChanged := false
	temporaryImageID := r.FormValue("temporary-artwork-id")
	removeImage := r.FormValue("remove-artwork") == "true"

	name := strings.TrimSpace(r.FormValue("event-name"))
	if name == "" {
		http.Error(w, "Event name is required", http.StatusBadRequest)
		return
	}

	date := strings.TrimSpace(r.FormValue("event-date"))
	endDate := strings.TrimSpace(r.FormValue("event-end-date"))

	if date == "" {
		http.Error(w, "Event date is required", http.StatusBadRequest)
		return
	}

	timeZone := strings.TrimSpace(r.FormValue("event-timezone"))

	location, err := time.LoadLocation(timeZone)
	if err != nil {
		http.Error(w, "Invalid event timezone", http.StatusBadRequest)
		return
	}
	event.Timezone = timeZone

	startTime := strings.TrimSpace(r.FormValue("event-start-time"))
	endTime := strings.TrimSpace(r.FormValue("event-end-time"))
	eventDate, parsedStartTime, parsedEndDate, parsedEndTime, err := parseEventSchedule(date, startTime, endDate, endTime, location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	event.EventDate = eventDate
	event.StartTime = parsedStartTime
	event.EndDate = parsedEndDate
	event.EndTime = parsedEndTime

	if name != event.Name {
		event.Name = name
		event.Slug = helpers.MakeSlug(name)
	}

	event.Location = strings.TrimSpace(r.FormValue("location"))
	event.Address = strings.TrimSpace(r.FormValue("event-location"))
	event.VenueName = strings.TrimSpace(r.FormValue("venue-name"))
	event.AddressOne = strings.TrimSpace(r.FormValue("address-one"))
	event.AddressTwo = strings.TrimSpace(r.FormValue("address-two"))
	event.City = strings.TrimSpace(r.FormValue("city"))
	event.State = strings.TrimSpace(r.FormValue("state"))
	event.ZipCode = strings.TrimSpace(r.FormValue("zip-code"))

	event.SetLocation = strings.TrimSpace(r.FormValue("event-set-location"))
	event.LoadInInstructions = strings.TrimSpace(r.FormValue("load-in-instructions"))

	presaleTicketPrice := strings.TrimSpace(r.FormValue("event-presale-ticket-price"))
	ticketPrice := strings.TrimSpace(r.FormValue("event-ticket-price"))
	event.TicketLink = strings.TrimSpace(r.FormValue("event-ticket-link"))

	if helpers.ValidatePriceEntry(presaleTicketPrice) {
		event.PresaleTicketPrice = presaleTicketPrice
	} else {
		slog.Error(
			"unable to validate presales ticket price entry",
			"request_id", requestlog.GetRequestID(r.Context()),
		)
		http.Error(w, "invalid presale ticket price entry", http.StatusBadRequest)
		return
	}

	if helpers.ValidatePriceEntry(ticketPrice) {
		event.TicketPrice = ticketPrice
	} else {
		slog.Error(
			"unable to validate ticket price entry",
			"request_id", requestlog.GetRequestID(r.Context()),
		)
		http.Error(w, "invalid ticket price entry", http.StatusBadRequest)
		return
	}

	event.Notes = strings.TrimSpace(r.FormValue("event-notes"))
	event.LinkOneName = strings.TrimSpace(r.FormValue("link-one-name"))
	event.LinkOne = strings.TrimSpace(r.FormValue("link-one"))
	event.LinkTwoName = strings.TrimSpace(r.FormValue("link-two-name"))
	event.LinkTwo = strings.TrimSpace(r.FormValue("link-two"))
	event.UpdatedBy = auth.User.UserID

	eventType := strings.TrimSpace(r.FormValue("event-type"))

	validatedEventType := models.EventType(eventType)
	switch validatedEventType {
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
	default:
		http.Error(w, "Invalid event type", http.StatusBadRequest)
		return
	}
	event.EventType = validatedEventType

	eventStatus := models.EventStatus(strings.TrimSpace(r.FormValue("event-status")))
	switch eventStatus {
	case models.EventStatusActive,
		models.EventStatusCompleted,
		models.EventStatusCancelled:
	default:
		http.Error(w, "Invalid event status", http.StatusBadRequest)
		return
	}
	event.EventStatus = eventStatus

	eventAges := models.EventAges(strings.TrimSpace(r.FormValue("event-ages")))
	switch eventAges {
	case models.EventNA,
		models.EventAllAges,
		models.Event18Plus,
		models.Event21Plus:
	default:
		http.Error(w, "Invalid event ages", http.StatusBadRequest)
		return
	}
	event.Ages = eventAges

	parseEventTime := func(value string) (*time.Time, error) {
		if value == "" {
			return nil, nil
		}
		parsed, err := time.ParseInLocation("2006-01-02 15:04", date+" "+value, location)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}

	recurrence := strings.TrimSpace((r.FormValue("event-recurrence")))
	validatedRecurrence := models.EventRecurrence(recurrence)
	switch validatedRecurrence {
	case models.EventRecurrenceNone,
		models.EventRecurrenceDaily,
		models.EventRecurrenceWeekly,
		models.EventRecurrenceBiweekly,
		models.EventRecurrenceMonthly,
		models.EventRecurrenceYearly:
	default:
		http.Error(w, "Invalid event recurrence", http.StatusBadRequest)
		return
	}
	event.Recurrence = validatedRecurrence

	event.RecurrenceCount = 0
	if validatedRecurrence != models.EventRecurrenceNone {
		recurrenceCountValue := strings.TrimSpace(r.FormValue("event-recurrence-count"))
		recurrenceCount, err := strconv.Atoi(recurrenceCountValue)
		if err != nil || recurrenceCount < 0 || recurrenceCount > 20 {
			http.Error(w, "Invalid event recurrence count", http.StatusBadRequest)
			return
		}
		event.RecurrenceCount = recurrenceCount

		if event.RecurrenceID == "" {
			event.RecurrenceID = uuid.NewString()
		}
		if event.SeriesID == "" {
			event.SeriesID = uuid.NewString()
		}
	} else {
		event.RecurrenceID = ""
		event.SeriesID = ""
	}

	loadInTime := strings.TrimSpace(r.FormValue("event-load-in-time"))
	parsedLoadInTime, err := parseEventTime(loadInTime)
	if err != nil {
		http.Error(w, "Invalid load-in time", http.StatusBadRequest)
		return
	}
	event.LoadInTime = parsedLoadInTime

	soundCheckTime := strings.TrimSpace(r.FormValue("event-sound-check-time"))
	parsedSoundCheckTime, err := parseEventTime(soundCheckTime)
	if err != nil {
		http.Error(w, "Invalid sound check time", http.StatusBadRequest)
		return
	}
	event.SoundCheckTime = parsedSoundCheckTime

	setTime := strings.TrimSpace(r.FormValue("event-set-time"))
	parsedSetTime, err := parseEventTime(setTime)
	if err != nil {
		http.Error(w, "Invalid set time", http.StatusBadRequest)
		return
	}
	event.SetTime = parsedSetTime

	setLength := strings.TrimSpace(r.FormValue("event-set-length"))
	setLengthSeconds := 0

	if setLength != "" {
		setLengthMinutes, err := strconv.Atoi(setLength)
		if err != nil || setLengthMinutes < 0 {
			http.Error(w, "Invalid set length", http.StatusBadRequest)
			return
		}
		setLengthSeconds = setLengthMinutes * 60
	}
	event.SetLengthSeconds = setLengthSeconds

	newImageID := ""

	if temporaryImageID != "" {
		imagePath, err := h.Services.ServiceCreatePermEventImage(r.Context(), temporaryImageID, band.Slug)
		if err != nil {
			slog.Error(
				"unable to save permanent event images",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
			http.Error(w, "Could not save event image versions", http.StatusInternalServerError)
			return
		}

		newImageID = temporaryImageID
		event.ImageID = temporaryImageID
		event.ImagePath = imagePath
		imageChanged = true

	} else if removeImage {
		event.ImageID = ""
		event.ImagePath = ""
		imageChanged = true
	}

	if editAttendance {
		event, err = database.EventsTableUpdateEventWithAttendance(r.Context(), event, inviteeIDs)
	} else {
		event, err = database.EventsTableUpdateEvent(event)
	}
	if err != nil {
		if newImageID != "" {
			cleanupErr := h.Services.ServiceDeleteEventImageVersions(r.Context(), newImageID, band.Slug)
			if cleanupErr != nil {
				slog.Error(
					"unable to clean up new event image after database failure",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", newImageID,
					"error", cleanupErr,
				)
			}
		}

		slog.Error(
			"unable to save event to database",
			"request_id", requestlog.GetRequestID(r.Context()),
			"image_id", newImageID,
			"error", err,
		)
		http.Error(w, "Unable to save event to database", http.StatusInternalServerError)
		return
	}

	if imageChanged && oldImageID != "" {
		err = h.Services.ServiceDeleteEventImageVersions(r.Context(), oldImageID, band.Slug)
		if err != nil {
			slog.Error(
				"unable to delete old event image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"image_id", oldImageID,
				"error", err,
			)
		}
	}

	notification := models.Notification{
		BandID:    &band.BandID,
		UserID:    user.UserID,
		Type:      models.NotificationEventUpdated,
		ItemID:    event.EventID,
		Body:      models.NotifBodyEventUpdated,
		CreatedBy: user.UserID,
	}

	var recipientIDs []string
	if editAttendance {
		recipientIDs, err = h.Services.CreateMemberNotifications(r.Context(), notification, inviteeIDs)
	} else {
		recipientIDs, err = h.Services.CreateBandNotification(r.Context(), notification)
	}
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"type", notification.Type,
			"error", err,
		)
	} else {
		for _, recipientID := range recipientIDs {
			if h.Hub != nil {
				h.Hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				if err := h.Services.SendPushToUser(ctx, userID, models.PushEventUpdated, eventID); err != nil {
					slog.Warn(
						"unable to send event updated push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	params := url.Values{"event-id": {eventID}}

	switch returnTo := r.PostFormValue("return"); returnTo {
	case "/events", "/calendar", "/home", "/":
		params.Set("return", returnTo)
	}

	http.Redirect(w, r, "/event?"+params.Encode(), http.StatusSeeOther)
}

func (h Handler) HandlerEventTempArt(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Println("   Error parsing from while creating a new event: ", err)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}

	defer r.MultipartForm.RemoveAll()

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("image-path")
	if err != nil {
		if err != http.ErrMissingFile {
			log.Println("   Unable to read image file:", err)
			http.Error(w, "Unable to read image", http.StatusBadRequest)
			return
		}

		log.Println("   No event image uploaded")
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.Services.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "event")
		if err != nil {
			slog.Error(
				"unable to save temp image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeImageUploadError(w, err)
			return
		}
	}

	data := models.ArtworkPreviewData{
		ArtworkID:  imageID,
		PreviewURL: previewURL,
	}

	err = h.Tmpl.ExecuteTemplate(w, "event_image_preview", data)
	if err != nil {
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h Handler) HandlerEventTempArtDelete(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	temporaryImageID := r.FormValue("artwork-id")
	if temporaryImageID != "" {
		err = h.Services.ServiceDeleteTempImage(r.Context(), temporaryImageID, band.Slug)
		if err != nil {
			slog.Error(
				"unable to remove temporary event images",
				"request_id", requestlog.GetRequestID(r.Context()),
				"image_id", temporaryImageID,
				"error", err,
			)
			http.Error(w, "Unable to remove image", http.StatusInternalServerError)
			return
		}
	}

	data := models.SongDownloadData{
		User: user,
		Band: band,
	}

	err = h.Tmpl.ExecuteTemplate(w, "event_image_reset", data)
	if err != nil {
		log.Println("   Unable to exececute : ", err)
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h Handler) HandlerEventShareEmailOptions(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	event, err := database.EventsTableGetEventByEventIDAndBandID(
		r.URL.Query().Get("event-id"),
		auth.CurrentBand.BandID,
	)
	if err != nil {
		slog.Error(
			"unable to get event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to get event", http.StatusInternalServerError)
		return
	}

	members, err := database.BandMembersGetMemberNameAndID(
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		log.Println("   Unable to get band members: ", err)
		http.Error(w, "Unable to get band members", http.StatusInternalServerError)
		return
	}

	data := models.EventEmailShareData{
		CSRFToken: csrf.Token(r),
		User:      auth.User,
		Band:      auth.CurrentBand,
		Members:   members,
		Event:     event,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "email_share_email_options", data); err != nil {
		log.Println("   Unable to render event share email options: ", err)
		http.Error(w, "Unable to load email options", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerEventShareEmail(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\n- HandlerEventShareEmail")
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	fmt.Printf("\nband: \n%+v", band)

	members, err := database.BandMembersGetMembersByBandID(band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
	}

	bandDB, err := database.BandsTableGetBandByBandID(band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
	}

	eventID := r.FormValue("event-id")

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, bandDB.BandID)
	if err != nil {
		slog.Error(
			"unable to load event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load event", http.StatusInternalServerError)
	}

	bandID := r.FormValue("band-id")
	fmt.Println("bandID: ", bandID)

	var memberEmails []string

	for i, _ := range members {
		label := fmt.Sprintf("user-id-%d", i)
		userID := r.FormValue(label)

		for _, m := range members {
			if userID == m.UserID {
				memberEmails = append(memberEmails, m.Email)
			}
		}
	}

	fmt.Println("band: ", bandDB.EmailAddress)
	for _, e := range memberEmails {
		fmt.Println("member: ", e)
	}

	data := models.EventEmailData{
		User:   user,
		Band:   bandDB,
		Emails: memberEmails,
		Event:  event,
	}

	if err := clients.SendEventEmail(data); err != nil {
		slog.Error(
			"unable to send setlist email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to send setlist email", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
