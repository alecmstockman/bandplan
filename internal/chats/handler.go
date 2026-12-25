package chats

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	tmpl    *template.Template
	service *Service
}

func NewHandler(tmpl *template.Template, service *Service) *Handler {
	return &Handler{tmpl: tmpl, service: service}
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
	returnTo := r.URL.Query().Get("return")

	chatID := r.URL.Query().Get("chat-id")
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}

	chat, err := database.ChatsTableGetChatByChatIDForMember(r.Context(), chatID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load chat", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", band.BandID,
			"user_id", user.UserID,
			"error", err,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Unable to get chat", http.StatusInternalServerError)
		return
	}

	messages, err := database.MessagesTableGetAllMessagesByChatID(r.Context(), chatID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load chat messages", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get messages", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), band.BandID, user.UserID)
	if err != nil {
		return
	}

	members, err := database.ChatMembersTableGetMembersByChatID(r.Context(), chatID)
	if err != nil {
		slog.Error(
			"unable to load chat members", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get messages", http.StatusInternalServerError)
		return
	}

	pageData := models.ChatPageData{
		BackURL:       returnTo,
		User:          user,
		Band:          band,
		Chat:          chat,
		Members:       members,
		Messages:      messages,
		Notifications: notifications,
	}

	templateName := "chat.html"
	if r.Header.Get("HX-Request") == "true" {
		templateName = "chat-main-content"
	}

	err = h.tmpl.ExecuteTemplate(w, templateName, pageData)
	if err != nil {
		slog.Error(
			"unable to render chat page", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"template", templateName,
			"error", err,
		)
		return
	}
}

func (h *Handler) MessageReaction(w http.ResponseWriter, r *http.Request) {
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

	reaction := strings.TrimSpace(r.FormValue("reaction"))
	messageID := strings.TrimSpace(r.FormValue("message-id"))
	if messageID == "" {
		http.Error(w, "Message ID is required", http.StatusBadRequest)
		return
	}

	switch reaction {
	case "heart", "laugh", "shocked", "anger", "sad", "horns":
	default:
		http.Error(w, "Invalid reaction", http.StatusBadRequest)
		return
	}

	_, err = database.MessageReactionsTableAddReaction(r.Context(), messageID, band.BandID, user.UserID, reaction)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to add message reaction", "request_id",
			requestlog.GetRequestID(r.Context()),
			"message_id", messageID,
			"error", err,
		)
		http.Error(w, "Unable to save reaction", http.StatusInternalServerError)
		return
	}

	reactions, err := database.MessageReactionsTableGetReactionsByMessageID(r.Context(), messageID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load message reactions", "request_id",
			requestlog.GetRequestID(r.Context()),
			"message_id", messageID,
			"error", err,
		)
		http.Error(w, "Unable to get load message reactions", http.StatusNotFound)
		return
	}

	for _, reaction := range reactions {
		var emoji string

		switch reaction.Reaction {
		case "heart":
			emoji = "❤️"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		case "laugh":
			emoji = "😂"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		case "shocked":
			emoji = "😮"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		case "anger":
			emoji = "😡"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		case "sad":
			emoji = "😢"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		case "horns":
			emoji = "🤘"
			html := fmt.Sprintf(`
				<div class="chat-reaction">%s</div>
			`, emoji)
			w.Write([]byte(html))
		}
	}
}

func (h *Handler) MessageEdit(w http.ResponseWriter, r *http.Request) {
	slog.Debug("chat message edit requested", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

}

func (h *Handler) MessagePin(w http.ResponseWriter, r *http.Request) {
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

	chatID := strings.TrimSpace(r.FormValue("chat-id"))
	messageID := strings.TrimSpace(r.FormValue("message-id"))
	if chatID == "" || messageID == "" {
		http.Error(w, "Chat ID and message ID are required", http.StatusBadRequest)
		return
	}

	updated, err := database.MessagesTablePinMessage(r.Context(), messageID, chatID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to pin message", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"message_id", messageID,
			"error", err,
		)
		http.Error(w, "Unable to pin message", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) MessageUnpin(w http.ResponseWriter, r *http.Request) {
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

	chatID := strings.TrimSpace(r.FormValue("chat-id"))
	messageID := strings.TrimSpace(r.FormValue("message-id"))
	if chatID == "" || messageID == "" {
		http.Error(w, "Chat ID and message ID are required", http.StatusBadRequest)
		return
	}

	updated, err := database.MessagesTableUnPinMessage(
		r.Context(),
		messageID,
		chatID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to unpin message", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"message_id", messageID,
			"error", err,
		)
		http.Error(w, "Unable to unpin message", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}

	messages, err := database.MessagesTableGetPinnedMessagesByChatID(
		r.Context(),
		chatID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load pinned messages", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get pinned messages", http.StatusInternalServerError)
		return
	}

	data := models.PinnedChatsPageData{
		User:     authCtx.User,
		Band:     authCtx.CurrentBand,
		ChatID:   chatID,
		Messages: messages,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "chat_pinned_messages", data); err != nil {
		slog.Error(
			"unable to render chat_pinned_messages",
			"request_id", requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to load pinned messages", http.StatusInternalServerError)
	}
}

func (h *Handler) MessageDelete(w http.ResponseWriter, r *http.Request) {
	slog.Debug("chat message deletion requested", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
}

func (h *Handler) PinnedMessages(w http.ResponseWriter, r *http.Request) {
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
	chatID := strings.TrimSpace(r.FormValue("chat_id"))
	if chatID == "" {
		http.Error(w, "Chat ID is required", http.StatusBadRequest)
		return
	}

	if _, err := database.ChatsTableGetChatByChatIDForMember(r.Context(), chatID, band.BandID, user.UserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to authorize pinned messages", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"band_id", band.BandID,
			"user_id", user.UserID,
			"error", err,
		)
		http.Error(w, "Unable to get pinned messages", http.StatusInternalServerError)
		return
	}

	messages, err := database.MessagesTableGetPinnedMessagesByChatID(r.Context(), chatID, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load pinned messages", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		http.Error(w, "Unable to get pinned messages", http.StatusInternalServerError)
		return
	}

	data := models.PinnedChatsPageData{
		User:     user,
		Band:     band,
		ChatID:   chatID,
		Messages: messages,
	}

	err = h.tmpl.ExecuteTemplate(w, "chat_pinned_messages", data)
	if err != nil {
		slog.Error(
			"unable to render chat_pinned_messages", "request_id",
			requestlog.GetRequestID(r.Context()),
			"chat_id", chatID,
			"error", err,
		)
		return
	}
}
