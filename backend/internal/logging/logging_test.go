// logging_test.go: the redaction safety net and the server error log.

package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// Sensitive attributes are blanked, including inside groups; others pass through.
func TestRedacts(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "info")
	l.Info("event", "token", "abc123", "user_id", "u1", slog.Group("req", "password", "hunter2", "path", "/v1/x"))
	out := buf.String()
	for _, leaked := range []string{"abc123", "hunter2"} {
		if strings.Contains(out, leaked) {
			t.Fatalf("leaked %q: %s", leaked, out)
		}
	}
	for _, kept := range []string{`"user_id":"u1"`, `"path":"/v1/x"`} {
		if !strings.Contains(out, kept) {
			t.Fatalf("missing %s: %s", kept, out)
		}
	}
}

// The server's free-text error lines are reduced to a kind.
func TestServerErrorLogDropsText(t *testing.T) {
	var buf bytes.Buffer
	ServerErrorLog(New(&buf, "info")).Print("http: panic serving 1.2.3.4: secret value")
	if strings.Contains(buf.String(), "secret value") || !strings.Contains(buf.String(), `"kind":"panic"`) {
		t.Fatal(buf.String())
	}
}
