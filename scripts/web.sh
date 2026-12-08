#!/usr/bin/env bash
# Run the app on this machine.
#
#   scripts/web.sh            native dev: Go API on :8080 + Vite on :5173 (hot reload)
#   scripts/web.sh --docker   the Docker stack, http://127.0.0.1:8180 (same images as the server)
#   scripts/web.sh --lan      the Docker stack behind HTTPS, reachable from phones on this network
#
# Native data lives in .local/dev.db; delete it to start over. The Docker
# stacks keep data in Docker volumes (docker compose down -v deletes them).
# Ctrl-C stops everything native mode started. See docs/running-locally.md
# and docs/lan-testing.md.
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib.sh"

MODE=native
for arg in "$@"; do
  case "$arg" in
    --docker)   MODE=docker ;;
    --lan)      MODE=lan ;;
    -h|--help)  sed -n '2,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) die "unknown option $arg (see --help)" ;;
  esac
done

# ── Docker: the plain stack on 127.0.0.1 ─────────────────────────────────
if [ "$MODE" = docker ]; then
  need docker "Install Docker Desktop."
  docker info >/dev/null 2>&1 || die "Docker isn't running. Start Docker Desktop."
  say "Building and starting the Docker stack (the first build takes a few minutes)"
  # COMPOSE_FILE is pinned so a server-style .env can't change what runs here.
  (cd "$ROOT" && COMPOSE_FILE=docker-compose.yml docker compose up -d --build --wait)
  say "Up: http://127.0.0.1:${WEB_PORT:-8180}. Logs: docker compose logs -f; stop: docker compose down"
  exit 0
fi

# ── LAN: the stack plus its own HTTPS proxy, on this machine's LAN addresses ──
if [ "$MODE" = lan ]; then
  need docker "Install Docker Desktop."
  docker info >/dev/null 2>&1 || die "Docker isn't running. Start Docker Desktop."
  LAN_SITES="$(lan_hosts)"
  [ -n "$LAN_SITES" ] || die "Couldn't find this machine's LAN address. Set LAN_HOSTS, e.g. LAN_HOSTS=192.168.1.20"
  # The first IP address answers connections made by IP (they carry no SNI).
  LAN_DEFAULT_SNI="$(tr ',' '\n' <<<"$LAN_SITES" | tr -d ' ' | grep -E '^[0-9.]+$' | head -1 || true)"
  export LAN_SITES LAN_DEFAULT_SNI="${LAN_DEFAULT_SNI:-localhost}"
  export COMPOSE_FILE=docker-compose.yml:docker-compose.proxy.yml:docker-compose.lan.yml
  say "Building and starting the LAN stack for: $LAN_SITES"
  (cd "$ROOT" && docker compose up -d --build --wait)
  port="${LAN_HTTPS_PORT:-8443}"
  say "On this machine: https://localhost:$port"
  IFS=, read -ra LAN_LIST <<<"$LAN_SITES"
  for host in "${LAN_LIST[@]}"; do say "On your phone:   https://${host// /}:$port"; done
  say "Trust Caddy's certificate on the phone once: docs/lan-testing.md"
  warn "anyone on this network can reach it. Use trusted networks only; scripts/web.sh --docker makes it local-only again."
  say "Stop: COMPOSE_FILE=$COMPOSE_FILE docker compose down"
  exit 0
fi

# ── Native: the Go API and Vite, with hot reload ─────────────────────────
need node "brew install node"; need npm; need curl
build_api

cd "$ROOT/web"
if [ ! -d node_modules ]; then say "Installing web dependencies"; npm ci; fi
say "Generating API types from api/openapi.yaml"
npm run --silent gen:api

start_api
say "Starting Vite: http://localhost:5173 (proxies /v1 to the API). Ctrl-C stops everything."
API_PROXY_TARGET="http://localhost:$API_PORT" npm run dev -- --host localhost
