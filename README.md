# Template App

<!-- TODO(new-app): replace this intro with one paragraph about the app. -->

A template for self-hosted apps: a Go + SQLite API, a React web app, optional native iOS and macOS apps, one OpenAPI contract between them, all run with Docker Compose. It is the shared shape of Penny-Pincher and Plate-Pusher, with no domain code, so a new app starts with CI, security hardening, deployment and phone testing already working.

Requirements, scope and decisions live in [AGENTS.md](AGENTS.md); each folder has its own `AGENTS.md`.

## Start a new app from this template

```bash
cp -R Docker-App-Template My-App && cd My-App   # or "Use this template" on GitHub
scripts/new-app.sh "My App"                     # renames everything, starts a fresh git history
grep -rn "TODO(new-app)" .                      # what still needs a decision
make generate && make check                     # everything still green
```

Then fill in `AGENTS.md` §1 (purpose), §5–7 (domain, use cases, scope) and the milestones, and replace `GET /v1/ping` with your first real route.

## Layout

| Folder | What |
|---|---|
| `backend/` | Go API, SQLite migrations, Dockerfile |
| `web/` | React app (Vite, shadcn/ui, Tailwind CSS v4), served by Caddy |
| `api/` | OpenAPI spec: the contract every client generates code from |
| `mobile/` | iOS app (SwiftUI + Tuist), when there is one |
| `desktop/` | macOS app (SwiftUI + Tuist), when there is one |
| `e2e/` | Playwright suite on the Docker stack (milestone gates) |
| `deploy/` | the Caddy site block (headers, CSP) and the standalone proxy config |
| `docs/` | running locally, LAN testing, deploying, security, backups |
| `scripts/` | `web.sh` (run it), `new-app.sh` (start a new app) |

## Run it

```bash
scripts/web.sh            # native: API + Vite with hot reload → http://localhost:5173
scripts/web.sh --docker   # the Docker stack → http://127.0.0.1:8180
scripts/web.sh --lan      # HTTPS on your LAN, for testing on a phone
```

More in [docs/running-locally.md](docs/running-locally.md) and [docs/lan-testing.md](docs/lan-testing.md).

## Deploy it

On the Linux server, pick a layout with `COMPOSE_FILE` in `.env`: behind the server's shared host proxy, or standalone with the stack's own Caddy (Let's Encrypt or a tailnet certificate). Data and secrets live on the encrypted `/srv` volume. Step by step: [docs/deploying.md](docs/deploying.md).

| Compose file | Adds |
|---|---|
| `docker-compose.yml` | api + web, on `127.0.0.1` only |
| `docker-compose.prod.yml` | the server's `/srv` layout |
| `docker-compose.proxy.yml` | the stack's own HTTPS proxy |
| `docker-compose.lan.yml` | the proxy on LAN addresses with Caddy's internal CA |

## Checks

```bash
make check        # the PR checks: spec lint, Go vet and tests, web lint, types and tests, generated code
make generate     # after changing api/openapi.yaml
make scan         # dependency vulnerability scans
```

```bash
cd e2e && npm ci && npx playwright install chromium && npm test   # the milestone gate
```

CI (`.github/workflows/ci.yml`) runs the PR checks, Docker builds and security scans on every pull request, in under 2 minutes; `e2e.yml` runs the Playwright gate on demand and on `master`. Dependabot opens weekly update PRs.
