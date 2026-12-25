package websocket

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/realtime"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusUnauthorized)
		return
	}

	if h.service.hub == nil {
		http.Error(w, "Websocket service unavailable", http.StatusServiceUnavailable)
		return
	}

	userChatIDs, err := database.ChatMembersTableGetChatIDsByUserID(
		r.Context(),
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load chat messages",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to get user chat history", http.StatusInternalServerError)
		return
	}

	senderName := strings.TrimSpace(authCtx.User.DisplayName)
	if senderName == "" {
		senderName = authCtx.User.Name
	}

	realtime.ServeChatWebSocket(
		h.service.hub,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
		senderName,
		authCtx.User.ProfileImagePath,
		userChatIDs,
		h.service.sendPush,
		w,
		r,
	)
}

func (h *Handler) Notifications(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusUnauthorized)
		return
	}

	if h.service.hub == nil {
		http.Error(w, "Websocket service unavailable", http.StatusServiceUnavailable)
		return
	}

	realtime.ServeNotificationsWebSocket(
		h.service.hub,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
		w,
		r,
	)
}
