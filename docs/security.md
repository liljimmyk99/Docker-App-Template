# Security

Every security measure, where it lives, and what's still planned. **A change that adds, removes or weakens a measure updates this file in the same change** (root AGENTS.md §9).

## In place (from the template)

| Measure | Where | Checked by |
|---|---|---|
| HTTPS only; HSTS (1 year) on real hostnames, not on localhost | `deploy/template-app.caddy`, `deploy/Caddyfile` | `e2e/tests/smoke.spec.ts` |
| Content-Security-Policy: `'self'` only, no inline script or style, `frame-ancestors 'none'` | `deploy/template-app.caddy` | smoke spec |
| `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, COOP, CORP; `Server` and `Via` removed | `deploy/template-app.caddy` | smoke spec |
| API responses `Cache-Control: no-store` | `deploy/template-app.caddy` | smoke spec |
| Access logs drop query strings, `Authorization`, `Cookie`, `Referer`, `Set-Cookie` | `deploy/template-app.caddy` | review |
| Request bodies capped: 1 MiB at the API (JSON 413), 12 MiB at the proxy | `backend/internal/http/limits.go`, site block | `server_test.go` |
| Slow clients cut off: header 5–10 s, body 2 min, idle 2 min; per-request write deadline | `cmd/api/main.go`, `deploy/Caddyfile` | review |
| Containers: `no-new-privileges`, all capabilities dropped (proxy: `NET_BIND_SERVICE` only), read-only root filesystem, memory and pid limits, non-root users (API 65532, web 10001) | `docker-compose*.yml`, Dockerfiles | review |
| Ports bound to `127.0.0.1` unless a proxy is meant to be public | `docker-compose.yml`, `docker-compose.lan.yml` | review |
| Images pinned by digest; Dependabot weekly for Go, npm, Docker, Compose and Actions | Dockerfiles, `.github/dependabot.yml` | CI |
| `govulncheck`, `npm audit` (runtime deps), Trivy image scans fail CI on fixable HIGH/CRITICAL | `.github/workflows/ci.yml`, `.trivyignore.yaml` | CI |
| No source maps in the served build | `web/vite.config.ts` | review |
| Redacting JSON logger; handlers log error types, never error text | `backend/internal/logging` | `logging_test.go` |
| Data, `.env` and certificates on the encrypted `/srv` volume | `docker-compose.prod.yml`, `docs/deploying.md` | review |
| Test-only relaxations require `APP_TEST_MODE=1`, never set on the server | `backend/internal/config` | review |

## Planned (add with sign-in, M0)

<!-- TODO(new-app): move each row up as it lands. Penny-Pincher's and Plate-Pusher's docs/security.md describe the finished versions. -->

- Username and password sign-in: argon2id hashes, opaque session tokens (SHA-256 stored), 30-day sessions, revocation.
- Rate limits per client IP (before auth) and per user; sign-in limited per username with a lock-out after repeated failures; one generic `invalid_credentials` answer.
- Security events (auth failures, admin actions) logged with ids only.
- Client IP from the rightmost `X-Forwarded-For` entry set by our proxy; never trust identity headers.

## Accepted risks

<!-- One entry per .trivyignore.yaml finding, with its expiry date. -->

None.
