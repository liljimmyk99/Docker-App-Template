# AGENTS.md — /api

Read the root `AGENTS.md` first. This folder holds the OpenAPI spec (`openapi.yaml`, OpenAPI 3.1), the single contract between the backend and every client (web, mobile, desktop).

## Files

- `openapi.yaml` — the spec. Its `info.description` holds the conventions below in short, for anyone reading the spec alone.
- `redocly.yaml` — lint config (`recommended-strict`: warnings fail too).
- `.redocly.lint-ignore.yaml` — intentional lint exceptions, each with a comment saying why.

## Rules

- **Spec first:** any change to request/response shapes starts here. Then the backend, then the clients, ideally in one commit.
- Keep the spec valid and the only source of truth; clients generate their types from it, never hand-write them.
- Lint with `make api-lint` (or `npx @redocly/cli lint` from this folder). It must pass with no errors or warnings.
- Version routes under `/v1`. `/healthz` is the only unversioned route.

## Codegen (spec → backend → clients)

1. Edit `openapi.yaml` and lint it.
2. Run `make generate` from the repo root. It writes `backend/internal/api/openapi.gen.go` (oapi-codegen, pinned as a `tool` in `backend/go.mod`) and `web/src/api/schema.gen.ts` (openapi-typescript). Never edit generated files.
3. Implement the backend: `internal/http.Server` implements the generated `StrictServerInterface`; the build fails until every operation has a method.
4. Update the web app (and native apps) against the new types.
5. Commit the spec, the generated files and the code together. CI's freshness check (`make check-generate`) fails if generated code is stale.

## Conventions

- **Quantities:** integers in a stated unit (money in cents, weights in hundredths, durations in seconds). Never decimals or strings.
- **Dates:** calendar dates as `YYYY-MM-DD`, no time zone. Timestamps are RFC 3339 in UTC, read-only.
- **IDs:** opaque strings.
- **Auth** (once added): an opaque session token sent as a bearer token on every route except `/healthz` and `auth/login`. `user_id` is never accepted from the client. No route returns a password, hash or token hash.
- **Errors:** one `Error` body (`code`, `message`, optional `details`) on every route. Clients branch on `code`, never `message`. Add a code to the enum before any handler returns it.
- **Actions** are sub-paths (`POST …/{id}/archive`), not `:verb` suffixes, so the standard-library router can match them. Reorders are `PUT …/order` with every id once.
- **Limits:** any route can return `413 request_too_large` (and `429 rate_limited` once rate limits exist), described once in the spec's conventions.
- **Lists** return `{ "items": [...] }`, paginated where they grow without bound.
- **Derived numbers** (totals, stats) are computed by the API and returned read-only; clients never store them.

## Resources (v1)

<!-- TODO(new-app): list every resource and its routes as they are designed. -->

- `/healthz` (no auth): status, version, uptime.
- `GET /v1/ping`: the template's example route. TODO(new-app): remove once a real route exists.
