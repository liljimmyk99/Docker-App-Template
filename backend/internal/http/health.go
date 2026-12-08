// health.go: GET /healthz, the liveness check Docker and the proxies use.

package http

import (
	"context"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/api"
)

// Pinger checks that the database is reachable (*sql.DB satisfies it).
type Pinger interface {
	PingContext(ctx context.Context) error
}

// GetHealth implements GET /healthz: 200 when the database answers, 503
// "degraded" when it doesn't. Docker's health check (`/api healthcheck`) and
// the proxies use it, so it must stay cheap and need no auth.
func (s *Server) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	h := api.Health{
		Status:        api.HealthStatusOk,
		Version:       s.version,
		UptimeSeconds: int(s.now().Sub(s.start).Seconds()),
	}
	if s.db != nil {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := s.db.PingContext(ctx); err != nil {
			h.Status = api.HealthStatusDegraded
			return api.GetHealth503JSONResponse(h), nil
		}
	}
	return api.GetHealth200JSONResponse(h), nil
}
