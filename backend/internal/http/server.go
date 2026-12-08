// Package http is the API's HTTP layer: the Server type implements the
// interface generated from /api/openapi.yaml (internal/api), one method per
// operation, and NewRouter wires it to the standard library's router with the
// shared error handling and request limits.
//
// Handlers stay thin: read the typed request, call internal/store (all SQL)
// or internal/domain (rules), return the typed response. They never write
// JSON by hand except through writeError.
package http

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/api"
)

// Server implements api.StrictServerInterface. Adding an operation to the spec
// and running `make generate` makes this fail to compile until the new method
// exists, so the spec and the handlers can't drift apart.
type Server struct {
	version string
	db      Pinger
	data    *sql.DB
	now     func() time.Time
	start   time.Time
}

// Deps are the router's dependencies, injected by main (and by tests).
type Deps struct {
	// Version is reported by /healthz.
	Version string
	// DB is pinged by /healthz; nil skips the check.
	DB Pinger
	// Data is the database the store queries.
	Data *sql.DB
	// Now is the clock; nil means time.Now. Tests pass a fixed one.
	Now func() time.Time
}

// Compile-time check that Server implements every operation in the spec.
var _ api.StrictServerInterface = (*Server)(nil)

// NewRouter builds the API's http.Handler.
//
// Order, outermost first: limits (deadlines, body cap) → generated router
// (path + params) → strict handler (typed request/response) → Server method.
func NewRouter(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	s := &Server{version: d.Version, db: d.DB, data: d.Data, now: d.Now, start: d.Now()}

	strict := api.NewStrictHandlerWithOptions(s, nil, api.StrictHTTPServerOptions{
		// A body that doesn't decode into the request type.
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if isTooLarge(err) {
				writeTooLarge(w)
				return
			}
			writeError(w, http.StatusBadRequest, api.ErrorErrorCodeInvalidRequest, "The request is malformed.")
		},
		// A handler returned an error instead of a typed response.
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if isTooLarge(err) {
				writeTooLarge(w)
				return
			}
			// Never log the error's text: it may carry user data.
			slog.Error("handler failed", "err_type", errType(err))
			writeError(w, http.StatusInternalServerError, api.ErrorErrorCodeInternal, "Something went wrong.")
		},
	})
	mux := api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		// A path or query parameter that doesn't parse.
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeError(w, http.StatusBadRequest, api.ErrorErrorCodeInvalidRequest, "The request is malformed.")
		},
	})
	return limits(notFoundJSON(mux))
}

// notFoundJSON answers unknown paths with the spec's Error body instead of the
// standard library's plain-text 404, so clients only ever parse one shape.
func notFoundJSON(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sm, ok := mux.(*http.ServeMux); ok {
			if _, pattern := sm.Handler(r); pattern == "" {
				writeError(w, http.StatusNotFound, api.ErrorErrorCodeNotFound, "Not found.")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
