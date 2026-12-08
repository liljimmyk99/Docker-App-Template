# AGENTS.md — /deploy

Read the root `AGENTS.md` first. This folder holds what a reverse proxy needs to serve the app.

- `template-app.caddy` is the body of the app's site block: security headers and CSP, HSTS, `no-store` on the API, a body-size backstop, a log format that drops tokens and query strings, and the reverse proxy to the web container. It is imported in three places, so it is the **only** place these live:
  1. the Linux server's **shared host proxy** (`template-app.<host> { import …/deploy/template-app.caddy }`, with `APP_UPSTREAM` left at its `127.0.0.1:8180` default),
  2. the stack's **own proxy** (`Caddyfile`, used by `docker-compose.proxy.yml` for a standalone server or LAN testing),
  3. the **e2e stack** (`e2e/Caddyfile`), so a header change is tested by `e2e/tests/smoke.spec.ts`.
- `Caddyfile` is the standalone proxy's whole config: global options (ACME email, `default_sni` for LAN clients that connect by IP, timeouts) and one site for `{$DOMAIN}`.
- `no-certs/` is an empty folder mounted at `/certs` when `TLS_DIR` is unset, so `import /certs/*.caddy` matches nothing.
- A header or CSP change must update `docs/security.md` in the same change. The CSP allows only `'self'` (plus `data:` images); a new origin means changing the policy here, on purpose.
- `scripts/new-app.sh` renames `template-app.caddy` to `<slug>.caddy` and updates every reference.
