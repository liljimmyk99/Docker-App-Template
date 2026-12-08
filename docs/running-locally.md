# Running locally

Three ways to run the app on your own machine. All of them are started by `scripts/web.sh`.

| Command | What runs | Open | Data |
|---|---|---|---|
| `scripts/web.sh` | the Go API natively + Vite (hot reload) | http://localhost:5173 | `.local/dev.db` |
| `scripts/web.sh --docker` | the Compose stack (the server's images) | http://127.0.0.1:8180 | the `api-data` volume |
| `scripts/web.sh --lan` | the stack + its own HTTPS proxy on your LAN addresses | https://localhost:8443 and the printed LAN addresses | the `api-data` volume |

The third is for phones; see [lan-testing.md](lan-testing.md).

## Requirements

- Go (`brew install go`), Node 24+ (`brew install node`), and Docker Desktop for the Docker modes.

## Native (day-to-day development)

```bash
scripts/web.sh
```

It builds the API into `.local/api`, generates the web app's API types from `api/openapi.yaml`, starts the API on `:8080` (migrations run on start) and Vite on `:5173`, which proxies `/v1` and `/healthz` to the API. Edit React code and the page reloads; edit Go code and re-run the script. Ctrl-C stops both.

- Another API on 8080? `API_PORT=8091 scripts/web.sh`.
- Start over: delete `.local/dev.db`.
- API alone: `make -C backend run`. Web alone (API already running): `cd web && npm run dev`.

## Docker (the same images as the server)

```bash
cp .env.example .env    # optional: every value has a default
scripts/web.sh --docker # or: docker compose up -d --build --wait
```

- `docker compose logs -f api` follows the API's JSON logs.
- `docker compose exec api /api backup now` takes a backup into the `api-backups` volume.
- `docker compose down` stops it; `docker compose down -v` also deletes the data.

## Checks

```bash
make check      # what CI runs on every PR
make generate   # after editing api/openapi.yaml
```

The end-to-end suite runs on its own copy of the stack (port 18443), so it never touches this data:

```bash
cd e2e && npm ci && npx playwright install chromium && npm test
```
