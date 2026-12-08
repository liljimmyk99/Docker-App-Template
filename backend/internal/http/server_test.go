// server_test.go: handler tests through the real router on a temporary database.

package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/api"
	"github.com/liljimmyk99/template-app/backend/internal/store"
)

// pinger is a fake database for /healthz.
type pinger struct{ err error }

func (p pinger) PingContext(context.Context) error { return p.err }

// router builds the real router on a temporary database with a clock that
// moves 5 seconds per call.
func router(t *testing.T, db Pinger) http.Handler {
	t.Helper()
	clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return NewRouter(Deps{
		Version: "1.2.3",
		DB:      db,
		Data:    store.NewTestDB(t),
		Now:     func() time.Time { c := clock; clock = clock.Add(5 * time.Second); return c },
	})
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return v
}

func TestHealthOK(t *testing.T) {
	rec := do(t, router(t, pinger{}), "GET", "/healthz", "")
	b := decode[api.Health](t, rec)
	if rec.Code != http.StatusOK || b.Status != "ok" || b.Version != "1.2.3" || b.UptimeSeconds != 5 {
		t.Fatalf("%d %+v", rec.Code, b)
	}
}

func TestHealthDegraded(t *testing.T) {
	rec := do(t, router(t, pinger{errors.New("down")}), "GET", "/healthz", "")
	if b := decode[api.Health](t, rec); rec.Code != http.StatusServiceUnavailable || b.Status != "degraded" {
		t.Fatalf("%d %+v", rec.Code, b)
	}
}

func TestPing(t *testing.T) {
	h := router(t, nil)
	rec := do(t, h, "GET", "/v1/ping", "")
	if p := decode[api.Ping](t, rec); rec.Code != 200 || p.Message != "Hello, world!" || p.ServerTime.IsZero() {
		t.Fatalf("%d %+v", rec.Code, p)
	}
	rec = do(t, h, "GET", "/v1/ping?name=Ada", "")
	if p := decode[api.Ping](t, rec); p.Message != "Hello, Ada!" {
		t.Fatalf("%+v", p)
	}
}

func TestPingRejectsLongName(t *testing.T) {
	rec := do(t, router(t, nil), "GET", "/v1/ping?name="+strings.Repeat("x", 65), "")
	e := decode[api.Error](t, rec)
	if rec.Code != 400 || e.Error.Code != api.ErrorErrorCodeInvalidRequest || e.Error.Details == nil {
		t.Fatalf("%d %+v", rec.Code, e)
	}
}

// Unknown paths get the spec's Error body, not plain text.
func TestUnknownPathIsJSON404(t *testing.T) {
	rec := do(t, router(t, nil), "GET", "/v1/nope", "")
	if e := decode[api.Error](t, rec); rec.Code != 404 || e.Error.Code != api.ErrorErrorCodeNotFound {
		t.Fatalf("%d %+v", rec.Code, e)
	}
}

// Bodies over 1 MiB are refused before any handler runs.
func TestBodyTooLarge(t *testing.T) {
	rec := do(t, router(t, nil), "POST", "/v1/ping", strings.Repeat("x", int(maxBody)+1))
	if e := decode[api.Error](t, rec); rec.Code != 413 || e.Error.Code != api.ErrorErrorCodeRequestTooLarge {
		t.Fatalf("%d %+v", rec.Code, e)
	}
}
