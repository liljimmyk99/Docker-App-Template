# AGENTS.md — /backend

Read the root `AGENTS.md` first. This file adds rules specific to the Go API.

## Stack

- Go, SQLite in WAL mode (`modernc.org/sqlite`, no CGO), single API process.
- REST/JSON implementing the spec in `/api`. The spec is the contract; change it first.
- Standard library `net/http` routing (oapi-codegen's `std-http-server`; no chi or echo); handlers generated from the spec with `oapi-codegen` (strict server), pinned as a `tool` in `go.mod`.
- Runs in Docker on distroless (`Dockerfile`); the SQLite file lives on a mounted volume.

## Layout

```
cmd/api/            main.go: wiring only; subcommands serve | migrate | healthcheck | backup now
internal/api/       generated from /api/openapi.yaml (never edit openapi.gen.go); generate.go + oapi-codegen.yaml drive it
internal/config/    environment settings (PORT, DB_PATH, LOG_LEVEL, BACKUP_DIR, APP_TEST_MODE)
internal/logging/   the redacting JSON logger
internal/http/      Server (one method per operation), errors, request limits
internal/store/     all SQL; the only package that touches the database; Open, Migrate, NewTestDB
internal/backup/    nightly VACUUM INTO snapshots
migrations/         numbered SQL migrations, embedded into the binary
```

Add as the app grows (both existing apps have these): `internal/auth/` (argon2id passwords, session middleware), `internal/ratelimit/` (token buckets, sign-in lock-out), `internal/clientip/` (the rightmost X-Forwarded-For), `internal/domain/` (core types and rules: no HTTP, no SQL), and `cmd/api/user.go` (`api user add|set-password`).

## Files

- `Dockerfile` — two stages: build a static binary, copy it onto distroless as uid 65532. `.dockerignore` keeps tests and `.git` out.
- `Makefile` — `generate`, `check-generate`, `test`, `run` (the API alone, natively).
- `go.mod` / `go.sum` — the module is `github.com/liljimmyk99/template-app/backend` (renamed by `scripts/new-app.sh`).

## Rules

- **Tenancy:** every query in `internal/store` that touches user data takes the authenticated `user_id` and filters on it. Composite foreign keys `(x_id, user_id)` stop a row from referencing another user's row. Add a tenancy test for every new query.
- **Integers, not floats,** for money and quantities (root §9).
- **Dates** are `YYYY-MM-DD` text with no time zone, from the client's local date when it matters. Never derive a calendar date from a UTC timestamp.
- **Migrations:** a new numbered file per change (`NNNN_name.sql`); never edit an applied one. They run on startup before the server listens; a failure stops the API. `STRICT` tables.
- **Handlers are thin:** typed request in, store or domain call, typed response out. All SQL lives in `internal/store`.
- **Errors** use the `Error` body defined in `/api` and never leak internals. Log the error's type (`errType`), never its text.
- **Logging:** never log passwords, tokens or user content. Log event types and ids only. Add your domain's sensitive field names to `internal/logging`.
- **Config** comes from environment variables. Never commit secrets. Test-only relaxations require `APP_TEST_MODE=1`.
- **Network:** the API listens on plain HTTP inside the Compose network; TLS is the proxy's job. Never trust identity headers from a proxy or Tailscale.
- **Archive, don't delete** rows that history depends on; reject the delete with a `409` and a clear code.

## Testing

- Use a temporary SQLite database per test (`store.NewTestDB`); do not mock the store.
- Test handlers through the real router (`NewRouter` + `httptest`), as `internal/http/server_test.go` does.
- **PR suite budget:** `go vet ./...` and `go test ./...` together stay well under a minute, so the whole PR check fits in 2 minutes. Anything slow goes behind a build tag and runs at the milestone gate.
- Cover: tenancy isolation on every query, every error code a route can return, migrations from zero.

## Generated API code

`internal/api/openapi.gen.go` is generated from `/api/openapi.yaml`. Run `make generate`; CI's `make check-generate` fails if it is stale. Never edit it by hand.

## Backups

`internal/backup` takes a `VACUUM INTO` snapshot into `BACKUP_DIR` every night at 03:00 UTC (and on start if the newest is over a day old), keeping 14. `api backup now` takes one by hand. Restore steps are in `docs/backups.md`.
