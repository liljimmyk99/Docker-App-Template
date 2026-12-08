// limits.go: request limits applied to every route (body size cap, write deadline).

package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/api"
)

// maxBody caps every request body (root AGENTS.md §8, docs/security.md). The
// proxy's own cap (deploy/template-app.caddy) is higher, so the API's JSON 413
// is what clients normally see. Raise it per route (e.g. a file upload) only
// on purpose, the way Plate-Pusher's bodyLimit does for imports.
const maxBody int64 = 1 << 20 // 1 MiB

// writeTimeout is the write deadline for a response. Set per request rather
// than as a server-wide WriteTimeout, so a future streaming route (a download,
// server-sent events) can clear it. A var so tests can shorten it.
var writeTimeout = 30 * time.Second

// limits runs before everything else: it sets the write deadline and rejects
// oversized bodies, early by Content-Length and late (while reading) through
// MaxBytesReader.
//
// Rate limiting is not in the template. Add it before the first deploy with a
// sign-in route: per client IP before auth, per user after (Penny-Pincher's
// and Plate-Pusher's internal/ratelimit and limits.go).
func limits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Errors ignored: httptest recorders don't support deadlines.
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(writeTimeout))
		if r.ContentLength > maxBody {
			writeTooLarge(w)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// writeTooLarge answers 413 with the Error body and closes the connection,
// since the rest of the body is never read.
func writeTooLarge(w http.ResponseWriter) {
	w.Header().Set("Connection", "close")
	writeError(w, http.StatusRequestEntityTooLarge, api.ErrorErrorCodeRequestTooLarge, "The request is too large.")
}

// isTooLarge reports whether reading the body hit the MaxBytesReader cap
// (a body sent without Content-Length, or one that lied about it).
func isTooLarge(err error) bool {
	var mbe *http.MaxBytesError
	return errors.As(err, &mbe)
}
