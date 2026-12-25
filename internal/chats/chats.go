package chats

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) ChatsPage(w http.ResponseWriter, r *http.Request) {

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

	chatPreviews, err := database.ChatsTableGetChatPreviewsByUserID(r.Context(), band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load user chats", "request_id",
			requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to get user chats from database", http.StatusInternalServerError)
		return
	}

	members, err := database.UsersTableGetUsersByBand(band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	chatPreview, err := database.ChatsTableGetPrimaryChatPreviewByBandID(r.Context(), band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load primary chat preview", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"user_id", user.UserID,
			"error", err,
		)
		http.Error(w, "Unable to load primary chat info", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), band.BandID, user.UserID)
	if err != nil {
		return
	}

	data := models.ChatsPageData{
		User:          user,
		Band:          band,
		Members:       members,
		PrimaryChat:   chatPreview,
		Chats:         chatPreviews,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "chats.html", data)
	if err != nil {
		slog.Error(
			"unable to execute chats.html template",
			"request_id", requestlog.GetRequestID(r.Context()),
			"template", "chats.html",
			"error", err,
		)
		http.Error(w, "Unable to load chats page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Leave(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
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

	chatID := r.FormValue("chat-id")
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
		slog.Error(
			"unable to load chat for leaving", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return
	}
	if chat.IsPrimary {
		http.Error(w, "The primary chat cannot be left", http.StatusBadRequest)
		return
	}
	removed, err := database.ChatMembersTableRemoveMember(r.Context(), chatID, auth.User.UserID)
	if err != nil {
		http.Error(w, "Unable to leave chat", http.StatusInternalServerError)
		return
	}
	if !removed {
		http.Error(w, "You are not a member of this chat", http.StatusNotFound)
		return
	}

	w.Header().Set("HX-Redirect", "/chats")
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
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

	chatID := r.FormValue("chat-id")
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}

	if r.PostFormValue("confirmation") != "DELETE" {
		http.Error(w, "Type DELETE to confirm chat deletion", http.StatusBadRequest)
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
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return
	}
	if chat.IsPrimary {
		http.Error(w, "The primary chat cannot be deleted", http.StatusBadRequest)
		return
	}
	deleted, err := database.ChatsTableDeleteChatByChatID(r.Context(), chatID)
	if err != nil {
		slog.Error(
			"unable to delete chat", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to delete chat", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	w.Header().Set("HX-Redirect", "/chats")
	w.WriteHeader(http.StatusOK)
	return
}

func (h *Handler) CreatePage(w http.ResponseWriter, r *http.Request) {
	slog.Debug("loading chat creation page", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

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

	members, err := database.UsersTableGetUsersByBand(auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", auth.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}
	availableMembers := make([]models.User, 0, len(members))
	for _, member := range members {
		if member.UserID != auth.User.UserID {
			availableMembers = append(availableMembers, member)
		}
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), band.BandID, user.UserID)
	if err != nil {
		return
	}

	data := models.ChatsPageData{
		CSRFToken:     csrf.Token(r),
		User:          auth.User,
		Band:          auth.CurrentBand,
		Members:       availableMembers,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "chat-create.html", data)
	if err != nil {
		slog.Error(
			"unable to render chat-create.html", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h *Handler) MemberSelect(w http.ResponseWriter, r *http.Request) {
	slog.Debug("selecting chat member", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

	if r.Method != http.MethodPost {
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

	memberID := r.FormValue("member-id")
	members, err := database.UsersTableGetUsersByBand(auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", auth.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	var selectedMember models.User
	for _, member := range members {
		if member.UserID == memberID {
			selectedMember = member
			break
		}
	}

	if selectedMember.UserID == "" {
		http.Error(w, "Band member not found", http.StatusNotFound)
		return
	}
	if selectedMember.UserID == auth.User.UserID {
		http.Error(w, "The current user cannot be selected", http.StatusForbidden)
		return
	}

	chatID := r.FormValue("chat-id")
	if chatID != "" {
		chat, ok := getChatForMemberUpdate(w, r, auth, chatID)
		if !ok {
			return
		}

		isMember, err := database.ChatMembersTableUserIsMember(r.Context(), chatID, memberID)
		if err != nil {
			slog.Error(
				"unable to verify selected chat member", "request_id",
				requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"member_id", memberID,
				"error", err,
			)
			http.Error(w, "Unable to verify chat member", http.StatusInternalServerError)
			return
		}
		if isMember {
			http.Error(w, "User is already a member of this chat", http.StatusConflict)
			return
		}

		if err := database.ChatMembersTableAddMember(r.Context(), chatID, memberID); err != nil {
			slog.Error(
				"unable to add chat member", "request_id",
				requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"member_id", memberID,
				"error", err,
			)
			http.Error(w, "Unable to add chat member", http.StatusInternalServerError)
			return
		}

		data := models.ChatSettingsPageData{
			Chat:    chat,
			Members: []models.User{selectedMember},
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := h.tmpl.ExecuteTemplate(w, "chat_settings_member_added", data); err != nil {
			slog.Error(
				"unable to render chat_settings_member_added", "request_id",
				requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"member_id", memberID,
				"error", err,
			)
			http.Error(w, "Unable to render added chat member", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "chat_create_member_added", selectedMember); err != nil {
		slog.Error(
			"unable to render chat_create_member_added", "request_id",
			requestlog.GetRequestID(r.Context()),
			"member_id", memberID,
			"error", err,
		)
		http.Error(w, "Unable to select band member", http.StatusInternalServerError)
	}
}

func (h *Handler) MemberRemove(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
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

	memberID := r.FormValue("member-id")
	members, err := database.UsersTableGetUsersByBand(auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load band members", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", auth.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band members", http.StatusInternalServerError)
		return
	}

	var removedMember models.User
	for _, member := range members {
		if member.UserID == memberID {
			removedMember = member
			break
		}
	}

	if removedMember.UserID == "" {
		http.Error(w, "Band member not found", http.StatusNotFound)
		return
	}
	if removedMember.UserID == auth.User.UserID {
		http.Error(w, "The current user cannot be removed from this chat", http.StatusForbidden)
		return
	}

	chatID := r.FormValue("chat-id")
	if chatID != "" {
		chat, ok := getChatForMemberUpdate(w, r, auth, chatID)
		if !ok {
			return
		}
		if chat.IsPrimary {
			http.Error(w, "Members cannot be removed from the primary chat", http.StatusBadRequest)
			return
		}

		removed, err := database.ChatMembersTableRemoveMember(r.Context(), chatID, memberID)
		if err != nil {
			slog.Error(
				"unable to remove chat member", "request_id",
				requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"member_id", memberID,
				"error", err,
			)
			http.Error(w, "Unable to remove chat member", http.StatusInternalServerError)
			return
		}
		if !removed {
			http.Error(w, "User is not a member of this chat", http.StatusNotFound)
			return
		}

		data := models.ChatSettingsPageData{
			Chat:       chat,
			NonMembers: []models.User{removedMember},
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := h.tmpl.ExecuteTemplate(w, "chat_settings_member_restored", data); err != nil {
			slog.Error(
				"unable to render chat_settings_member_restored", "request_id",
				requestlog.GetRequestID(r.Context()),
				"chat_id", chatID,
				"member_id", memberID,
				"error", err,
			)
			http.Error(w, "Unable to render removed chat member", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "chat_create_member_restored", removedMember); err != nil {
		slog.Error(
			"unable to render chat_create_member_restored", "request_id",
			requestlog.GetRequestID(r.Context()),
			"member_id", memberID,
			"error", err,
		)
		http.Error(w, "Unable to restore band member", http.StatusInternalServerError)
	}
}

func getChatForMemberUpdate(w http.ResponseWriter, r *http.Request, auth auth.Context, chatID string) (models.Chat, bool) {
	chat, err := database.ChatsTableGetChatByChatIDForMember(
		r.Context(),
		chatID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return models.Chat{}, false
		}
		slog.Error(
			"unable to load chat for member update", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", auth.CurrentBand.BandID,
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return models.Chat{}, false
	}
	return chat, true
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	slog.Debug("creating chat", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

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

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		slog.Warn("unable to parse chat creation form", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	chatName := strings.TrimSpace(r.FormValue("setlist-title"))
	if chatName == "" {
		http.Error(w, "Chat name is required", http.StatusBadRequest)
		return
	}
	slug := helpers.MakeSlug(chatName)

	memberIDs := r.Form["member-id"]
	slog.Debug("selected chat members", "request_id", requestlog.GetRequestID(r.Context()), "member_count", len(memberIDs))

	chat := models.Chat{
		BandID:    band.BandID,
		Name:      chatName,
		Slug:      slug,
		IsPrimary: false,
		CreatedBy: user.UserID,
		UpdatedBy: user.UserID,
	}

	_, err = database.ChatsTableCreateChat(r.Context(), chat, memberIDs)
	if err != nil {
		slog.Error(
			"unable to create chat", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"user_id", user.UserID,
			"error", err,
		)
		http.Error(w, "Unable to create chat", http.StatusInternalServerError)
		return
	}

	analytics.Capture(r.Context(), "chat_created", map[string]any{
		"band_id":      band.BandID,
		"member_count": len(memberIDs),
	})

	w.Header().Set("HX-Redirect", "/chats")
	w.WriteHeader(http.StatusOK)
}
