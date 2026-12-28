package setlists

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func (h *Handler) SetlistsPage(w http.ResponseWriter, r *http.Request) {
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

	data, err := h.service.loadSetlistsPage(r.Context(), authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlists page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		message := "Unable to load setlists"
		switch {
		case errors.Is(err, errLoadNotifications):
			message = "Unable to load notifications"
		case errors.Is(err, errLoadPrimarySetlist):
			message = "Unable to load primary setlist"
		}
		http.Error(w, message, http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = authCtx.User
	data.Band = authCtx.CurrentBand

	var response bytes.Buffer
	err = h.tmpl.ExecuteTemplate(&response, "setlists.html", data)
	if err != nil {
		slog.Error(
			"unable to render setlists.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load setlists", http.StatusInternalServerError)
		return
	}

	if _, err := response.WriteTo(w); err != nil {
		slog.Error(
			"unable to write setlists response",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func (h *Handler) SetlistsAdd(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.CreateSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		return
	}

	data := models.SongDownloadData{
		CSRFToken:     csrf.Token(r),
		User:          authCtx.User,
		Band:          authCtx.CurrentBand,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist-add.html", data)
	if err != nil {
		slog.Error(
			"unable to render setlist-add.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Redirect(w, r, "/setlists", http.StatusSeeOther)
	}
}

func (h *Handler) SetlistTempArt(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.CreateSetlists && !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		slog.Warn("unable to parse setlist artwork form", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("artwork-path")
	if err != nil {
		if err != http.ErrMissingFile {
			slog.Warn("unable to read setlist artwork file", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
			http.Error(w, "Unable to read artwork", http.StatusBadRequest)
			return
		}

		slog.Debug("no setlist artwork uploaded", "request_id", requestlog.GetRequestID(r.Context()))
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.service.images.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "setlist")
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
	}

	data := models.ArtworkPreviewData{
		ArtworkID:  imageID,
		PreviewURL: previewURL,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_artwork_preview", data)
	if err != nil {
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) SetlistTempArtDelete(w http.ResponseWriter, r *http.Request) {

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

	if !authCtx.User.Permissions.CreateSetlists && !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	data := models.SongDownloadData{
		User: user,
		Band: band,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_artwork_reset", data)
	if err != nil {
		slog.Error(
			"unable to render setlist_artwork_reset", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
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

	if !authCtx.User.Permissions.CreateSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	input := CreateSetlistInput{
		Title:     r.FormValue("setlist-title"),
		Notes:     r.FormValue("notes"),
		TempArtID: r.FormValue("temporary-artwork-id"),
	}

	createdSetlist, err := h.service.SetlistCreate(r.Context(), user, band, input)
	if err != nil {
		slog.Error(
			"unable to create setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to create setlist", http.StatusInternalServerError)
		return
	}

	analytics.Capture(r.Context(), "setlist_created", map[string]any{
		"band_id":     band.BandID,
		"setlist_id":  createdSetlist.SetlistID,
		"has_artwork": input.TempArtID != "",
	})

	w.Header().Set("HX-Redirect", "/setlists")
	w.WriteHeader(http.StatusSeeOther)
	return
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

	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	setlistID := r.URL.Query().Get("setlist-id")
	if setlistID == "" {
		http.Error(w, "Setlist ID is required", http.StatusBadRequest)
		return
	}

	data, err := h.service.loadSetlistEditPage(r.Context(), setlistID, band.BandID, user.UserID)
	if err != nil {
		if errors.Is(err, errSetlistBand) {
			http.Error(w, "Setlist does not belong to the current band", http.StatusForbidden)
			return
		}

		slog.Error(
			"unable to load setlist edit page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		if errors.Is(err, errLoadSetlist) {
			http.Error(w, "Unable to load setlist", http.StatusNotFound)
		} else {
			http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		}
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = user
	data.Band = band

	err = h.tmpl.ExecuteTemplate(w, "setlist-edit.html", data)
	if err != nil {
		slog.Error(
			"unable to render setlist-edit.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to load setlist edit page", http.StatusInternalServerError)
		return
	}
	return
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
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

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	setlistID := r.FormValue("setlist-id")
	if setlistID == "" {
		http.Error(w, "Setlist ID is required", http.StatusBadRequest)
		return
	}

	existingSetlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load setlist for update", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Setlist not found", http.StatusNotFound)
		return
	}
	if existingSetlist.BandID != band.BandID {
		http.Error(w, "Setlist does not belong to the current band", http.StatusForbidden)
		return
	}

	title := strings.TrimSpace(r.FormValue("setlist-title"))
	if title == "" {
		http.Error(w, "Setlist title is required", http.StatusBadRequest)
		return
	}
	slug := helpers.MakeSlug(title)
	notes := strings.TrimSpace(r.FormValue("notes"))
	isPrimary := existingSetlist.IsPrimary || r.FormValue("is-primary") == "on"

	artworkPath := existingSetlist.ArtworkPath
	imageID := existingSetlist.ArtworkID
	temporaryArtworkID := r.FormValue("temporary-artwork-id")

	if temporaryArtworkID != "" {
		artworkPath, err = h.service.images.ServiceCreatePermSetlistImage(r.Context(), temporaryArtworkID, band.Slug, slug)
		if err != nil {
			slog.Error(
				"unable to save permanent setlist images",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
			http.Error(w, "Could not save artwork versions", http.StatusInternalServerError)
			return
		}
		imageID = temporaryArtworkID
	} else if r.FormValue("remove-artwork") == "true" {
		imageID = ""
		artworkPath = ""
	}

	setlist := models.Setlist{
		SetlistID:   setlistID,
		BandID:      band.BandID,
		Name:        title,
		Slug:        slug,
		Explicit:    existingSetlist.Explicit,
		Notes:       notes,
		ArtworkID:   imageID,
		ArtworkPath: artworkPath,
		IsPrimary:   isPrimary,
		UpdatedBy:   authCtx.User.UserID,
	}

	updated, err := h.service.store.updateSetlist(r.Context(), setlist, user.UserID)
	if err != nil {
		slog.Error(
			"unable to update setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to update setlist", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "Setlist not found", http.StatusNotFound)
		return
	}

	slog.Info("updated setlist", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "band_id", band.BandID, "user_id", user.UserID)

	parentType := "setlist"

	notification := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       models.NotificationSetlistUpdated,
		ItemID:     setlist.SetlistID,
		Body:       models.NotifBodySetlistUpdated,
		ParentID:   &setlist.SetlistID,
		ParentType: &parentType,
		ParentName: setlist.Name,
		CreatedBy:  user.UserID,
	}

	recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notification)
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"type", notification.Type,
			"error", err,
		)
	}

	for _, recipientID := range recipientIDs {
		if h.service.hub != nil {
			h.service.hub.PublishNotification(band.BandID, recipientID)
		}
	}

	w.Header().Set("HX-Redirect", "/setlist?setlist-id="+setlistID)
	w.WriteHeader(http.StatusOK)
	return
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

	if !authCtx.User.Permissions.DeleteSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	setlistID := r.FormValue("setlist-id")

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(r.Context(), h.service.store.db, setlistID, band.BandID, user.UserID)
	if err != nil {
		http.Error(w, "Setlist not found", http.StatusNotFound)
		return
	}

	err = h.service.store.deleteSetlist(r.Context(), setlistID, band.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to delete setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Setlist not found", http.StatusNotFound)
		return
	}

	err = h.service.images.ServiceDeleteSetlistImageVersions(r.Context(), setlist.ArtworkID, band.Slug, setlist.Slug)
	if err != nil {
		slog.Warn("unable to delete setlist artwork", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "image_id", setlist.ArtworkID, "error", err)
	}

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/setlists")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Redirect(w, r, "/setlists", http.StatusSeeOther)
	return
}

func (h *Handler) SongAdd(w http.ResponseWriter, r *http.Request) {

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
	songID := r.FormValue("song-id")

	if setlistID == "" || songID == "" {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}

	itemType := models.SetlistItemSong

	item, err := h.service.store.SetlistItemsTableSaveItem(r.Context(), itemType, songID, band.BandID, user.UserID, setlistID)
	if err != nil {
		slog.Error(
			"unable to add song to setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to save song to setlist", http.StatusInternalServerError)
		return
	}

	slog.Info("added item to setlist", "request_id", requestlog.GetRequestID(r.Context()), "item_id", item.ItemID, "item_type", item.ItemType, "setlist_id", setlistID)

	if err = h.tmpl.ExecuteTemplate(w, "setlist_song_added_check", nil); err != nil {
		slog.Error(
			"unable to load song added to setlists",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
	return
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
	setlistID := r.URL.Query().Get("setlist-id")

	data, err := h.service.loadSetlistPage(r.Context(), setlistID, band.BandID, user.UserID)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		slog.Error(
			"unable to load setlist page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"band_id", band.BandID,
			"error", err,
		)
		if errors.Is(err, errLoadSetlistMembers) {
			http.Error(w, "Unable to get band members", http.StatusInternalServerError)
			return
		}
		http.Error(w, "Unable to load setlist page", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = user
	data.Band = band
	data.BackURL = pages.InternalBackURL(r.URL.Query().Get("return"), "/setlists")

	err = h.tmpl.ExecuteTemplate(w, "setlist.html", data)
	if err != nil {
		slog.Error(
			"unable to render setlist.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to load setlist", http.StatusInternalServerError)
		return
	}
	return
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(
		r.Context(),
		h.service.store.db,
		r.URL.Query().Get("setlist-id"),
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to load setlist", http.StatusInternalServerError)
		return
	}

	data := models.SetlistPage{
		CSRFToken: csrf.Token(r),
		User:      authCtx.User,
		Band:      authCtx.CurrentBand,
		Setlist:   setlist,
	}

	if err := h.tmpl.ExecuteTemplate(w, "setlist-info.html", data); err != nil {
		http.Error(w, "Unable to load setlist info", http.StatusInternalServerError)
	}
}

func (h *Handler) Reorder(w http.ResponseWriter, r *http.Request) {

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
			"unable to load setlist for reordering", "request_id",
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

	err = h.tmpl.ExecuteTemplate(w, "setlist-reorder", data)
	if err != nil {
		slog.Error(
			"unable to render setlist-reorder", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to load setlist-reorder.html", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ReorderSave(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.FormValue("setlistID")
	orderJSON := r.FormValue("order")

	var order []models.ReorderItem

	err = json.Unmarshal([]byte(orderJSON), &order)
	if err != nil {
		slog.Warn("invalid setlist reorder data", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "error", err)
		http.Error(w, "Invalid reorder data", http.StatusBadRequest)
		return
	}

	err = h.service.store.SetlistItemsUpdateOrder(r.Context(), setlistID, order, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to update setlist order", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to save new order to database", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/setlist?setlist-id="+setlistID, http.StatusSeeOther)
	return
}

func (h *Handler) RemoveSong(w http.ResponseWriter, r *http.Request) {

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
	songID := r.FormValue("song-id")
	position, err := strconv.Atoi(r.FormValue("position"))
	if err != nil {
		slog.Warn("invalid song position", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "song_id", songID, "error", err)
		return
	}

	if setlistID == "" || songID == "" {
		slog.Warn("missing setlist or song ID", "request_id", requestlog.GetRequestID(r.Context()), "setlist_id", setlistID, "song_id", songID)
		return
	}

	err = h.service.store.SetlistItemsTableDeleteSong(
		r.Context(),
		songID,
		position,
		setlistID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to remove song from setlist", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to delete song to setlist", http.StatusInternalServerError)
		return
	}

	redirectURL := "/setlist?setlist-id=" + setlistID
	w.Header().Set("HX-Redirect", redirectURL)
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Duplicate(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerSetlistDuplicate", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
}

func (h *Handler) Share(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerSetlistShare", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

}

func (h *Handler) ExportPDF(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.PathValue("id")

	options := models.SetlistPDFOptions{
		Numbered:    r.FormValue("numbered") == "true",
		Songs:       r.FormValue("songs") == "true",
		Transitions: r.FormValue("transitions") == "true",
		Breaks:      r.FormValue("breaks") == "true",
		Length:      r.FormValue("length") == "true",
		Tempo:       r.FormValue("tempo") == "true",
		Key:         r.FormValue("key") == "true",
		Tuning:      r.FormValue("tuning") == "true",
		Capo:        r.FormValue("capo") == "true",
	}

	pdfBytes, setlistName, err := h.service.buildSetlistPDF(r.Context(), setlistID, band, user.UserID, options)
	if err != nil {
		slog.Error(
			"unable to export setlist PDF",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		if errors.Is(err, errGenerateSetlistPDF) {
			http.Error(w, "Could not generate PDF", http.StatusInternalServerError)
		} else {
			http.Error(w, "Unable to load setlist", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := "BandPlan: " + strings.NewReplacer("/", "-", `\`, "-").Replace(setlistName) + ".pdf"
	w.Header().Set(
		"Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": filename}),
	)
	w.Write(pdfBytes)

}

func (h *Handler) SongsAddPage(w http.ResponseWriter, r *http.Request) {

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

	setlistID := r.URL.Query().Get("setlist-id")

	data, err := h.service.loadAddSongPage(r.Context(), setlistID, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load add songs page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", authCtx.CurrentBand.BandID,
			"setlist_id", setlistID,
			"error", err,
		)
		switch {
		case errors.Is(err, errLoadSetlist) && errors.Is(err, sql.ErrNoRows):
			http.Error(w, "Setlist not found", http.StatusNotFound)
		case errors.Is(err, errLoadSetlist):
			http.Error(w, "Unable to load setlist", http.StatusInternalServerError)
		default:
			http.Error(w, "Unable to load songs", http.StatusInternalServerError)
		}
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.User = authCtx.User
	data.Band = authCtx.CurrentBand
	data.BackURL = "/setlist?setlist-id=" + data.Setlist.SetlistID

	err = h.tmpl.ExecuteTemplate(w, "setlist-add-songs.html", data)
	if err != nil {
		slog.Error(
			"unable to render setlist-add-songs.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"setlist_id", setlistID,
			"error", err,
		)
		http.Error(w, "Unable to load setlist add songs page", http.StatusInternalServerError)
		return
	}
	return
}

func (h *Handler) SongsAdd(w http.ResponseWriter, r *http.Request) {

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

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	setlistID := r.FormValue("setlist-id")
	songIDs := r.PostForm["song-ids"]

	err = h.service.store.SetlistItemsTableAddSongItems(r.Context(), setlistID, songIDs, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load add song items to setlist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to save songs to setlist", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/setlist?setlist-id="+setlistID, http.StatusSeeOther)
}
