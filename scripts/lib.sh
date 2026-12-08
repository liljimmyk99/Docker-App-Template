# Shared helpers for the scripts in this folder. Source it; don't run it:
#   source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib.sh"
#
# Everything a script builds or writes goes in .local/ at the repo root
# (git-ignored): the API binary, the dev database, logs.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOCAL_DIR="$ROOT/.local"
API_BIN="$LOCAL_DIR/api"
API_PORT="${API_PORT:-8080}"
DEV_DB="$LOCAL_DIR/dev.db"
PIDS=() # background processes to stop on exit

say()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33mwarning:\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }
# need <command> [install hint]: stop early with a helpful message.
need() { command -v "$1" >/dev/null 2>&1 || die "$1 is required but not installed. ${2:-}"; }

# Ctrl-C (or any exit) stops everything the script started in the background.
cleanup() {
  trap - EXIT INT TERM
  for pid in "${PIDS[@]:-}"; do [ -n "$pid" ] && kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# Builds the Go API into .local/api.
build_api() {
  need go "brew install go"
  mkdir -p "$LOCAL_DIR"
  say "Building the backend"
  (cd "$ROOT/backend" && go build -o "$API_BIN" ./cmd/api)
}

# The native API's environment (exported for the child process). APP_TEST_MODE
# marks this as a local, throwaway database; it is never set on the server.
api_env() {
  export PORT="$API_PORT" DB_PATH="$DEV_DB" APP_TEST_MODE=1 LOG_LEVEL="${LOG_LEVEL:-info}"
}

# Runs the API in the background (migrations run on start) and waits for /healthz.
start_api() {
  if curl -fsS "http://localhost:$API_PORT/healthz" >/dev/null 2>&1; then
    die "Something already answers on port $API_PORT. Stop it or set API_PORT."
  fi
  api_env
  say "Starting the API on http://localhost:$API_PORT (log: .local/api.log)"
  "$API_BIN" >"$LOCAL_DIR/api.log" 2>&1 &
  API_PID=$!
  PIDS+=("$API_PID")
  for _ in $(seq 1 40); do
    curl -fsS "http://localhost:$API_PORT/healthz" >/dev/null 2>&1 && return 0
    kill -0 "$API_PID" 2>/dev/null || { tail -20 "$LOCAL_DIR/api.log"; die "API exited on start."; }
    sleep 0.5
  done
  tail -20 "$LOCAL_DIR/api.log"; die "API did not become healthy."
}

# This machine's addresses on the local network, comma-separated for Caddy:
# LAN_HOSTS if set ("10.0.0.5, my-mac.local"), else its IPv4 addresses and,
# on a Mac, its Bonjour name (<LocalHostName>.local).
lan_hosts() {
  if [ -n "${LAN_HOSTS:-}" ]; then printf '%s' "$LAN_HOSTS"; return; fi
  local hosts=() ip name
  if command -v ipconfig >/dev/null 2>&1 && command -v scutil >/dev/null 2>&1; then
    # macOS: Wi-Fi and Ethernet are usually en0 and en1.
    for ifc in en0 en1; do ip="$(ipconfig getifaddr "$ifc" 2>/dev/null || true)"; [ -n "$ip" ] && hosts+=("$ip"); done
    name="$(scutil --get LocalHostName 2>/dev/null || true)"; [ -n "$name" ] && hosts+=("$name.local")
  elif command -v hostname >/dev/null 2>&1; then
    # Linux: every IPv4 address (IPv6 ones contain ':' and are skipped).
    for ip in $(hostname -I 2>/dev/null || true); do case "$ip" in *:*) ;; *) hosts+=("$ip") ;; esac; done
  fi
  [ "${#hosts[@]}" -gt 0 ] || return 0
  local IFS=,; printf '%s' "${hosts[*]}" | sed 's/,/, /g'
}
