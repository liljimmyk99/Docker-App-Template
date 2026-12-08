// ping.go: GET /v1/ping, the template's example route (replace it).

package http

import (
	"context"
	"unicode/utf8"

	"github.com/liljimmyk99/template-app/backend/internal/api"
)

// GetPing implements GET /v1/ping, the template's example route: it shows a
// query parameter, validation the spec describes but the generated code
// doesn't enforce (length), a typed 400, and a typed 200.
// TODO(new-app): delete it (and its spec entry, test and web usage) once
// your first real route exists.
func (s *Server) GetPing(_ context.Context, req api.GetPingRequestObject) (api.GetPingResponseObject, error) {
	name := "world"
	if req.Params.Name != nil {
		name = *req.Params.Name
		if n := utf8.RuneCountInString(name); n < 1 || n > 64 {
			return api.GetPing400JSONResponse{InvalidRequestJSONResponse: api.InvalidRequestJSONResponse(fieldError("name", "must be 1 to 64 characters"))}, nil
		}
	}
	return api.GetPing200JSONResponse{
		Message:    "Hello, " + name + "!",
		ServerTime: s.now().UTC(),
	}, nil
}
