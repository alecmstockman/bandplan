package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) BreakPage(w http.ResponseWriter, r *http.Request) {

	breakID := r.URL.Query().Get("break-id")
	setlistID := r.URL.Query().Get("setlist-id")

	backURL := "/songs"
	if setlistID != "" {
		backURL = "/setlist?setlist-id=" + url.QueryEscape(setlistID) + "&from=setlist&setlist-id=" + url.QueryEscape(setlistID)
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

	breakItem, err := h.service.store.BreaksTableGetBreakByID(r.Context(), breakID, band.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Could not get break", http.StatusInternalServerError)
		return
	}

	data := models.BreakPageData{
		SetlistID: setlistID,
		BackURL:   backURL,
		User:      user,
		Band:      band,
		Break:     breakItem,
	}

	err = h.tmpl.ExecuteTemplate(w, "break.html", data)
	if err != nil {
		slog.Error("unable to execute break.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		return
	}
}

func (h *Handler) BreakNotes(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	breakID := strings.TrimSpace(r.URL.Query().Get("break-id"))
	if breakID == "" {
		http.Error(w, "Missing break ID", http.StatusBadRequest)
		return
	}

	breakItem, err := h.service.store.BreaksTableGetBreakByID(r.Context(), breakID, authCtx.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load break notes",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		http.Error(w, "Unable to load break notes", http.StatusInternalServerError)
		return
	}

	setlistID := strings.TrimSpace(r.URL.Query().Get("setlist-id"))
	params := url.Values{"break-id": {breakID}}
	if setlistID != "" {
		params.Set("from", "setlist")
		params.Set("setlist-id", setlistID)
	}
	data := models.BreakPageData{
		SetlistID: setlistID,
		BackURL:   "/break?" + params.Encode(),
		User:      authCtx.User,
		Band:      authCtx.CurrentBand,
		Break:     breakItem,
	}
	if err := h.tmpl.ExecuteTemplate(w, "break-notes.html", data); err != nil {
		slog.Error("unable to render break notes",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		http.Error(w, "Unable to load break notes", http.StatusInternalServerError)
	}
}

func (h *Handler) BreakCreate(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		w.Header().Set("HX-Redirect", "/")
		http.Redirect(w, r, "/", http.StatusSeeOther)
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

	err = h.tmpl.ExecuteTemplate(w, "break-create.html", data)
	if err != nil {
		slog.Error("unable to execute break-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Redirect(w, r, "/setlists", http.StatusSeeOther)
	}

}

func (h *Handler) BreakSave(w http.ResponseWriter, r *http.Request) {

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

	title := strings.TrimSpace(r.FormValue("break-title"))
	if title == "" {
		slog.Warn("break title is empty",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
		)
		http.Redirect(w, r, "/break/create", http.StatusSeeOther)
		return
	}
	titleSlug := helpers.MakeSlug(title)

	minutes, err := strconv.Atoi(r.FormValue("minutes"))
	if err != nil {
		slog.Warn("invalid break minutes",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}

	seconds, err := strconv.Atoi(r.FormValue("seconds"))
	if err != nil {
		slog.Warn("invalid break seconds",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
	breakLength := minutes*60 + seconds

	linkOne := strings.TrimSpace(r.FormValue("link-one"))
	linkTwo := strings.TrimSpace(r.FormValue("link-two"))
	notes := r.FormValue("notes")

	breakItem := models.Break{
		BandID:        band.BandID,
		Title:         title,
		Slug:          titleSlug,
		Notes:         notes,
		LengthSeconds: breakLength,
		LinkOne:       linkOne,
		LinkTwo:       linkTwo,
		CreatedBy:     user.UserID,
		UpdatedBy:     user.UserID,
	}

	newBreak, err := h.service.store.BreaksTableCreateBreak(r.Context(), breakItem)
	if err != nil {
		slog.Error("unable to create break",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to save break to database", http.StatusInternalServerError)
		return
	}

	itemType := models.SetlistItemBreak

	_, err = h.service.store.SetlistItemsTableSaveItem(
		r.Context(),
		itemType,
		newBreak.BreakID,
		band.BandID,
		user.UserID,
		setlistID,
	)
	if err != nil {
		slog.Error("unable to attach break to setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", newBreak.BreakID,
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to save break to setlist", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	slog.Debug("redirecting after break creation",
		"request_id", requestlog.GetRequestID(r.Context()),
		"break_id", newBreak.BreakID,
		"setlist_id", setlistID,
	)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) BreakEdit(w http.ResponseWriter, r *http.Request) {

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

	breakID := strings.TrimSpace(r.URL.Query().Get("break-id"))
	if breakID == "" {
		http.Error(w, "Missing break ID", http.StatusBadRequest)
		return
	}
	setlistID := strings.TrimSpace(r.URL.Query().Get("setlist-id"))
	if breakID == "" {
		http.Error(w, "Missing setlist ID", http.StatusBadRequest)
		return
	}

	breakItem, err := h.service.store.BreaksTableGetBreakByID(r.Context(), breakID, authCtx.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load break for editing",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get break", http.StatusInternalServerError)
		return
	}

	data := models.BreakPageData{
		CSRFToken: csrf.Token(r),
		SetlistID: setlistID,
		BackURL:   "/break?break-id=" + url.QueryEscape(breakID) + "&from=setlist&setlist-id=" + url.QueryEscape(setlistID),
		User:      authCtx.User,
		Band:      authCtx.CurrentBand,
		Break:     breakItem,
	}

	if err := h.tmpl.ExecuteTemplate(w, "break-edit.html", data); err != nil {
		slog.Error("unable to execute break-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		http.Error(w, "Unable to load break editor", http.StatusInternalServerError)
	}
}

func (h *Handler) BreakUpdate(w http.ResponseWriter, r *http.Request) {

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

	breakID := strings.TrimSpace(r.FormValue("break-id"))
	if breakID == "" {
		http.Error(w, "Missing break ID", http.StatusBadRequest)
		return
	}

	existingBreak, err := h.service.store.BreaksTableGetBreakByID(r.Context(), breakID, authCtx.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load break for update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get break", http.StatusInternalServerError)
		return
	}

	title := strings.TrimSpace(r.FormValue("break-title"))
	if title == "" {
		redirectURL := "/break/edit?break-id=" + url.QueryEscape(breakID)
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}
	if len(title) > 300 {
		http.Error(w, "Break title is too long", http.StatusBadRequest)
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

	slug := existingBreak.Slug
	if title != existingBreak.Title {
		slug = helpers.MakeSlug(title)
	}

	breakItem := models.Break{
		BreakID:       breakID,
		BandID:        authCtx.CurrentBand.BandID,
		Title:         title,
		Slug:          slug,
		LengthSeconds: minutes*60 + seconds,
		LinkOne:       strings.TrimSpace(r.FormValue("link-one")),
		LinkTwo:       strings.TrimSpace(r.FormValue("link-two")),
		Notes:         r.FormValue("notes"),
		UpdatedBy:     authCtx.User.UserID,
	}

	updated, err := h.service.store.BreaksTableUpdateBreak(r.Context(), breakItem)
	if err != nil {
		slog.Error("unable to update break",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to update break", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}

	redirectURL := "/break?break-id=" + url.QueryEscape(breakID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) RemoveBreak(w http.ResponseWriter, r *http.Request) {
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

	setlistID := strings.TrimSpace(r.FormValue("setlist-id"))
	setlistItemID := strings.TrimSpace(r.FormValue("setlist-item-id"))
	if setlistID == "" || setlistItemID == "" {
		http.Error(w, "Invalid setlist break", http.StatusBadRequest)
		return
	}

	err = h.service.store.SetlistItemsTableDeleteBreak(
		r.Context(),
		setlistItemID,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to delete break from setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"setlist_item_id", setlistItemID,
			"error", err,
		)
		http.Error(w, "Unable to delete break from setlist", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/setlist?setlist-id="+url.QueryEscape(setlistID))
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) BreakDelete(w http.ResponseWriter, r *http.Request) {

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

	band := authCtx.CurrentBand

	setlistID := r.FormValue("setlist-id")
	breakID := r.FormValue("break-id")

	if setlistID == "" || breakID == "" {
		slog.Warn("missing setlist or break ID",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"break_id", breakID,
		)
		return
	}

	err = h.service.store.BreaksTableDeleteBreak(r.Context(), breakID, band.BandID)
	if err != nil {
		slog.Error("unable to delete break",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to delete break from breaks table", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + url.QueryEscape(setlistID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	return
}
