package realtime

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestPushPresenceDiagnosticResults(t *testing.T) {
	t.Setenv("PUSH_PRESENCE_DIAGNOSTICS", "true")
	var output bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	p := NewPushPresence()
	c := &Client{userID: "user", connectionID: "connection"}
	endpoint := "https://push.example/secret-subscription"
	assertLookup := func(wantActive bool, result string) {
		t.Helper()
		output.Reset()
		if got := p.IsActive("user", endpoint); got != wantActive {
			t.Fatalf("IsActive = %v, want %v", got, wantActive)
		}
		if !strings.Contains(output.String(), "result="+result) {
			t.Fatalf("missing result %q: %s", result, output.String())
		}
		if strings.Contains(output.String(), endpoint) {
			t.Fatal("logs leaked the raw endpoint")
		}
	}
	assertLookup(false, "missing")
	p.update(c, endpoint, true)
	assertLookup(true, "matched")
	if p.IsActive("other-user", endpoint) || p.IsActive("user", "other-endpoint") {
		t.Fatal("presence must match both user and endpoint")
	}
	p.update(c, endpoint, false)
	assertLookup(false, "missing")
	p.update(c, endpoint, true)
	entry := p.connections[c]
	entry.expiresAt = time.Now().Add(-time.Second)
	p.connections[c] = entry
	assertLookup(false, "expired")
	assertLookup(false, "missing")
	p.update(c, endpoint, true)
	p.remove(c)
	assertLookup(false, "missing")
}
