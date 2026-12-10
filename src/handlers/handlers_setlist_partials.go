package handlers

import (
	"bandplan/src/clients"
	"bandplan/src/database"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/csrf"
)

func (h Handler) HandlerSetlistSongs(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_song_count", data)
	if err != nil {
		slog.Error("unable to render setlist_song_count", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_count template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistTransitions(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_transition_count", data)
	if err != nil {
		slog.Error("unable to render setlist_transition_count", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_count template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistBreaks(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_break_count", data)
	if err != nil {
		slog.Error("unable to render setlist_break_count", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_break template", http.StatusInternalServerError)
		return
	}
}

func (h Handler) HandlerSetlistItems(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_item_count", data)
	if err != nil {
		slog.Error("unable to render setlist_item_count", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_break template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistUpdateCountButtonItems(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_item_count", data)
	if err != nil {
		slog.Error("unable to render setlist_item_count", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistUpdateTimeButtonSongs(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_songs_time", data)
	if err != nil {
		slog.Error("unable to render setlist_songs_time", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_time_songs template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistUpdateTimeButtonTransitions(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_transitions_time", data)
	if err != nil {
		slog.Error("unable to render setlist_transitions_time", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistUpdateTimeButtonBreaks(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_breaks_time", data)
	if err != nil {
		slog.Error("unable to render setlist_breaks_time", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistUpdateTimeButtonItems(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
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

	user := auth.User
	band := auth.CurrentBand
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_items_time", data)
	if err != nil {
		slog.Error("unable to render setlist_items_time", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistOpenNotesPage(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		User:    user,
		Band:    band,
		Setlist: setlist,
		BackURL: "/setlist?setlist-id=" + setlistID,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_notes", data)
	if err != nil {
		slog.Error("unable to render setlist_notes", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistEditNotesPage(w http.ResponseWriter, r *http.Request) {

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
	setlistID := r.URL.Query().Get("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, band.BandID)
	if err != nil {
		slog.Error("unable to load setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		Setlist:   setlist,
		BackURL:   "/setlist?setlist-id=" + setlistID,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_notes_edit", data)
	if err != nil {
		slog.Error("unable to render setlist_notes_edit", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistSaveNotesPage(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load authenticated user",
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

	setlistID := r.FormValue("setlist-id")
	notes := r.FormValue("notes")

	err = database.SetlistsTableUpdateNotes(
		setlistID,
		notes,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		slog.Error("unable to save setlist notes", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Unable to save notes to database", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h Handler) HandlerSetlistInfoEditNotes(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !auth.User.Permissions.EditSetlists {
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
		setlistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		http.Error(w, "Unable to load setlist", http.StatusNotFound)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      auth.User,
		Band:      auth.CurrentBand,
		Setlist:   setlist,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "setlist_info_notes_edit", data); err != nil {
		http.Error(w, "Unable to load notes editor", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistInfoSaveNotes(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !auth.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	setlistID := r.FormValue("setlist-id")
	if setlistID == "" {
		http.Error(w, "Setlist ID is required", http.StatusBadRequest)
		return
	}

	err = database.SetlistsTableUpdateNotes(
		setlistID,
		r.FormValue("notes"),
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to save notes", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/setlist/info?setlist-id="+setlistID, http.StatusSeeOther)
		return
	}

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
		r.Context(),
		setlistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		http.Error(w, "Unable to load setlist", http.StatusNotFound)
		return
	}

	data := models.SetlistPage{
		User:    auth.User,
		Band:    auth.CurrentBand,
		Setlist: setlist,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "setlist_info_notes", data); err != nil {
		http.Error(w, "Unable to load notes", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistEditInfoCard(w http.ResponseWriter, r *http.Request) {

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

	setlist, err := database.SetlistItemsGetItem(
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error("unable to load setlist item", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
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

	err = h.Tmpl.ExecuteTemplate(w, "setlist_item_edit", data)
	if err != nil {
		slog.Error("unable to render setlist_item_edit", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistSaveInfoCard(w http.ResponseWriter, r *http.Request) {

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

	order, err := database.SetlistItemsGetSetlistOrder(setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error("unable to load setlist order", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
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

	err = database.SetlistItemsUpdateOrder(setlistID, newOrder, band.BandID, user.UserID)
	if err != nil {
		slog.Error("unable to update setlist order", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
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

	err = database.SetlistItemsUpdateItem(
		setlistID,
		newItemType,
		itemID,
		pauseAfter,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error("unable to update setlist item", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get setlist item from database", http.StatusInternalServerError)
		return
	}

	setlist, err := database.SetlistItemsGetItem(
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error("unable to load setlist item", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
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

	err = h.Tmpl.ExecuteTemplate(w, "setlist_item_popup", data)
	if err != nil {
		slog.Error("unable to render setlist_item_popup", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistPopupInfoCard(w http.ResponseWriter, r *http.Request) {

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

	setlist, err := database.SetlistItemsGetItem(
		setlistID,
		newItemType,
		itemID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		slog.Error("unable to load setlist item", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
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

	err = h.Tmpl.ExecuteTemplate(w, "setlist_item_popup", data)
	if err != nil {
		slog.Error("unable to render setlist_item_popup", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "item_id", itemID, "error", err)
		http.Error(w, "Unable to get setlist_item_editm template", http.StatusInternalServerError)
		return
	}
}

func (h Handler) HandlerSetlistShareEmailOptions(w http.ResponseWriter, r *http.Request) {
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

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
		r.Context(),
		r.URL.Query().Get("setlist-id"),
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		slog.Error("unable to load setlist for sharing", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", r.URL.Query().Get("setlist-id"), "error", err)
		http.Error(w, "Unable to get setlist", http.StatusInternalServerError)
		return
	}

	band, err := database.BandsTableGetBandByBandID(auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load band for setlist email options",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", auth.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	members, err := database.BandMembersGetMemberNameAndID(
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if err != nil {
		slog.Error("unable to load band members", "request_id", requestlog.GetRequestID(r.Context()), "band_id", auth.CurrentBand.BandID, "error", err)
		http.Error(w, "Unable to get band members", http.StatusInternalServerError)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      auth.User,
		Band:      band,
		Members:   members,
		Setlist:   setlist,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "setlist_share_email_options", data); err != nil {
		slog.Error("unable to render setlist_share_email_options", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlist.SetlistID, "error", err)
		http.Error(w, "Unable to load email options", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerSetlistShareEmail(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.FormValue("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), setlistID, user.UserID, bandDB.BandID)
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
