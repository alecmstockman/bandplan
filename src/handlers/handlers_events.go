package handlers

import (
	"bandplan/src/clients"
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"bandplan/src/services"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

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

	data, err := h.Services.EventsPage(r.Context(), auth.User.UserID, auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", fmt.Errorf("HandlerEventsPage - err: %w", err),
		)
		http.Error(w, "Unable to load events", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = auth.User
	data.Band = auth.CurrentBand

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

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}

		slog.Error(
			"unable to parse event creation form",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	inviteeIDs, ok := readEventInvitees(w, r, user.UserID, band.BandID, user.UserID, r.PostFormValue("invite-band") == "true")
	if !ok {
		return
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
				"error", fileErr,
			)
			http.Error(w, "could not read event image", http.StatusBadRequest)
			return
		}
	}

	eventInput := services.CreateEventInput{
		Name: strings.TrimSpace(r.FormValue("event-name")),

		ImageID:   imageID,
		ImagePath: imagePath,

		EventDate: strings.TrimSpace(r.FormValue("event-date")),
		EndDate:   strings.TrimSpace(r.FormValue("event-end-date")),
		StartTime: strings.TrimSpace(r.FormValue("event-start-time")),
		EndTime:   strings.TrimSpace(r.FormValue("event-end-time")),
		Timezone:  strings.TrimSpace(r.FormValue("event-timezone")),

		EventType: models.EventType(strings.TrimSpace(r.FormValue("event-type"))),
		Ages:      models.EventAges(strings.TrimSpace(r.FormValue("event-ages"))),

		Recurrence:      models.EventRecurrence(strings.TrimSpace(r.FormValue("event-recurrence"))),
		RecurrenceCount: strings.TrimSpace(r.FormValue("event-recurrence-count")),

		SetlistID:   strings.TrimSpace(r.FormValue("event-setlist")),
		TodoListID:  strings.TrimSpace(r.FormValue("event-todo-list")),
		ChecklistID: strings.TrimSpace(r.FormValue("event-checklist")),

		SetLocation:        strings.TrimSpace(r.FormValue("event-set-location")),
		LoadInTime:         strings.TrimSpace(r.FormValue("event-load-in-time")),
		LoadInInstructions: strings.TrimSpace(r.FormValue("load-in-instructions")),
		SoundCheckTime:     strings.TrimSpace(r.FormValue("event-sound-check-time")),
		SetTime:            strings.TrimSpace(r.FormValue("event-set-time")),
		SetLength:          strings.TrimSpace(r.FormValue("event-set-length")),

		VenueName:  strings.TrimSpace(r.FormValue("venue-name")),
		AddressOne: strings.TrimSpace(r.FormValue("event-address-one")),
		AddressTwo: strings.TrimSpace(r.FormValue("event-address-two")),
		City:       strings.TrimSpace(r.FormValue("event-city")),
		State:      strings.TrimSpace(r.FormValue("event-state")),
		ZipCode:    strings.TrimSpace(r.FormValue("event-zip")),

		PresaleTicketPrice: strings.TrimSpace(r.FormValue("event-presale-ticket-price")),
		TicketPrice:        strings.TrimSpace(r.FormValue("event-ticket-price")),
		TicketLink:         strings.TrimSpace(r.FormValue("event-ticket-link")),

		Notes: strings.TrimSpace(r.FormValue("event-notes")),

		LinkOneName: strings.TrimSpace(r.FormValue("link-one-name")),
		LinkOne:     strings.TrimSpace(r.FormValue("link-one")),
		LinkTwoName: strings.TrimSpace(r.FormValue("link-two-name")),
		LinkTwo:     strings.TrimSpace(r.FormValue("link-two")),

		InviteeIDs: inviteeIDs,
	}

	createdEvent, err := h.Services.EventsCreateEvent(r.Context(), eventInput, band, user.UserID)
	if err != nil {
		if imageID != "" {
			if cleanupErr := h.Services.ServiceDeleteEventImageVersions(r.Context(), imageID, band.Slug); cleanupErr != nil {
				slog.Error(
					"unable to clean up event image after event creation failure",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", imageID,
					"error", cleanupErr,
				)
			}
		}

		var validationErr *services.EventValidationError

		if errors.As(err, &validationErr) {
			http.Error(w, validationErr.Message, http.StatusBadRequest)
			return
		}

		slog.Error(
			"unable to create event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to create event", http.StatusInternalServerError)
		return
	}

	notification := models.Notification{
		BandID:    &band.BandID,
		UserID:    user.UserID,
		Type:      models.NotificationEventCreated,
		ItemID:    createdEvent.EventID,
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
				if err := h.Services.SendPushToUser(ctx, userID, models.PushEventCreated, createdEvent.EventID); err != nil {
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

func (h Handler) HandlerEventDeleteSeriesFuture(w http.ResponseWriter, r *http.Request) {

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

	eventID := r.FormValue("event-id")
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	err = database.EventsTableDeleteEventSeriesFuture(
		eventID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		slog.Error(
			"unable to delete current and future events in series",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event-id", eventID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
		http.Error(w, "Unable to delete event series", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h Handler) HandlerEventDeleteSeriesAll(w http.ResponseWriter, r *http.Request) {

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

	eventID := r.FormValue("event-id")
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	err = database.EventsTableDeleteEventSeriesAll(
		eventID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		slog.Error(
			"unable to delete all events in series",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event-id", eventID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
		http.Error(w, "Unable to delete event series", http.StatusInternalServerError)
		return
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

	fmt.Println("Event: ")
	fmt.Printf("\n%+v\n", event)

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
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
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

	oldImageID := event.ImageID
	imageChanged := false
	temporaryImageID := r.FormValue("temporary-artwork-id")
	removeImage := r.FormValue("remove-artwork") == "true"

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

	eventInput := services.UpdateEventInput{
		CreateEventInput: services.CreateEventInput{
			Name: strings.TrimSpace(r.FormValue("event-name")),

			ImageID:   event.ImageID,
			ImagePath: event.ImagePath,

			EventDate: strings.TrimSpace(r.FormValue("event-date")),
			EndDate:   strings.TrimSpace(r.FormValue("event-end-date")),
			StartTime: strings.TrimSpace(r.FormValue("event-start-time")),
			EndTime:   strings.TrimSpace(r.FormValue("event-end-time")),
			Timezone:  strings.TrimSpace(r.FormValue("event-timezone")),

			EventType: models.EventType(strings.TrimSpace(r.FormValue("event-type"))),
			Ages:      models.EventAges(strings.TrimSpace(r.FormValue("event-ages"))),

			Recurrence:      models.EventRecurrence(strings.TrimSpace(r.FormValue("event-recurrence"))),
			RecurrenceCount: strings.TrimSpace(r.FormValue("event-recurrence-count")),

			SetlistID:   strings.TrimSpace(r.FormValue("event-setlist")),
			TodoListID:  strings.TrimSpace(r.FormValue("event-todo-list")),
			ChecklistID: strings.TrimSpace(r.FormValue("event-checklist")),

			SetLocation:        strings.TrimSpace(r.FormValue("event-set-location")),
			LoadInTime:         strings.TrimSpace(r.FormValue("event-load-in-time")),
			LoadInInstructions: strings.TrimSpace(r.FormValue("load-in-instructions")),
			SoundCheckTime:     strings.TrimSpace(r.FormValue("event-sound-check-time")),
			SetTime:            strings.TrimSpace(r.FormValue("event-set-time")),
			SetLength:          strings.TrimSpace(r.FormValue("event-set-length")),

			VenueName:  strings.TrimSpace(r.FormValue("venue-name")),
			AddressOne: strings.TrimSpace(r.FormValue("address-one")),
			AddressTwo: strings.TrimSpace(r.FormValue("address-two")),
			City:       strings.TrimSpace(r.FormValue("city")),
			State:      strings.TrimSpace(r.FormValue("state")),
			ZipCode:    strings.TrimSpace(r.FormValue("zip-code")),

			PresaleTicketPrice: strings.TrimSpace(r.FormValue("event-presale-ticket-price")),
			TicketPrice:        strings.TrimSpace(r.FormValue("event-ticket-price")),
			TicketLink:         strings.TrimSpace(r.FormValue("event-ticket-link")),

			Notes: strings.TrimSpace(r.FormValue("event-notes")),

			LinkOneName: strings.TrimSpace(r.FormValue("link-one-name")),
			LinkOne:     strings.TrimSpace(r.FormValue("link-one")),
			LinkTwoName: strings.TrimSpace(r.FormValue("link-two-name")),
			LinkTwo:     strings.TrimSpace(r.FormValue("link-two")),

			InviteeIDs: inviteeIDs,
		},
		EventStatus:      models.EventStatus(strings.TrimSpace(r.FormValue("event-status"))),
		RecurrenceUpdate: models.EventRecurrenceUpdate(strings.TrimSpace(r.FormValue("event-recurrence-update"))),
		EditAttendance:   editAttendance,
	}

	event, err = h.Services.EventsUpdateEvent(r.Context(), eventInput, event, band, user.UserID)
	if err != nil {
		if newImageID != "" {
			cleanupErr := h.Services.ServiceDeleteEventImageVersions(r.Context(), newImageID, band.Slug)
			if cleanupErr != nil {
				slog.Error(
					"unable to clean up new event image after event update failure",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", newImageID,
					"error", cleanupErr,
				)
			}
		}

		var validationErr *services.EventValidationError
		if errors.As(err, &validationErr) {
			http.Error(w, validationErr.Message, http.StatusBadRequest)
			return
		}

		slog.Error(
			"unable to update event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"image_id", newImageID,
			"error", err,
		)
		http.Error(w, "Unable to update event", http.StatusInternalServerError)
		return
	}

	if imageChanged && oldImageID != "" {
		imageInUse, imageUseErr := database.EventsTableEventImageInUse(r.Context(), oldImageID)
		if imageUseErr != nil {
			slog.Error(
				"unable to check old event image references",
				"request_id", requestlog.GetRequestID(r.Context()),
				"image_id", oldImageID,
				"error", imageUseErr,
			)
		} else if !imageInUse {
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

	// fmt.Println("band: ", bandDB.EmailAddress)
	// for _, e := range memberEmails {
	// 	fmt.Println("member: ", e)
	// }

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
