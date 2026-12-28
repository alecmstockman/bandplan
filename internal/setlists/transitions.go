package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) TransitionPage(w http.ResponseWriter, r *http.Request) {

	transitionID := r.URL.Query().Get("transition-id")
	setlistID := r.URL.Query().Get("setlist-id")

	backURL := "/songs"
	if setlistID != "" {
		backURL = "/setlist?setlist-id=" + url.QueryEscape(setlistID)
	}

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

	transition, err := h.service.store.TransitionsTableGetTransitionByID(r.Context(), transitionID, band.BandID, user.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Could not get transition", http.StatusInternalServerError)
		return
	}

	data := models.TransitionPageData{
		SetlistID:  setlistID,
		BackURL:    backURL,
		User:       user,
		Band:       band,
		Transition: transition,
	}

	err = h.tmpl.ExecuteTemplate(w, "transition.html", data)
	if err != nil {
		slog.Error("unable to execute transition.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"error", err,
		)
		return
	}

	return
}

func (h *Handler) TransitionLyrics(w http.ResponseWriter, r *http.Request) {
	h.handlerTransitionTextPage(w, r, "Lyrics")
}

func (h *Handler) TransitionNotes(w http.ResponseWriter, r *http.Request) {
	h.handlerTransitionTextPage(w, r, "Notes")
}

func (h *Handler) handlerTransitionTextPage(w http.ResponseWriter, r *http.Request, label string) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	transitionID := strings.TrimSpace(r.URL.Query().Get("transition-id"))
	if transitionID == "" {
		http.Error(w, "Missing transition ID", http.StatusBadRequest)
		return
	}

	transition, err := h.service.store.TransitionsTableGetTransitionByID(r.Context(), transitionID, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load transition text",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"error", err,
		)
		http.Error(w, "Unable to load transition", http.StatusInternalServerError)
		return
	}

	setlistID := strings.TrimSpace(r.URL.Query().Get("setlist-id"))
	params := url.Values{"transition-id": {transitionID}}
	if setlistID != "" {
		params.Set("setlist-id", setlistID)
	}
	data := struct {
		models.TransitionPageData
		Label string
	}{
		TransitionPageData: models.TransitionPageData{
			SetlistID:  setlistID,
			BackURL:    "/transition?" + params.Encode(),
			User:       authCtx.User,
			Band:       authCtx.CurrentBand,
			Transition: transition,
		},
		Label: label,
	}
	if err := h.tmpl.ExecuteTemplate(w, "transition-text.html", data); err != nil {
		slog.Error("unable to render transition text",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"error", err,
		)
		http.Error(w, "Unable to load transition text", http.StatusInternalServerError)
	}
}

