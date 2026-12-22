package analytics

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/posthog/posthog-go/v2"
)

var (
	mu     sync.RWMutex
	client posthog.Client
)

// Init builds the single process-wide PostHog client from the environment.
// Call it once from main at startup and Close it on shutdown. When
// POSTHOG_PROJECT_TOKEN is missing the app keeps running without analytics.
func Init() error {
	projectToken := strings.TrimSpace(os.Getenv("POSTHOG_PROJECT_TOKEN"))
	if projectToken == "" {
		if strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) != "production" {
			slog.Warn("POSTHOG_PROJECT_TOKEN variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once POSTHOG_PROJECT_TOKEN is configured")
		}
		return nil
	}

	host := strings.TrimSpace(os.Getenv("POSTHOG_HOST"))
	if host == "" {
		host = "https://us.i.posthog.com"
	}

	c, err := posthog.NewWithConfig(projectToken, posthog.Config{
		Endpoint: host,
	})
	if err != nil {
		return err
	}

	mu.Lock()
	client = c
	mu.Unlock()

	// Log export problems must never stop the app from booting.
	if err := initLogs(projectToken, host); err != nil {
		slog.Warn("unable to initialize PostHog log export", "error", err)
	}
	return nil
}

// Client returns the shared PostHog client, or nil when PostHog is not
// configured. Callers must check for nil before using it.
func Client() posthog.Client {
	mu.RLock()
	defer mu.RUnlock()
	return client
}

// WrapSlogHandler wraps next so that every slog record at warning level or
// above (including the panics logged by the recover middleware) is reported to
// PostHog error tracking. It is the single place uncaught errors are captured.
// distinctID resolves the stable user ID for a record; when it returns an
// empty string the record is not sent. When PostHog is not configured, next is
// returned unchanged.
func WrapSlogHandler(next slog.Handler, distinctID func(ctx context.Context) string) slog.Handler {
	c := Client()
	if c == nil {
		return next
	}
	return posthog.NewSlogCaptureHandler(next, c,
		posthog.WithDistinctIDFn(func(ctx context.Context, _ slog.Record) string {
			return distinctID(ctx)
		}),
	)
}

type distinctIDKey struct{}

// WithDistinctID returns a context that carries the signed-in user's stable
// distinct id (the app's users.user_id UUID). The Go SDK has no request
// context API, so every capture inside a request must read the id back with
// DistinctID and set it as DistinctId itself.
func WithDistinctID(ctx context.Context, distinctID string) context.Context {
	if distinctID == "" {
		return ctx
	}
	return context.WithValue(ctx, distinctIDKey{}, distinctID)
}

// DistinctID returns the signed-in user's distinct id from the request
// context, or "" when the request is not authenticated.
func DistinctID(ctx context.Context) string {
	id, _ := ctx.Value(distinctIDKey{}).(string)
	return id
}

// IdentifyUser attaches person properties (email, name, ...) to a stable
// distinct id. It is a no-op when PostHog is not configured or the id is empty.
func IdentifyUser(distinctID string, personProps map[string]any) {
	c := Client()
	if c == nil || distinctID == "" {
		return
	}
	props := posthog.NewProperties()
	for k, v := range personProps {
		props.Set(k, v)
	}
	if err := c.Enqueue(posthog.Identify{
		DistinctId: distinctID,
		Properties: props,
	}); err != nil {
		slog.Warn("unable to enqueue PostHog identify", "error", err)
	}
}

// Capture records an event for the signed-in user carried by ctx (see
// WithDistinctID). It is a no-op when PostHog is not configured or the
// request is not authenticated. Never put PII in props.
func Capture(ctx context.Context, event string, props map[string]any) {
	CaptureFor(DistinctID(ctx), event, props)
}

// CaptureFor records an event for an explicit distinct id, for call paths
// that have no request context. It is a no-op when PostHog is not configured
// or the id is empty. Never put PII in props.
func CaptureFor(distinctID, event string, props map[string]any) {
	c := Client()
	if c == nil || distinctID == "" {
		return
	}
	properties := posthog.NewProperties()
	for k, v := range props {
		properties.Set(k, v)
	}
	if err := c.Enqueue(posthog.Capture{
		DistinctId: distinctID,
		Event:      event,
		Properties: properties,
	}); err != nil {
		slog.Warn("unable to enqueue PostHog event", "event", event, "error", err)
	}
}

// Close flushes queued events and shuts the client down.
func Close() error {
	if err := shutdownLogs(); err != nil {
		slog.Warn("error flushing PostHog logs", "error", err)
	}

	mu.Lock()
	c := client
	client = nil
	mu.Unlock()
	if c == nil {
		return nil
	}
	return c.Close()
}
