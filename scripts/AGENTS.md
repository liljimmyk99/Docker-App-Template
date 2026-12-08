# AGENTS.md — /scripts

Read the root `AGENTS.md` first. Bash scripts for running and setting up the app. Run them from anywhere; they find the repo root themselves.

- `web.sh` — run the app on this machine. Native (Go API + Vite with hot reload, data in `.local/dev.db`), `--docker` (the Compose stack on `127.0.0.1:8180`), or `--lan` (the stack plus its own HTTPS proxy on this machine's LAN addresses, for phones). `--help` prints the modes.
- `new-app.sh "Display Name" [--owner github-user]` — turns a copy of the template into a new app: replaces `Template App` / `template-app` (and the GitHub owner), renames `deploy/template-app.caddy`, refreshes lockfiles and starts a fresh git history.
- `lib.sh` — shared helpers (`say`, `die`, `need`, `build_api`, `start_api`, `lan_hosts`). Sourced, never run.

Rules:

- Everything a script builds or writes goes in `.local/` (git-ignored).
- Scripts stop everything they started on Ctrl-C (`cleanup` in `lib.sh`).
- Local data is throwaway: scripts set `APP_TEST_MODE=1` for the native API. Never point a script at the server's data.

`.claude/launch.json` (JSON, so explained here) gives Claude Code's preview a `web` entry that runs `scripts/web.sh` with the API on port 8091 and Vite on 5173, so it doesn't clash with a native API you run yourself on 8080.
