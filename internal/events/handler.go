package events

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/calendar"
	"bandplan/internal/clients"
	"bandplan/internal/database"
	"bandplan/internal/files"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/reminders"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl    *template.Template
	images  *images.Service
	files   *files.Service
	service *Service
}

func NewHandler(
	tmpl *template.Template,
	imageService *images.Service,
	fileService *files.Service,
	service *Service,
) *Handler {
	return &Handler{tmpl: tmpl, images: imageService, files: fileService, service: service}
}

func (h *Handler) EventsPage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data, err := h.service.EventsPage(r.Context(), authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"Unable to load events page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", fmt.Errorf("HandlerEventsPage - err: %w", err),
		)
		http.Error(w, "Unable to load eventspage", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = authCtx.User
	data.Band = authCtx.CurrentBand

	err = h.tmpl.ExecuteTemplate(w, "events.html", data)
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

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.CreateEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	returnTo := r.URL.Query().Get("return")

	data, err := h.service.EventCreatePage(r.Context(), user.UserID, band)
	if err != nil {

		var validationErr *EventValidationError

		if errors.As(err, &validationErr) {
			http.Error(w, validationErr.Message, http.StatusBadRequest)
			return
		}

		slog.Error(
			"unable to load create event page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", fmt.Errorf("HandlerEventCreate - err: %w", err),
		)
		http.Error(w, "Unable to load create event page", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.BackURL = returnTo
	data.User = user
	data.Band = band

	err = h.tmpl.ExecuteTemplate(w, "event-create.html", data)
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

func readEventInvitees(w http.ResponseWriter, r *http.Request, bandID, userID, excludedID string, inviteBand bool) ([]string, bool) {
	members, err := database.BandMembersGetMemberNameAndID(bandID, userID)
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

func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.CreateEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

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

	checklistTemplates := readEventChecklistTemplates(r)
	if len(checklistTemplates) > 0 && (!user.Permissions.EditEvents || !user.Permissions.CreateTodos) {
		http.Error(w, "Adding checklists requires event-edit and checklist-create permission", http.StatusForbidden)
		return
	}
	inviteeIDs, ok := readEventInvitees(w, r, band.BandID, user.UserID, user.UserID, r.PostFormValue("invite-band") == "true")
	if !ok {
		return
	}

	imagePath := ""
	imageID := ""
	temporaryImageID := r.FormValue("temporary-artwork-id")

	if temporaryImageID != "" {
		imageID = temporaryImageID
		imagePath, err = h.images.ServiceCreatePermEventImage(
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
			imagePath, err = h.images.ServiceSaveEventImageVersions(r.Context(), file, imageID, band.Slug)
			if err != nil {
				slog.Error(
					"unable to save temp image",
					"request_id", requestlog.GetRequestID(r.Context()),
					"path", r.URL.Path,
					"error", err,
				)
				images.WriteUploadError(w, err)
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

	eventInput := CreateEventInput{
		ChecklistTemplates: checklistTemplates,
		Name:               strings.TrimSpace(r.FormValue("event-name")),

		ImageID:   imageID,
		ImagePath: imagePath,

		EventDate: strings.TrimSpace(r.FormValue("event-date")),
		EndDate:   strings.TrimSpace(r.FormValue("event-end-date")),
		StartTime: strings.TrimSpace(r.FormValue("event-start-time")),
		EndTime:   strings.TrimSpace(r.FormValue("event-end-time")),
		Timezone:  strings.TrimSpace(r.FormValue("event-timezone")),

		RemindAt: reminders.RemindAtInput{
			TimeOf:          r.PostForm.Get("reminder-time-of") == "true",
			FiveMinBefore:   r.PostForm.Get("reminder-five-min-before") == "true",
			ThirtyMinBefore: r.PostForm.Get("reminder-thirty-min-before") == "true",
			HourBefore:      r.PostForm.Get("reminder-hour-before") == "true",
			DayBefore:       r.PostForm.Get("reminder-day-before") == "true",
		},

		EventType: models.EventType(strings.TrimSpace(r.FormValue("event-type"))),
		Ages:      models.EventAges(strings.TrimSpace(r.FormValue("event-ages"))),

		Recurrence:      models.EventRecurrence(strings.TrimSpace(r.FormValue("event-recurrence"))),
		RecurrenceCount: strings.TrimSpace(r.FormValue("event-recurrence-count")),

		SetlistID:  strings.TrimSpace(r.FormValue("event-setlist")),
		TodoListID: strings.TrimSpace(r.FormValue("event-todo-list")),

		SetLocation:        strings.TrimSpace(r.FormValue("event-set-location")),
		LoadInTime:         strings.TrimSpace(r.FormValue("event-load-in-time")),
		LoadUpTime:         strings.TrimSpace(r.FormValue("event-load-up-time")),
		LoadUpDate:         strings.TrimSpace(r.FormValue("event-load-up-date")),
		DoorTime:           strings.TrimSpace(r.FormValue("event-door-time")),
		LoadOutTime:        strings.TrimSpace(r.FormValue("event-load-out-time")),
		LoadOutDate:        strings.TrimSpace(r.FormValue("event-load-out-date")),
		CallTime:           strings.TrimSpace(r.FormValue("event-call-time")),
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

	createdEvent, err := h.service.EventsCreateEvent(r.Context(), eventInput, band, user.UserID)
	if err != nil {
		if imageID != "" {
			if cleanupErr := h.images.ServiceDeleteEventImageVersions(r.Context(), imageID, band.Slug); cleanupErr != nil {
				slog.Warn(
					"unable to clean up event image after event creation failure",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", imageID,
					"error", cleanupErr,
				)
			}
		}

		if errors.Is(err, database.ErrEventChecklistForbidden) {
			http.Error(w, database.ErrEventChecklistForbidden.Error(), http.StatusForbidden)
			return
		}
		if errors.Is(err, database.ErrInvalidEventChecklist) {
			http.Error(w, "A selected band template is no longer available", http.StatusBadRequest)
			return
		}
		var validationErr *EventValidationError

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

	analytics.Capture(r.Context(), "event_created", map[string]any{
		"band_id":         band.BandID,
		"event_id":        createdEvent.EventID,
		"event_type":      string(eventInput.EventType),
		"recurrence":      string(eventInput.Recurrence),
		"invitee_count":   len(inviteeIDs),
		"has_setlist":     eventInput.SetlistID != "",
		"has_todo_list":   eventInput.TodoListID != "",
		"has_image":       imageID != "",
		"checklist_count": len(checklistTemplates),
	})

	message := fmt.Sprintf("%s invited you to %s", user.DisplayName, createdEvent.Name)

	notification := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       models.NotificationEventCreated,
		ItemID:     createdEvent.EventID,
		Body:       models.NotifBodyEventCreated,
		ParentName: createdEvent.Name,
		Message:    &message,
		DueDate:    &createdEvent.EventDate,
		CreatedBy:  user.UserID,
	}

	recipientIDs, err := h.service.notifications.CreateMemberNotifications(r.Context(), notification, inviteeIDs)
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"type", notification.Type,
			"error", err,
		)
	} else {
		for _, recipientID := range recipientIDs {
			if h.service.hub != nil {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushEventCreated, createdEvent.EventID)
				if err != nil {
					slog.Warn(
						"unable to send event created push",
						"request_id", requestlog.GetRequestID(r.Context()),
						"user_id", userID,
						"band_id", band.BandID,
						"event_id", createdEvent.EventID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.DeleteEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	eventID := r.URL.Query().Get("event-id")

	err = database.EventsTableDeleteEvent(r.Context(), eventID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to delete event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", band.BandID,
			"user_id", user.UserID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h *Handler) DeleteSeriesFuture(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.DeleteEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	eventID := r.FormValue("event-id")
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	err = database.EventsTableDeleteEventSeriesFuture(
		r.Context(),
		eventID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to delete current and future events in series",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", authCtx.CurrentBand.BandID,
			"user_id", authCtx.User.UserID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
		http.Error(w, "Unable to delete event series", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h *Handler) DeleteSeriesAll(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.DeleteEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	eventID := r.FormValue("event-id")
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	err = database.EventsTableDeleteEventSeriesAll(
		r.Context(),
		eventID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to delete all events in series",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", authCtx.CurrentBand.BandID,
			"user_id", authCtx.User.UserID,
			"path", r.URL.Path,
			"method", r.Method,
			"error", err,
		)
		http.Error(w, "Unable to delete event series", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/events", http.StatusSeeOther)
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	eventID := r.URL.Query().Get("event-id")
	returnTo := r.URL.Query().Get("return")

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, band.BandID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.Error(
			"unable to get event",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", band.BandID,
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
		GoogleCalendarURL: calendar.GoogleCalendarURL(event),
		Attendance:        attendance,
		CurrentAttendance: currentAttendance,
		ConfirmedCount:    confirmedCount,
		AttendanceCount:   len(attendance),
	}
	data.EventChecklists, err = database.EventChecklistsGet(eventID, band.BandID)
	if err == nil {
		data.Checklists, err = database.EventChecklistTemplatesGetBand(band.BandID)
	}
	if err == nil && event.SeriesID != "" {
		data.SeriesChecklistTemplates, err = database.EventSeriesChecklistTemplatesGet(band.BandID, event.SeriesID)
	}
	if err != nil {
		slog.Error(
			"unable to load event checklists",
			"event_id", eventID,
			"error", err,
		)
		http.Error(w, "Unable to load event checklists", http.StatusInternalServerError)
		return
	}

	if returnTo == "calendar" {
		data.BackURL = "/calendar"
	}

	templateName := "event.html"
	if event.EventType == models.EventTypeUnavailable {
		templateName = "unavailable.html"
	}
	err = h.tmpl.ExecuteTemplate(w, templateName, data)
	if err != nil {
		slog.Error("unable to render event page",
			"template", templateName,
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", eventID,
			"band_id", band.BandID,
			"error", err,
		)
		return
	}
}

func (h *Handler) EventAttendanceUpdate(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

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
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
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

		event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, band.BandID)
		if err != nil {
			slog.Error(
				"unable to load event details for all-confirmed notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"event_id", eventID,
				"error", err,
			)
		} else {
			notification.ParentName = event.Name
			notification.DueDate = &event.EventDate
		}

		recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notification)

		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notification.Type,
				"error", err,
			)
		} else {
			for _, recipientID := range recipientIDs {
				if h.service.hub != nil {
					h.service.hub.PublishNotification(band.BandID, recipientID)
				}
			}

			go func(userIDs []string) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()

				for _, userID := range userIDs {
					_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushEventAllConfirmed, eventID)
					if err != nil {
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

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	eventID := r.URL.Query().Get("event-id")
	returnTo := r.URL.Query().Get("return")

	data, err := h.service.EventEditPage(r.Context(), user.UserID, eventID, band)
	if err != nil {
		slog.Error(
			"unable to load edit event page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", fmt.Errorf("HandlerEventEdit - err: %w", err),
		)
		http.Error(w, "Unable to load edit event page", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.BackURL = returnTo
	data.User = user
	data.Band = band

	err = h.tmpl.ExecuteTemplate(w, "event-edit.html", data)
	if err != nil {
		slog.Error(
			"unable to execute event-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load event editing page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User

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

	band := authCtx.CurrentBand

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
		inviteeIDs, ok = readEventInvitees(w, r, band.BandID, user.UserID, "", false)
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
		imagePath, err := h.images.ServiceCreatePermEventImage(r.Context(), temporaryImageID, band.Slug)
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

	eventInput := UpdateEventInput{
		CreateEventInput: CreateEventInput{
			Name: strings.TrimSpace(r.FormValue("event-name")),

			ImageID:   event.ImageID,
			ImagePath: event.ImagePath,

			EventDate: strings.TrimSpace(r.FormValue("event-date")),
			EndDate:   strings.TrimSpace(r.FormValue("event-end-date")),
			StartTime: strings.TrimSpace(r.FormValue("event-start-time")),
			EndTime:   strings.TrimSpace(r.FormValue("event-end-time")),
			Timezone:  strings.TrimSpace(r.FormValue("event-timezone")),

			RemindAt: reminders.RemindAtInput{
				TimeOf:          r.PostForm.Get("reminder-time-of") == "true",
				FiveMinBefore:   r.PostForm.Get("reminder-five-min-before") == "true",
				ThirtyMinBefore: r.PostForm.Get("reminder-thirty-min-before") == "true",
				HourBefore:      r.PostForm.Get("reminder-hour-before") == "true",
				DayBefore:       r.PostForm.Get("reminder-day-before") == "true",
			},

			EventType: models.EventType(strings.TrimSpace(r.FormValue("event-type"))),
			Ages:      models.EventAges(strings.TrimSpace(r.FormValue("event-ages"))),

			Recurrence:      models.EventRecurrence(strings.TrimSpace(r.FormValue("event-recurrence"))),
			RecurrenceCount: strings.TrimSpace(r.FormValue("event-recurrence-count")),

			SetlistID:  strings.TrimSpace(r.FormValue("event-setlist")),
			TodoListID: strings.TrimSpace(r.FormValue("event-todo-list")),

			SetLocation:        strings.TrimSpace(r.FormValue("event-set-location")),
			LoadInTime:         strings.TrimSpace(r.FormValue("event-load-in-time")),
			LoadUpTime:         strings.TrimSpace(r.FormValue("event-load-up-time")),
			LoadUpDate:         strings.TrimSpace(r.FormValue("event-load-up-date")),
			DoorTime:           strings.TrimSpace(r.FormValue("event-door-time")),
			LoadOutTime:        strings.TrimSpace(r.FormValue("event-load-out-time")),
			LoadOutDate:        strings.TrimSpace(r.FormValue("event-load-out-date")),
			CallTime:           strings.TrimSpace(r.FormValue("event-call-time")),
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

	previousStatus := event.EventStatus
	updatedEvent, err := h.service.EventsUpdateEvent(r.Context(), eventInput, event, band, user.UserID)
	if err != nil {
		if newImageID != "" {
			cleanupErr := h.images.ServiceDeleteEventImageVersions(r.Context(), newImageID, band.Slug)
			if cleanupErr != nil {
				slog.Warn(
					"unable to clean up new event image after event update failure",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", newImageID,
					"error", cleanupErr,
				)
			}
		}

		if errors.Is(err, database.ErrEventChecklistForbidden) {
			http.Error(w, database.ErrEventChecklistForbidden.Error(), http.StatusForbidden)
			return
		}
		if errors.Is(err, database.ErrInvalidEventChecklist) {
			http.Error(w, "A selected band template is no longer available", http.StatusBadRequest)
			return
		}
		var validationErr *EventValidationError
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
			err = h.images.ServiceDeleteEventImageVersions(r.Context(), oldImageID, band.Slug)
			if err != nil {
				slog.Warn(
					"unable to delete old event image",
					"request_id", requestlog.GetRequestID(r.Context()),
					"image_id", oldImageID,
					"error", err,
				)
			}
		}
	}

	notificationType := models.NotificationEventUpdated
	notificationBody := models.NotifBodyEventUpdated
	pushType := models.PushEventUpdated
	if previousStatus != models.EventStatusCancelled && event.EventStatus == models.EventStatusCancelled {
		notificationType = models.NotificationEventCancelled
		notificationBody = models.NotifBodyEventCancelled
		pushType = models.PushEventCancelled
	}

	notification := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       notificationType,
		ItemID:     updatedEvent.EventID,
		Body:       notificationBody,
		ParentName: event.Name,
		DueDate:    &updatedEvent.EventDate,
		CreatedBy:  user.UserID,
	}

	var recipientIDs []string
	if editAttendance {
		recipientIDs, err = h.service.notifications.CreateMemberNotifications(r.Context(), notification, inviteeIDs)
	} else {
		recipientIDs, err = h.service.notifications.CreateBandNotification(r.Context(), notification)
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
			if h.service.hub != nil {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string, pushType models.PushNotifType) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, pushType, eventID)
				if err != nil {
					slog.Warn(
						"unable to send event push",
						"user_id", userID,
						"type", pushType,
						"error", err,
					)
				}
			}
		}(recipientIDs, pushType)
	}

	params := url.Values{"event-id": {eventID}}

	switch returnTo := r.PostFormValue("return"); returnTo {
	case "/events", "/calendar", "/home", "/":
		params.Set("return", returnTo)
	}

	http.Redirect(w, r, "/event?"+params.Encode(), http.StatusSeeOther)
}

func (h *Handler) EventTempArt(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.CreateEvents && !authCtx.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		slog.Warn("unable to parse event image form",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}

	defer r.MultipartForm.RemoveAll()

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("image-path")
	if err != nil {
		if err != http.ErrMissingFile {
			slog.Warn("unable to read event image file",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", band.BandID,
				"error", err,
			)
			http.Error(w, "Unable to read image", http.StatusBadRequest)
			return
		}

		slog.Debug("no event image uploaded",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
		)
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.images.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "event")
		if err != nil {
			slog.Error(
				"unable to save temp image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"image_id", imageID,
				"band_id", band.BandID,
				"path", r.URL.Path,
				"error", err,
			)
			images.WriteUploadError(w, err)
			return
		}
	}

	data := models.ArtworkPreviewData{
		ArtworkID:  imageID,
		PreviewURL: previewURL,
	}

	err = h.tmpl.ExecuteTemplate(w, "event_image_preview", data)
	if err != nil {
		slog.Error(
			"unable to execute event_image_preview",
			"request_id", requestlog.GetRequestID(r.Context()),
			"image_id", imageID,
			"band_id", band.BandID,
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) EventTempArtDelete(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.CreateEvents && !authCtx.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	temporaryImageID := r.FormValue("artwork-id")
	if temporaryImageID != "" {
		err = h.images.ServiceDeleteTempImage(r.Context(), temporaryImageID, band.Slug)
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

	err = h.tmpl.ExecuteTemplate(w, "event_image_reset", data)
	if err != nil {
		slog.Error("unable to render event_image_reset",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) EmailShare(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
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
		authCtx.CurrentBand.BandID,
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

	band, err := database.BandsTableGetBandByBandID(authCtx.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load band for event email options",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	members, err := database.BandMembersGetMemberNameAndID(
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error("unable to load band members for event email options",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", event.EventID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get band members", http.StatusInternalServerError)
		return
	}

	data := models.EventEmailShareData{
		CSRFToken: csrf.Token(r),
		User:      authCtx.User,
		Band:      band,
		Members:   members,
		Event:     event,
	}

	if err := h.tmpl.ExecuteTemplate(w, "event_share_email_options", data); err != nil {
		slog.Error("unable to render event_share_email_options",
			"request_id", requestlog.GetRequestID(r.Context()),
			"event_id", event.EventID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load email options", http.StatusInternalServerError)
	}
}

func (h *Handler) Email(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	user := authCtx.User
	band := authCtx.CurrentBand

	members, err := database.BandMembersGetMembersByBandID(band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	bandDB, err := database.BandsTableGetBandByBandID(band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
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
		return
	}

	var setlist *models.Setlist
	if event.SetlistID != "" {
		eventSetlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
			r.Context(),
			event.SetlistID,
			bandDB.BandID,
			user.UserID,
		)
		if err != nil {
			slog.Error(
				"unable to load event setlist",
				"request_id", requestlog.GetRequestID(r.Context()),
				"event_id", event.EventID,
				"setlist_id", event.SetlistID,
				"error", err,
			)
			http.Error(w, "Unable to load event setlist", http.StatusInternalServerError)
			return
		}
		setlist = &eventSetlist
	}

	var emails []string
	emailSet := make(map[string]struct{})
	addEmail := func(email string) {
		email = strings.TrimSpace(email)
		if email == "" {
			return
		}
		key := strings.ToLower(email)
		if _, exists := emailSet[key]; exists {
			return
		}
		emailSet[key] = struct{}{}
		emails = append(emails, email)
	}

	if r.FormValue("band-id") == bandDB.BandID {
		addEmail(bandDB.EmailAddress)
	}

	for i, _ := range members {
		label := fmt.Sprintf("user-id-%d", i)
		userID := r.FormValue(label)

		for _, m := range members {
			if userID == m.UserID {
				if database.UserNotificationsAllow(r.Context(), m.UserID, "email") {
					addEmail(m.Email)
				}
			}
		}
	}

	if len(emails) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	checklists, err := database.EventChecklistsGet(event.EventID, bandDB.BandID)
	if err != nil {
		slog.Error(
			"unable to load event email checklists",
			"event_id", event.EventID,
			"error", err,
		)
		http.Error(w, "Unable to load event checklists", http.StatusInternalServerError)
		return
	}
	data := models.EventEmailData{
		Checklists: checklists,
		User:       user,
		Band:       bandDB,
		Emails:     emails,
		Event:      event,
		Setlist:    setlist,
	}

	if err := clients.SendEventEmail(data); err != nil {
		slog.Error(
			"unable to send event email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to send event email", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
