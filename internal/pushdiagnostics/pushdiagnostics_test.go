package pushdiagnostics

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestEndpointID(t *testing.T) {
	if got := EndpointID("abc"); got != "ba7816bf8f01cfea" {
		t.Fatalf("EndpointID = %q, want truncated SHA-256", got)
	}
	if EndpointID("") != "" {
		t.Fatal("empty endpoint should have no identifier")
	}
}

func TestLogOptIn(t *testing.T) {
	var output bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	t.Setenv("PUSH_PRESENCE_DIAGNOSTICS", "")
	Log("hidden heartbeat")
	if output.Len() != 0 {
		t.Fatal("diagnostics should be disabled by default")
	}
	t.Setenv("PUSH_PRESENCE_DIAGNOSTICS", "true")
	Log("visible heartbeat", "endpoint_id", EndpointID("abc"))
	if !strings.Contains(output.String(), "endpoint_id=ba7816bf8f01cfea") {
		t.Fatalf("missing correlation identifier: %s", output.String())
	}
}
