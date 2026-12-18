package notifications

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
)

func (h *Handler) PushSubscription(w http.ResponseWriter, r *http.Request) {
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

	var subscription pushSubscriptionRequest
	body := http.MaxBytesReader(w, r.Body, 8<<10)
	decoder := json.NewDecoder(body)

	if err := decoder.Decode(&subscription); err != nil {
		slog.Error(
			"error with json decoder",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Invalid push subscription JSON", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		http.Error(w, "Expected one push subscription", http.StatusBadRequest)
		return
	}

	endpoint, err := url.Parse(subscription.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" ||
		endpoint.User != nil || endpoint.Fragment != "" ||
		subscription.Keys.P256DH == "" || subscription.Keys.Auth == "" {
		http.Error(w, "Invalid push subscription", http.StatusBadRequest)
		return
	}

	err = database.PushSubscriptionsTableCreateSubscription(
		r.Context(),
		authCtx.User.UserID,
		subscription.Endpoint,
		subscription.Keys.P256DH,
		subscription.Keys.Auth,
	)
	if err != nil {
		if errors.Is(err, database.ErrPushSubscriptionOwnedByAnotherUser) {
			http.Error(w, "Subscription belongs to another account", http.StatusConflict)
			return
		}

		slog.Error(
			"unable to save push subscription",
			"error",
			err,
		)
		http.Error(w, "Unable to save push subscription", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
