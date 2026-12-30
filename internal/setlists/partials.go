package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/clients"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) SetlistSongs(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_song_count", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_song_count", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_count template", http.StatusInternalServerError)
	}
}

func (h *Handler) SetlistTransition(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_transition_count", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_transition_count", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_count template", http.StatusInternalServerError)
	}
}

func (h *Handler) SetlistBreaks(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_break_count", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_break_count", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_break template", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) SetlistItems(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_item_count", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_item_count", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_break template", http.StatusInternalServerError)
	}
}

func (h *Handler) ItemsCount(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_item_count", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_item_count", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) SongsTime(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_songs_time", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_songs_time", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_time_songs template", http.StatusInternalServerError)
	}
}

func (h *Handler) TransitionsTime(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_transitions_time", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_transitions_time", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) BreaksTime(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_breaks_time", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_breaks_time", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) ItemsTime(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		w.Header().Set("HX-Redirect", "/")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_items_time", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_items_time", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) Notes(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
		BackURL: "/setlist?setlist-id=" + setlistID,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_notes", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_notes", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) NotesEdit(w http.ResponseWriter, r *http.Request) {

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

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		Setlist:   setlist,
		BackURL:   "/setlist?setlist-id=" + setlistID,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_notes_edit", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_notes_edit", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) NotesSave(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load authenticated user",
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
	notes := r.FormValue("notes")

	err = h.service.store.updateNotes(
		r.Context(),
		setlistID,
		notes,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to save setlist notes", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to save notes to database", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) InfoNotesEdit(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	setlistID := r.URL.Query().Get("setlist-id")
	if setlistID == "" {
		http.Error(w, "Setlist ID is required", http.StatusBadRequest)
		return
	}

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
		r.Context(),
		h.service.store.db,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to load setlist", http.StatusNotFound)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      authCtx.User,
		Band:      authCtx.CurrentBand,
		Setlist:   setlist,
	}

	if err := h.tmpl.ExecuteTemplate(w, "setlist_info_notes_edit", data); err != nil {
		http.Error(w, "Unable to load notes editor", http.StatusInternalServerError)
	}
}

func (h *Handler) InfoNotesSave(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	setlistID := r.FormValue("setlist-id")
	if setlistID == "" {
		http.Error(w, "Setlist ID is required", http.StatusBadRequest)
		return
	}

	err = h.service.store.updateNotes(
		r.Context(),
		setlistID,
		r.FormValue("notes"),
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to update setlist notes", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to save notes", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/setlist/info?setlist-id="+setlistID, http.StatusSeeOther)
		return
	}

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
		r.Context(),
		h.service.store.db,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to load setlist", http.StatusNotFound)
		return
	}

	data := models.SetlistPage{
		User:    authCtx.User,
		Band:    authCtx.CurrentBand,
		Setlist: setlist,
	}

	if err := h.tmpl.ExecuteTemplate(w, "setlist_info_notes", data); err != nil {
		http.Error(w, "Unable to load notes", http.StatusInternalServerError)
	}
}

func (h *Handler) ItemEdit(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.FormValue("setlist-id")
	itemType := r.FormValue("item-type")

	itemID := r.FormValue("item-id")
	itemTitle := r.FormValue("item-title")
	itemLength, err := strconv.Atoi(r.FormValue("item-length"))

	if err != nil {
		slog.Warn("invalid setlist item length", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get item length", http.StatusInternalServerError)
		return
	}

	var newItemType models.SetlistItemType

	switch itemType {
	case "song":
		newItemType = models.SetlistItemSong
	case "transition":
		newItemType = models.SetlistItemTransition
	case "break":
		newItemType = models.SetlistItemBreak
	}

	setlist, err := h.service.store.SetlistItemsGetItem(
		r.Context(),
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load setlist item", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist item from database", http.StatusInternalServerError)
		return
	}

	data := models.SetlistItemPage{
		User:   user,
		Band:   band,
		Item:   setlist,
		Title:  itemTitle,
		Length: itemLength,
		Type:   newItemType,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_item_edit", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_item_edit", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
	}
}

