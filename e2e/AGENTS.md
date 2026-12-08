# AGENTS.md — /e2e

Read the root `AGENTS.md` first. This folder is the end-to-end suite: Playwright driving the real Docker stack. **It is the milestone testing gate** (root §9): a milestone is done only when its specs, and every earlier milestone's, pass.

## Running it

```
cd e2e
npm ci
npx playwright install chromium
npm test                 # builds + starts compose.yml, runs every spec, removes the stack
```

- `E2E_KEEP_STACK=1 npm test` leaves the stack running afterwards; `E2E_SKIP_STACK=1 npx playwright test …` reruns specs against it. `npm run stack:down` removes it and its data.
- `npm run report` opens the last HTML report.

## Files

| File | What |
|---|---|
| `package.json` | Playwright, axe, TypeScript; scripts `test`, `test:headed`, `report`, `stack:up`, `stack:down`, `typecheck` |
| `compose.yml` | the test stack: the real API and web images plus a test-only Caddy |
| `Caddyfile` | the test proxy: imports `deploy/template-app.caddy` on `localhost` and `template-app.localhost` |
| `playwright.config.ts` | one worker, `desktop` and `phone` projects, HTTPS errors ignored (internal CA) |
| `support/stack.ts` | `BASE_URL`, `compose()` and helpers for arranging data |
| `support/global-setup.ts`, `global-teardown.ts` | start and remove the stack around the run |
| `tests/*.spec.ts` | the specs |

## How it works

- Same API and web images as the root `docker-compose.yml`, behind a test-only Caddy that loads the app's site block from `/deploy` (the same headers and CSP production serves). Its own Compose project (`template-app-e2e`), port (18443) and volumes, so it never touches the dev stack or its data.
- No auth shortcuts (once sign-in exists): each test creates a **fresh user** with the real `api user add` CLI and a generated password, and signs in through the real screen.
- Tests drive the UI and check results through the API. They arrange data through the API where the UI isn't what's being tested.
- **Two projects:** `desktop` (1280×800) runs every test not tagged `@phone`; `phone` (an iPhone-sized viewport with touch) runs the ones tagged `@phone`.
- The stack answers on `https://localhost:18443` and `https://template-app.localhost:18443`; only the second gets HSTS.

## When it runs

- **Not on every PR** (PR checks must stay under 2 minutes; root §9).
- At each milestone gate, on demand (`workflow_dispatch` in `.github/workflows/e2e.yml`), and on pushes to `master`.

## Gate coverage

<!-- TODO(new-app): one row per milestone acceptance test as it is written. -->

| Milestone | Spec | Covers |
|---|---|---|
| M0 | `smoke.spec.ts` | page loads and reaches the API; `/healthz`; security headers and HSTS; axe; the phone layout |

### Manual checklist (each gate)

- Open the app on a real phone over the LAN (`scripts/web.sh --lan`, `docs/lan-testing.md`) and use the milestone's screens.
- Compare the built screens with the design (if any) at desktop and phone width.
- Restore a backup to a fresh stack (hardening milestone).
- Open the deployed app from a phone and a laptop with a valid certificate (deploy milestone).

## Rules

- Generic fixtures only: no real names or real data.
- Generate test credentials in the test; never use a real account or password.
- Every new screen gets an axe check.
