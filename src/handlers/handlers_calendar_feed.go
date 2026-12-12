package handlers

import (
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Google authenticates with the URL token, not a Bandplan login session.
func (h Handler) HandleCalendarFeed(w http.ResponseWriter, r *http.Request) {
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
		slog.Error("unable to write calendar feed",
			"request_id", requestlog.GetRequestID(r.Context()), "error", err)
	}
}

func calendarFeedError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("unable to serve calendar feed",
		"request_id", requestlog.GetRequestID(r.Context()), "error", err)
	http.Error(w, "Unable to load calendar feed", http.StatusInternalServerError)
}
