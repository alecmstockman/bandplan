package notifications

import (
	"bandplan/internal/models"
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/SherClockHolmes/webpush-go"
)

func TestPushDispatchRemovesOnlyExpiredSubscriptions(t *testing.T) {
	const (
		userID          = "user-1"
		expiredEndpoint = "https://fcm.googleapis.com/expired"
		otherEndpoint   = "https://fcm.googleapis.com/other"
	)
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VAPID_PRIVATE_KEY", privateKey)
	t.Setenv("VAPID_PUBLIC_KEY", publicKey)
	t.Setenv("VAPID_CONTACT_EMAIL", "test@example.com")
	auth := base64.RawURLEncoding.EncodeToString(make([]byte, 16))

	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	var requests []string
	http.DefaultTransport = pushTestTransport(func(req *http.Request) (*http.Response, error) {
		endpoint := req.URL.String()
		requests = append(requests, endpoint)
		status := http.StatusServiceUnavailable
		if endpoint == expiredEndpoint {
			status = http.StatusGone
		}
		return &http.Response{StatusCode: status, Body: http.NoBody}, nil
	})

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	service := NewService(nil, NewStore(db))

	expectSubscriptions := func(endpoints ...string) {
		t.Helper()
		mock.ExpectQuery(`SELECT COALESCE.*FROM user_push_notifications`).
			WithArgs(userID).
			WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))
		rows := sqlmock.NewRows([]string{"endpoint", "p256dh", "auth"})
		for _, endpoint := range endpoints {
			rows.AddRow(endpoint, publicKey, auth)
		}
		mock.ExpectQuery(`SELECT endpoint, p256dh, auth FROM push_subscriptions`).
			WithArgs(userID).WillReturnRows(rows)
	}

	expectSubscriptions(expiredEndpoint, otherEndpoint)
	mock.ExpectExec(`DELETE FROM push_subscriptions WHERE user_id = \$1 AND endpoint = \$2 AND p256dh = \$3 AND auth = \$4`).
		WithArgs(userID, expiredEndpoint, publicKey, auth).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectSubscriptions(otherEndpoint)

	for attempt := 1; attempt <= 2; attempt++ {
		sentAt, err := service.SendPushToUser(t.Context(), "band-1", userID, models.PushEventCreated, "event-1")
		if err == nil || !strings.Contains(err.Error(), "HTTP 503") || strings.Contains(err.Error(), "HTTP 410") {
			t.Errorf("dispatch %d error = %v; want only the HTTP 503 failure", attempt, err)
		}
		if !sentAt.IsZero() {
			t.Errorf("dispatch %d reports delivery at %v", attempt, sentAt)
		}
	}
	if want := []string{expiredEndpoint, otherEndpoint, otherEndpoint}; !slices.Equal(requests, want) {
		t.Errorf("requests = %v; want %v", requests, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type pushTestTransport func(*http.Request) (*http.Response, error)

func (transport pushTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	return transport(req)
}
