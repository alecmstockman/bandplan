package chats

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

func (h *Handler) Settings(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	chatID := r.URL.Query().Get("chat-id")
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}
	chat, err := database.ChatsTableGetChatByChatIDForMember(
		r.Context(),
		chatID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return
		}
		slog.Error("unable to load chat settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", auth.CurrentBand.BandID,
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return
	}

	pageData := models.ChatPageData{
		User: auth.User,
		Band: auth.CurrentBand,
		Chat: chat,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "chat-settings.html", pageData); err != nil {
		slog.Error("unable to render chat-settings.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to load chat settings", http.StatusInternalServerError)
	}
}

func (h *Handler) MemberSettings(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	band := auth.CurrentBand

	chatID := r.URL.Query().Get("chat-id")
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}

	chat, err := database.ChatsTableGetChatByChatIDForMember(
		r.Context(),
		chatID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return
		}
		slog.Error("unable to load chat for member settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", band.BandID,
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return
	}

	members, err := database.ChatMembersTableGetMembersByChatID(r.Context(), chatID)
	if err != nil {
		slog.Error("unable to load chat members",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get chat members", http.StatusInternalServerError)
		return
	}

	bandMembers, err := database.BandMembersGetMembersByBandID(band.BandID)
	if err != nil {
		slog.Error("unable to load band members for chat settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get band members", http.StatusInternalServerError)
		return
	}

	nonMembers := getChatNonMembers(members, bandMembers)

	pageData := models.ChatSettingsPageData{
		User:       auth.User,
		Band:       auth.CurrentBand,
		Chat:       chat,
		Members:    members,
		NonMembers: nonMembers,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "chat-members.html", pageData); err != nil {
		slog.Error("unable to render chat-members.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to load chat members", http.StatusInternalServerError)
	}
}

func (h *Handler) ImageAddPage(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	chatID := r.URL.Query().Get("chat-id")

	chat, err := database.ChatsTableGetChatByChatIDForMember(
		r.Context(),
		chatID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		slog.Error("unable to load chat for image page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", auth.CurrentBand.BandID,
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get chat info", http.StatusInternalServerError)
		return
	}

	data := models.ChatPageData{
		User: auth.User,
		Band: auth.CurrentBand,
		Chat: chat,
	}

	err = h.tmpl.ExecuteTemplate(w, "chat-image.html", data)
	if err != nil {
		slog.Error("unable to render chat-image.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get setlist_item template", http.StatusInternalServerError)
	}
}

func (h *Handler) ImageSave(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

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

	chatID := r.FormValue("chat-id")
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}

	existingChat, err := database.ChatsTableGetChatByChatIDForMember(
		r.Context(),
		chatID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		slog.Error("unable to load chat for image update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", band.BandID,
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get chat info", http.StatusInternalServerError)
		return
	}

	imagePath := existingChat.ImagePath
	imageID := existingChat.ImageID
	temporaryArtworkID := r.FormValue("temporary-artwork-id")

	if temporaryArtworkID != "" {
		imagePath, err = h.service.artwork.ServiceCreatePermChatImage(
			r.Context(),
			temporaryArtworkID,
			band.Slug,
			existingChat.Slug,
		)
		if err != nil {
			slog.Error("unable to create permanent chat image versions",
				"request_id", requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"image_id", temporaryArtworkID,
				"error", err,
			)
			http.Error(w, "Could not save tempoerary iamage versions", http.StatusInternalServerError)
			return
		}
		imageID = temporaryArtworkID
	} else if r.FormValue("remove-artwork") == "true" {
		imageID = ""
		imagePath = ""
	}

	chat := models.Chat{
		ChatID:    chatID,
		ImageID:   imageID,
		ImagePath: imagePath,
	}

	updated, err := database.ChatsTableUpdateChat(r.Context(), chat)
	if err != nil {
		slog.Error("unable to update chat image",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"image_id", imageID,
			"error", err,
		)
		http.Error(w, "Unable to update chat in database", http.StatusInternalServerError)
		return
	}

	if !updated {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	slog.Info("updated chat image",
		"request_id", requestlog.GetRequestID(r.Context()),
		"chat_id", chatID,
		"image_id", imageID,
		"band_id", band.BandID,
		"user_id", auth.User.UserID,
	)

	w.Header().Set("HX-Redirect", "/chat?chat-id="+chatID)
	w.WriteHeader(http.StatusOK)
	return
}

func (h *Handler) TempArtUpload(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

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

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("artwork-path")
	if err != nil {
		if err != http.ErrMissingFile {
			slog.Warn("unable to read chat artwork file",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", band.BandID,
				"error", err,
			)
			http.Error(w, "Unable to read artwork", http.StatusBadRequest)
			return
		}

		slog.Debug("no chat artwork uploaded",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
		)
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.service.artwork.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "chat")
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

	err = h.tmpl.ExecuteTemplate(w, "chat_artwork_preview", data)
	if err != nil {
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) TempArtReset(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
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

	data := models.SongDownloadData{
		User: user,
		Band: band,
	}

	err = h.tmpl.ExecuteTemplate(w, "chat_artwork_reset", data)
	if err != nil {
		slog.Error("unable to render chat_artwork_reset",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}
}