func (h *Handler) TransitionCreate(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	setlistID := r.URL.Query().Get("setlist-id")

	data := models.TransitionCreateData{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		SetlistID: setlistID,
	}

	err = h.tmpl.ExecuteTemplate(w, "transition-create.html", data)
	if err != nil {
		slog.Error("unable to execute transition-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Redirect(w, r, "/setlists", http.StatusSeeOther)
	}
}

func (h *Handler) TransitionSave(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	setlistID := r.FormValue("setlist_id")

	title := strings.TrimSpace(r.FormValue("transition-title"))
	if title == "" {
		slog.Warn("transition title is empty",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
		)
		http.Redirect(w, r, "/transition/create", http.StatusSeeOther)
		return
	}

	titleSlug := helpers.MakeSlug(title)

	minutes, err := strconv.Atoi(r.FormValue("minutes"))
	if err != nil {
		slog.Warn("invalid transition minutes",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}

	seconds, err := strconv.Atoi(r.FormValue("seconds"))
	if err != nil {
		slog.Warn("invalid transition seconds",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
	songLength := minutes*60 + seconds

	bpm, err := strconv.Atoi(r.FormValue("bpm"))
	if err != nil {
		bpm = 0
	}

	timeSignature := strings.TrimSpace(r.FormValue("time-signature"))
	key := strings.TrimSpace(r.FormValue("key"))
	tuning := strings.TrimSpace(r.FormValue("tuning"))
	capo := strings.TrimSpace(r.FormValue("capo"))

	explicitEntry := r.FormValue("explicit")

	var explicit bool

	if explicitEntry == "on" {
		explicit = true
	} else {
		explicit = false
	}

	link := strings.TrimSpace(r.FormValue("link-one"))
	lyrics := r.FormValue("lyrics")
	notes := r.FormValue("notes")

	transition := models.Transition{
		BandID: band.BandID,
		Title:  title,
		Slug:   titleSlug,

		LengthSeconds: songLength,
		BPM:           bpm,
		TimeSignature: timeSignature,
		Key:           key,

		Tuning:   tuning,
		Capo:     capo,
		Explicit: explicit,

		LinkOne: link,
		Lyrics:  lyrics,
		Notes:   notes,

		CreatedBy: user.UserID,
		UpdatedBy: user.UserID,
	}

	_, err = h.service.store.TransitionsTableCreateAndAttachTransition(
		r.Context(),
		transition,
		setlistID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error("unable to create transition and attach it to setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to save transition", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	return
}

func (h *Handler) TransitionDelete(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	setlistID := r.FormValue("setlist-id")
	transitionID := r.FormValue("transition-id")

	position, err := strconv.Atoi(r.FormValue("position"))
	if err != nil {
		slog.Warn("invalid transition position",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	if setlistID == "" || transitionID == "" {
		slog.Warn("missing setlist or transition ID",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"transition_id", transitionID,
		)
		return
	}

	err = h.service.store.SetlistItemsTableDeleteTransition(
		r.Context(),
		transitionID,
		position,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error("unable to remove transition from setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"setlist_id", setlistID,
			"band_id", authCtx.CurrentBand.BandID,
			"position", position,
			"error", err,
		)
		http.Error(w, "Unable to delete transition to setlist", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + url.QueryEscape(setlistID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	return
}

func (h *Handler) TransitionEdit(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	transitionID := strings.TrimSpace(r.URL.Query().Get("transition-id"))
	if transitionID == "" {
		http.Error(w, "Missing transition ID", http.StatusBadRequest)
		return
	}

	setlistID := strings.TrimSpace(r.URL.Query().Get("setlist-id"))
	if setlistID == "" {
		http.Error(w, "Missing setlist ID", http.StatusBadRequest)
		return
	}

	transition, err := h.service.store.TransitionsTableGetTransitionByID(r.Context(), transitionID, band.BandID, user.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load transition for editing",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Could not get transition", http.StatusInternalServerError)
		return
	}

	backURL := fmt.Sprintf("/transition?transition-id=%s&from=setlist&setlist-id=%s", transitionID, setlistID)

	data := models.TransitionPageData{
		CSRFToken:  csrf.Token(r),
		BackURL:    backURL,
		User:       user,
		Band:       band,
		Transition: transition,
	}

	err = h.tmpl.ExecuteTemplate(w, "transition-edit.html", data)
	if err != nil {
		slog.Error("unable to execute transition-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"error", err,
		)
		http.Error(w, "Unable to load transition editor", http.StatusInternalServerError)
	}
}

func (h *Handler) TransitionUpdate(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	transitionID := strings.TrimSpace(r.FormValue("transition-id"))
	if transitionID == "" {
		http.Error(w, "Missing transition ID", http.StatusBadRequest)
		return
	}

	existingTransition, err := h.service.store.TransitionsTableGetTransitionByID(
		r.Context(),
		transitionID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load transition for update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get transition", http.StatusInternalServerError)
		return
	}

	title := strings.TrimSpace(r.FormValue("transition-title"))
	if title == "" {
		redirectURL := "/transition/edit?transition-id=" + url.QueryEscape(transitionID)
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}
	if len(title) > 300 {
		http.Error(w, "Transition title is too long", http.StatusBadRequest)
		return
	}

	minutes, err := strconv.Atoi(r.FormValue("minutes"))
	if err != nil || minutes < 0 || minutes > 99 {
		http.Error(w, "Invalid minutes", http.StatusBadRequest)
		return
	}

	seconds, err := strconv.Atoi(r.FormValue("seconds"))
	if err != nil || seconds < 0 || seconds > 59 {
		http.Error(w, "Invalid seconds", http.StatusBadRequest)
		return
	}

	bpm := 0
	bpmEntry := strings.TrimSpace(r.FormValue("bpm"))
	if bpmEntry != "" {
		bpm, err = strconv.Atoi(bpmEntry)
		if err != nil || bpm < 0 || bpm > 500 {
			http.Error(w, "Invalid BPM", http.StatusBadRequest)
			return
		}
	}

	slug := existingTransition.Slug
	if title != existingTransition.Title {
		slug = helpers.MakeSlug(title)
	}

	transition := models.Transition{
		TransitionID: transitionID,
		BandID:       authCtx.CurrentBand.BandID,
		Title:        title,
		Slug:         slug,

		LengthSeconds: minutes*60 + seconds,
		BPM:           bpm,
		TimeSignature: strings.TrimSpace(r.FormValue("time-signature")),
		Key:           strings.TrimSpace(r.FormValue("key")),
		Tuning:        strings.TrimSpace(r.FormValue("tuning")),
		Capo:          strings.TrimSpace(r.FormValue("capo")),
		Explicit:      r.FormValue("explicit") == "on",

		LinkOne:   strings.TrimSpace(r.FormValue("link-one")),
		Lyrics:    r.FormValue("lyrics"),
		Notes:     r.FormValue("notes"),
		UpdatedBy: authCtx.User.UserID,
	}

	updated, err := h.service.store.TransitionsTableUpdateTransition(
		r.Context(),
		transition,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error("unable to update transition",
			"request_id", requestlog.GetRequestID(r.Context()),
			"transition_id", transitionID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to update transition", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}

	redirectURL := "/transition?transition-id=" + url.QueryEscape(transitionID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) RemoveTransition(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	setlistID := r.FormValue("setlist-id")
	transitionID := r.FormValue("transition-id")

	position, err := strconv.Atoi(r.FormValue("position"))
	if err != nil {
		slog.Warn("invalid transition position", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "transition_id", transitionID, "error", err)
		return
	}

	if setlistID == "" || transitionID == "" {
		slog.Warn("missing setlist or transition ID", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "transition_id", transitionID)
		return
	}

	err = h.service.store.SetlistItemsTableDeleteTransition(
		r.Context(),
		transitionID,
		position,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to remove transition from setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"transition_id", transitionID,
			"error", err,
		)
		http.Error(w, "Unable to delete transition from setlist", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	w.Header().Set("HX-Redirect", redirectURL)
	w.WriteHeader(http.StatusOK)
	return
}
