package analytics

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

const logServiceName = "bandplan"

var (
	logMu       sync.RWMutex
	logProvider *sdklog.LoggerProvider
	logger      *slog.Logger
)

// initLogs sets up OTLP log export to PostHog Logs. It builds a dedicated
// LoggerProvider that is NOT registered globally and is NOT attached to
// slog's default logger, so only lines written through Logger() are exported.
// It reuses POSTHOG_PROJECT_TOKEN and POSTHOG_HOST; without a token it is a
// no-op. Exporting is asynchronous (batch processor), so it never delays boot.
func initLogs(projectToken, host string) error {
	ctx := context.Background()

	exporter, err := otlploghttp.New(ctx,
		otlploghttp.WithEndpointURL(strings.TrimRight(host, "/")+"/i/v1/logs"),
		otlploghttp.WithHeaders(map[string]string{
			"Authorization": "Bearer " + projectToken,
		}),
	)
	if err != nil {
		return err
	}

	environment := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(
			attribute.String("service.name", logServiceName),
			attribute.String("deployment.environment", environment),
		),
	)
	if err != nil {
		return err
	}

	provider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)

	logMu.Lock()
	logProvider = provider
	logger = otelslog.NewLogger(logServiceName, otelslog.WithLoggerProvider(provider))
	logMu.Unlock()
	return nil
}

// Logger returns the dedicated logger whose records are exported to PostHog
// Logs. When PostHog is not configured it returns a logger that discards
// everything, so callers never need a nil check. Never log secrets, request
// bodies or PII; identify the user with the "posthogDistinctId" attribute.
func Logger() *slog.Logger {
	logMu.RLock()
	defer logMu.RUnlock()
	if logger == nil {
		return slog.New(slog.DiscardHandler)
	}
	return logger
}

// shutdownLogs flushes pending log records with a short timeout.
func shutdownLogs() error {
	logMu.Lock()
	provider := logProvider
	logProvider = nil
	logger = nil
	logMu.Unlock()
	if provider == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return provider.Shutdown(ctx)
}