func (h *Handler) ItemSave(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.FormValue("setlist-id")
	itemType := r.FormValue("item-type")
	itemID := r.FormValue("item-id")
	itemTitle := r.FormValue("item-title")

	itemPosition, err := strconv.Atoi(r.FormValue("item-position"))
	if err != nil {
		slog.Warn("invalid setlist item position", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get item position", http.StatusInternalServerError)
		return
	}
	position := r.FormValue("position")

	itemLength, err := strconv.Atoi(r.FormValue("item-length"))
	if err != nil {
		slog.Warn("invalid setlist item length", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to convert item lenght to int", http.StatusInternalServerError)
		return
	}

	order, err := h.service.store.SetlistItemsGetSetlistOrder(r.Context(), setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist order", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Error updating setlit item", http.StatusInternalServerError)
		return
	}

	newPosition, err := strconv.Atoi(position)
	if err != nil {
		slog.Warn("invalid setlist position", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to convert position to integer", http.StatusBadRequest)
		return
	}

	var tempOrder []models.ReorderItem

	if newPosition > len(order) {
		newPosition = len(order)
	}
	if newPosition < 1 || itemPosition < 1 || itemPosition > len(order) {
		http.Error(w, "Invalid item position", http.StatusBadRequest)
		return
	}

	tempItem := order[itemPosition-1]
	tempOrder = slices.Delete(order, itemPosition-1, itemPosition)
	newOrder := slices.Insert(tempOrder, newPosition-1, tempItem)

	for i, _ := range newOrder {
		newOrder[i].Position = i + 1
	}

	err = h.service.store.SetlistItemsUpdateOrder(r.Context(), setlistID, newOrder, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to update setlist order", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to update setlist order", http.StatusInternalServerError)
		return
	}

	pauseAfter, err := strconv.Atoi(r.FormValue("pause-after"))
	if err != nil {
		slog.Warn("invalid setlist item pause", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to convert pause after to int", http.StatusInternalServerError)
		return
	}

	var newItemType models.SetlistItemType

	switch itemType {
	case "song":
		newItemType = models.SetlistItemSong
	case "transition":
		newItemType = models.SetlistItemTransition
	case "break":
		newItemType = models.SetlistItemBreak
	}

	err = h.service.store.SetlistItemsUpdateItem(
		r.Context(),
		setlistID,
		newItemType,
		itemID,
		pauseAfter,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to update setlist item", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist item from database", http.StatusInternalServerError)
		return
	}

	setlist, err := h.service.store.SetlistItemsGetItem(
		r.Context(),
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load setlist item", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist item from database", http.StatusInternalServerError)
		return
	}

	data := models.SetlistItemPage{
		User:   user,
		Band:   band,
		Item:   setlist,
		Title:  itemTitle,
		Length: itemLength,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_item_popup", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_item_popup", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
	}
}

func (h *Handler) ItemPopup(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.FormValue("setlist-id")
	itemType := r.FormValue("item-type")
	itemID := r.FormValue("item-id")
	itemTitle := r.FormValue("item-title")
	itemLength, err := strconv.Atoi(r.FormValue("item-length"))

	if err != nil {
		slog.Warn("invalid setlist item length", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get item length", http.StatusInternalServerError)
		return
	}

	var newItemType models.SetlistItemType

	switch itemType {
	case "song":
		newItemType = models.SetlistItemSong
	case "transition":
		newItemType = models.SetlistItemTransition
	case "break":
		newItemType = models.SetlistItemBreak
	}

	setlist, err := h.service.store.SetlistItemsGetItem(
		r.Context(),
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load setlist item", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist item from database", http.StatusInternalServerError)
		return
	}

	data := models.SetlistItemPage{
		User:   user,
		Band:   band,
		Item:   setlist,
		Title:  itemTitle,
		Length: itemLength,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_item_popup", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_item_popup", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"item_id", itemID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ShareEmailOptions(w http.ResponseWriter, r *http.Request) {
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

	setlistID := r.URL.Query().Get("setlist-id")
	bandID := authCtx.CurrentBand.BandID
	data, err := h.service.loadSetlistShareEmailOptions(r.Context(), setlistID, bandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist email options",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"band_id", bandID,
			"error", err,
		)
		message := "Unable to get setlist"
		switch {
		case errors.Is(err, errLoadSetlistBand):
			message = "Unable to load band"
		case errors.Is(err, errLoadSetlistMembers):
			message = "Unable to get band members"
		}
		http.Error(w, message, http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = authCtx.User

	if err := h.tmpl.ExecuteTemplate(w, "setlist_share_email_options", data); err != nil {
		slog.Error(
			"unable to render setlist_share_email_options", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", data.Setlist.SetlistID,
			"error", err,
		)
		http.Error(w, "Unable to load email options", http.StatusInternalServerError)
	}
}

func (h *Handler) ShareEmail(w http.ResponseWriter, r *http.Request) {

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

	members, err := database.BandMembersGetMembersByBandID(r.Context(), h.service.store.db, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	bandDB, err := database.BandsTableGetBandByBandID(r.Context(), h.service.store.db, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	setlistID := r.FormValue("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, bandDB.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load setlist", http.StatusInternalServerError)
		return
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
				if database.UserNotificationsAllow(r.Context(), h.service.store.db, m.UserID, "email") {
					addEmail(m.Email)
				}
			}
		}
	}

	if len(emails) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	data := models.SetlistEmailData{
		User:    user,
		Band:    bandDB,
		Emails:  emails,
		Setlist: setlist,
	}

	if err := clients.SendSetlistEmail(data); err != nil {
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
