// errors.go: the shared Error body (api.Error) and helpers to build and write it.

package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/liljimmyk99/template-app/backend/internal/api"
)

// newError builds the shared error body defined in the OpenAPI spec
// (components/schemas/Error). Every error response uses it.
func newError(code api.ErrorErrorCode, message string) api.Error {
	var e api.Error
	e.Error.Code = code
	e.Error.Message = message
	return e
}

// fieldError builds a 400 invalid_request body naming the bad field, for
// validation the generated code doesn't do (lengths, ranges, formats).
func fieldError(field, issue string) api.Error {
	e := newError(api.ErrorErrorCodeInvalidRequest, "Invalid "+field+": "+issue+".")
	e.Error.Details = &[]struct {
		Field string `json:"field"`
		Issue string `json:"issue"`
	}{{Field: field, Issue: issue}}
	return e
}

// writeError writes the shared error body with the given status. Used outside
// the typed handlers (middleware, router errors); handlers return the typed
// 4xx response from the generated code instead.
func writeError(w http.ResponseWriter, status int, code api.ErrorErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(newError(code, message))
}

// errType names an error's Go type, the only thing about an error we log.
func errType(err error) string { return fmt.Sprintf("%T", err) }
