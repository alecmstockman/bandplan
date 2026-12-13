package handlers

import (
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gorilla/csrf"
)

func (h Handler) HandlerBreakPage(w http.ResponseWriter, r *http.Request) {

	breakID := r.URL.Query().Get("break-id")
	setlistID := r.URL.Query().Get("setlist-id")

	backURL := "/songs"
	if setlistID != "" {
		backURL = "/setlist?setlist-id=" + url.QueryEscape(setlistID) + "&from=setlist&setlist-id=" + url.QueryEscape(setlistID)
	}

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

	breakItem, err := database.BreaksTableGetBreakByID(breakID, band.BandID)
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

	err = h.Tmpl.ExecuteTemplate(w, "break.html", data)
	if err != nil {
		slog.Error("unable to execute break.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		return
	}
}

func (h Handler) HandlerBreakNotes(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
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

	breakItem, err := database.BreaksTableGetBreakByID(breakID, auth.CurrentBand.BandID)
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
		User:      auth.User,
		Band:      auth.CurrentBand,
		Break:     breakItem,
	}
	if err := h.Tmpl.ExecuteTemplate(w, "break-notes.html", data); err != nil {
		slog.Error("unable to render break notes",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		http.Error(w, "Unable to load break notes", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBreakCreatePage(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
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

	if !auth.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := auth.User
	band := auth.CurrentBand
	setlistID := r.URL.Query().Get("setlist-id")

	data := models.TransitionCreateData{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		SetlistID: setlistID,
	}

	err = h.Tmpl.ExecuteTemplate(w, "break-create.html", data)
	if err != nil {
		slog.Error("unable to execute break-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Redirect(w, r, "/setlists", http.StatusSeeOther)
	}

}

func (h Handler) HandlerBreakSave(w http.ResponseWriter, r *http.Request) {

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

	if !auth.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := auth.User
	band := auth.CurrentBand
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

	newBreak, err := database.BreaksTableCreateBreak(breakItem)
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

	_, err = database.SetlistItemsTableSaveItem(
		itemType,
		newBreak.BreakID,
		user.UserID,
		setlistID,
		band.BandID,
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

func (h Handler) HandlerBreakEditPage(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	if !auth.User.Permissions.EditSetlists {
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

	breakItem, err := database.BreaksTableGetBreakByID(breakID, auth.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load break for editing",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", auth.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get break", http.StatusInternalServerError)
		return
	}

	data := models.BreakPageData{
		CSRFToken: csrf.Token(r),
		SetlistID: setlistID,
		BackURL:   "/break?break-id=" + url.QueryEscape(breakID) + "&from=setlist&setlist-id=" + url.QueryEscape(setlistID),
		User:      auth.User,
		Band:      auth.CurrentBand,
		Break:     breakItem,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "break-edit.html", data); err != nil {
		slog.Error("unable to execute break-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"error", err,
		)
		http.Error(w, "Unable to load break editor", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBreakUpdate(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	if !auth.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	breakID := strings.TrimSpace(r.FormValue("break-id"))
	if breakID == "" {
		http.Error(w, "Missing break ID", http.StatusBadRequest)
		return
	}

	existingBreak, err := database.BreaksTableGetBreakByID(breakID, auth.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error("unable to load break for update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", auth.CurrentBand.BandID,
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
		BandID:        auth.CurrentBand.BandID,
		Title:         title,
		Slug:          slug,
		LengthSeconds: minutes*60 + seconds,
		LinkOne:       strings.TrimSpace(r.FormValue("link-one")),
		LinkTwo:       strings.TrimSpace(r.FormValue("link-two")),
		Notes:         r.FormValue("notes"),
		UpdatedBy:     auth.User.UserID,
	}

	updated, err := database.BreaksTableUpdateBreak(breakItem)
	if err != nil {
		slog.Error("unable to update break",
			"request_id", requestlog.GetRequestID(r.Context()),
			"break_id", breakID,
			"band_id", auth.CurrentBand.BandID,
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

func (h Handler) HandlerDeleteBreak(w http.ResponseWriter, r *http.Request) {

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

	if !auth.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := auth.CurrentBand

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

	err = database.BreaksTableDeleteBreak(breakID, band.BandID)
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
