// Package logging builds the structured JSON logger every package uses (via
// slog's default). Logs go to stdout, where Docker keeps and rotates them.
//
// Rule (root AGENTS.md §8): passwords, tokens and user content never reach a
// log. Log event types, ids and error *types*, never values. A redacting
// handler blanks any attribute whose key looks sensitive, as a safety net,
// not as permission to log carelessly.
package logging

import (
	"context"
	"io"
	"log"
	"log/slog"
	"strings"
)

// sensitive key fragments. An attribute whose key contains one is logged as
// "[redacted]". TODO(new-app): add your domain's sensitive field names.
var sensitive = []string{"token", "authorization", "cookie", "password", "secret", "username", "user_agent", "email", "note", "name"}

func isSensitive(key string) bool {
	k := strings.ToLower(key)
	for _, s := range sensitive {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// redactHandler wraps another handler and redacts attributes on the way through.
type redactHandler struct{ slog.Handler }

func (h redactHandler) Handle(ctx context.Context, r slog.Record) error {
	nr := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		nr.AddAttrs(redact(a))
		return true
	})
	return h.Handler.Handle(ctx, nr)
}

func (h redactHandler) WithAttrs(as []slog.Attr) slog.Handler {
	out := make([]slog.Attr, len(as))
	for i, a := range as {
		out[i] = redact(a)
	}
	return redactHandler{h.Handler.WithAttrs(out)}
}

func (h redactHandler) WithGroup(n string) slog.Handler { return redactHandler{h.Handler.WithGroup(n)} }

// redact blanks a sensitive attribute, and looks inside groups (slog.Group
// and LogValuers that resolve to one) so nesting can't hide a value.
func redact(a slog.Attr) slog.Attr {
	if isSensitive(a.Key) {
		return slog.String(a.Key, "[redacted]")
	}
	v := a.Value.Resolve()
	if v.Kind() != slog.KindGroup {
		return slog.Attr{Key: a.Key, Value: v}
	}
	in := v.Group()
	out := make([]slog.Attr, len(in))
	for i, g := range in {
		out[i] = redact(g)
	}
	return slog.Attr{Key: a.Key, Value: slog.GroupValue(out...)}
}

// New returns a JSON logger at the given level (debug|info|warn|error).
func New(w io.Writer, level string) *slog.Logger {
	var l slog.Level
	_ = l.UnmarshalText([]byte(level))
	return slog.New(redactHandler{slog.NewJSONHandler(w, &slog.HandlerOptions{Level: l})})
}

// ServerErrorLog is the http.Server's ErrorLog. The standard library writes
// free text there (a panic's value, a client's TLS error), which no key-based
// redaction can check, so the text is dropped: each line is logged as
// "http server error" with only its kind.
func ServerErrorLog(l *slog.Logger) *log.Logger {
	return log.New(serverErrorWriter{l}, "", 0)
}

type serverErrorWriter struct{ l *slog.Logger }

func (w serverErrorWriter) Write(p []byte) (int, error) {
	kind := "other"
	switch s := string(p); {
	case strings.Contains(s, "panic serving"):
		kind = "panic"
	case strings.Contains(s, "TLS handshake"):
		kind = "tls_handshake"
	case strings.Contains(s, "Accept error"):
		kind = "accept"
	case strings.Contains(s, "superfluous response.WriteHeader"):
		kind = "superfluous_write_header"
	}
	w.l.Warn("http server error", "kind", kind)
	return len(p), nil
}
