package calendar

import (
	"bandplan/internal/auth"
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl    *template.Template
	service *Service
}

func NewHandler(tmpl *template.Template, service *Service) *Handler {
	return &Handler{tmpl: tmpl, service: service}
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

	data := models.MenuPageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "calendar.html", data)
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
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

	backURL := "/calendar"
	if r.URL.Query().Get("return") == "/events" {
		backURL = "/events"
	}

	data := struct {
		models.MenuPageData
		BackURL string
	}{
		MenuPageData: models.MenuPageData{
			CSRFToken: csrf.Token(r),
			User:      authCtx.User,
			Band:      authCtx.CurrentBand,
		},
		BackURL: backURL,
	}

	w.Header().Set("Cache-Control", "no-store")
	if err := h.tmpl.ExecuteTemplate(w, "calendar-subscribe.html", data); err != nil {
		slog.Error(
			"unable to render calendar subscription page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load calendar subscription page", http.StatusInternalServerError)
	}
}

func (h *Handler) Events(w http.ResponseWriter, r *http.Request) {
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

	events, err := database.EventsTableGetAllCalendarEventsByBandIDAndUserID(band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load calendar events",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load calendar events", http.StatusInternalServerError)
		return
	}

	tasks, err := database.TodoItemsTableGetItemsByDueDate(user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load calendar tasks",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load calendar tasks", http.StatusInternalServerError)
		return
	}

	calendarEvents := make([]models.CalendarEvent, 0, len(events)+len(tasks))

	for _, event := range events {
		ce := models.CalendarEvent{
			ID:    event.EventID,
			Title: event.Name,
		}

		location, err := time.LoadLocation(event.Timezone)
		if err != nil {
			location = time.UTC
		}

		if event.StartTime != nil {
			ce.Start = event.StartTime.Format(time.RFC3339)
		} else if event.EndTime != nil {
			startOfDay, _ := time.ParseInLocation("2006-01-02", event.EventDate.Format("2006-01-02"), location)
			ce.Start = startOfDay.Format(time.RFC3339)
		} else {
			ce.Start = event.EventDate.Format("2006-01-02")
			ce.AllDay = true
		}

		if event.EndTime != nil {
			ce.End = event.EndTime.Format(time.RFC3339)
		} else if event.EndDate != nil {
			exclusiveEnd := event.EndDate.AddDate(0, 0, 1)
			if ce.AllDay {
				ce.End = exclusiveEnd.Format("2006-01-02")
			} else {
				endOfRange, _ := time.ParseInLocation("2006-01-02", exclusiveEnd.Format("2006-01-02"), location)
				ce.End = endOfRange.Format(time.RFC3339)
			}
		}

		switch event.EventType {
		case models.EventTypeShow, models.EventTypeGig, models.EventTypeFestival:
			ce.BackgroundColor = "#166534"
		case models.EventTypeRehearsal, models.EventTypePractice:
			ce.BackgroundColor = "#0F766E"
		case models.EventTypeUnavailable:
			ce.BackgroundColor = "#B91C1C"
		case models.EventTypeOther:
			ce.BackgroundColor = "#854D0E"
		case models.EventTypeWriting:
			ce.BackgroundColor = "#6D28D9"
		case models.EventTypeRecording:
			ce.BackgroundColor = "#C2410C"
		case models.EventTypePhotos, models.EventTypeMeeting, models.EventTypePress:
			ce.BackgroundColor = "#A21CAF"
		default:
			ce.BackgroundColor = "#475569"
		}
		ce.BorderColor = ce.BackgroundColor
		ce.TextColor = "#fcfcfc"

		ce.URL = fmt.Sprintf(
			"/event?event-id=%s&return=calendar",
			event.EventID,
		)
		ce.ExtendedProps = models.CalendarExtendedProps{
			MultidayPriority: "1",
			EventType:        event.EventType,
			EventStatus:      event.EventStatus,
		}

		calendarEvents = append(calendarEvents, ce)

	}

	for _, task := range tasks {
		calendarEvents = append(calendarEvents, calendarEventFromTodoItem(task))
	}

	query := r.URL.Query()
	// FullCalendar may include a time and offset. Holidays follow the calendar's civil dates.
	start, startErr := time.Parse(time.DateOnly, datePart(query.Get("start")))
	end, endErr := time.Parse(time.DateOnly, datePart(query.Get("end")))
	if startErr == nil && endErr == nil && end.After(start) && !end.After(start.AddDate(1, 0, 0)) {
		calendarEvents = append(calendarEvents, calendarHolidays(start, end)...)
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(calendarEvents); err != nil {
		slog.Error(
			"unable to encode calendar events",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func (h *Handler) Feeds(w http.ResponseWriter, r *http.Request) {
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

	filters := models.CalendarFeedFilters{
		IncludeShows:      true,
		IncludeRehearsals: true,
		IncludeOther:      true,
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&filters); err != nil {
		http.Error(w, "Invalid calendar subscription filters", http.StatusBadRequest)
		return
	}
	if !filters.IncludeShows && !filters.IncludeRehearsals && !filters.IncludeOther && !filters.IncludeTasks {
		http.Error(w, "Choose at least one calendar category", http.StatusBadRequest)
		return
	}

	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/")
	appURL, err := url.Parse(baseURL)
	if err != nil || appURL.Host == "" || (appURL.Scheme != "https" && appURL.Scheme != "http") || appURL.RawQuery != "" || appURL.Fragment != "" {
		http.Error(w, "Calendar subscription URL is not configured", http.StatusInternalServerError)
		return
	}

	token, err := helpers.GenerateSessionToken()
	if err != nil {
		slog.Error(
			"unable to generate session token",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to create google calendar feed", http.StatusInternalServerError)
		return
	}

	tokenHash := helpers.HashSessionToken(token)

	calendarFeedID := uuid.New().String()

	err = database.CalendarFeedsTableCreateFeed(r.Context(), calendarFeedID, user.UserID, band.BandID, tokenHash, filters)
	if err != nil {
		slog.Error(
			"unable to create google calendar feed",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to create calendar subscription", http.StatusInternalServerError)
		return
	}

	feedURL := baseURL + "/calendar/feed/" + token + ".ics"

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(map[string]string{"url": feedURL}); err != nil {
		slog.Error(
			"unable to encode calendar feed response",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func (h *Handler) Feed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")

	token, hasExtension := strings.CutSuffix(r.PathValue("token"), ".ics")
	if !hasExtension || len(token) != 64 {
		http.NotFound(w, r)
		return
	}
	if _, err := hex.DecodeString(token); err != nil {
		http.NotFound(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	feed, err := database.CalendarFeedsTableGetByTokenHash(ctx, helpers.HashSessionToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		calendarFeedError(w, r, err)
		return
	}

	var events []models.Event
	if feed.IncludeShows || feed.IncludeRehearsals || feed.IncludeOther {
		events, err = database.CalendarFeedsTableGetEvents(ctx, feed)
		if err != nil {
			calendarFeedError(w, r, err)
			return
		}
	}
	var tasks []models.ToDoItem
	if feed.IncludeTasks {
		tasks, err = database.CalendarFeedsTableGetTasks(ctx, feed)
		if err != nil {
			calendarFeedError(w, r, err)
			return
		}
	}

	calendar, err := helpers.BuildCalendarFeed(feed, events, tasks)
	if err != nil {
		calendarFeedError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="bandplan.ics"`)
	if _, err := w.Write(calendar); err != nil {
		slog.Error(
			"unable to write calendar feed",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func calendarFeedError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error(
		"unable to serve calendar feed",
		"request_id", requestlog.GetRequestID(r.Context()),
		"error", err,
	)
	http.Error(w, "Unable to load calendar feed", http.StatusInternalServerError)
}
