package calendar

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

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

	data, err := h.service.loadCalendarPage(r.Context(), authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = authCtx.User
	data.Band = authCtx.CurrentBand

	var response bytes.Buffer
	err = h.tmpl.ExecuteTemplate(&response, "calendar.html", data)
	if err != nil {
		slog.Error(
			"unable to render calendar.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.ID,
			"error", err,
		)
		http.Error(w, "Unable to load calendar", http.StatusInternalServerError)
		return
	}

	if _, err := response.WriteTo(w); err != nil {
		slog.Error(
			"unable to write calendar response",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.ID,
			"error", err,
		)
	}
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

	calendarEvents, err := h.service.loadCalendarEvents(r.Context(), authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load calendar events",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		message := "Unable to load calendar events"
		switch {
		case errors.Is(err, errLoadCalendarTasks):
			message = "Unable to load calendar tasks"
		case errors.Is(err, errLoadCalendarTodoLists):
			message = "Unable to load calendar todo lists"
		}
		http.Error(w, message, http.StatusInternalServerError)
		return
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

	filters := CalendarFeedFilters{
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

	token, err := tokens.GenerateSessionToken()
	if err != nil {
		slog.Error(
			"unable to generate session token",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to create google calendar feed", http.StatusInternalServerError)
		return
	}

	tokenHash := tokens.HashSessionToken(token)

	calendarFeedID := uuid.New().String()

	err = h.service.store.CalendarFeedsTableCreateFeed(r.Context(), calendarFeedID, band.BandID, user.UserID, tokenHash, filters)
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

	feed, err := h.service.store.CalendarFeedsTableGetByTokenHash(ctx, tokens.HashSessionToken(token))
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
		events, err = h.service.store.CalendarFeedsTableGetEvents(ctx, feed)
		if err != nil {
			calendarFeedError(w, r, err)
			return
		}
	}
	var tasks []models.ToDoItem
	if feed.IncludeTasks {
		tasks, err = h.service.store.CalendarFeedsTableGetTasks(ctx, feed)
		if err != nil {
			calendarFeedError(w, r, err)
			return
		}
	}

	calendar, err := buildFeed(feed, events, tasks)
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
