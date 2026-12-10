// Package pushdiagnostics provides opt-in, endpoint-safe push tracing.
package pushdiagnostics

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
)

// EndpointID must match the truncated SHA-256 used by the browser diagnostics.
func EndpointID(endpoint string) string {
	if endpoint == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:8])
}

// Log avoids heartbeat noise unless diagnostics have explicitly been enabled.
func Log(message string, args ...any) {
	if os.Getenv("PUSH_PRESENCE_DIAGNOSTICS") == "true" {
		slog.Info(message, args...)
	}
}
