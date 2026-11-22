#!/usr/bin/env bash
# Runs the reduced Connect admin MVP locally:
# PostgreSQL (Docker) + Go API (with admin session env vars) + demo data.
#
# Auto-installs: curl, postgresql-client, and Go (best-effort).
# Requires:      Docker daemon (must be installable/running — we won't auto-install it).
#
# Ctrl-C cleanly stops the API (Postgres container is left running on purpose).
set -euo pipefail

# ------------------------------ Config ------------------------------
CONTAINER_NAME="connect-postgres"
DB_HOST="127.0.0.1"
DB_PORT="5439"
DB_NAME="connect"
DB_USER="connect"
DB_PASS="connect"
PG_IMAGE="postgres:16"

API_PORT="8080"
API_BIN="/tmp/connect-api"
API_LOG="/tmp/connect-api.log"
API_PID_FILE="/tmp/connect-api.pid"

# ------------------------------ Logging -----------------------------
log()  { printf '[run-admin] %s\n' "$*"; }
warn() { printf '[run-admin] WARN: %s\n' "$*" >&2; }
die()  { printf '[run-admin] ERROR: %s\n' "$*" >&2; exit 1; }

# ------------------------- Cleanup / traps --------------------------
cleanup() {
  set +e
  if [ -f "$API_PID_FILE" ]; then
    pid="$(cat "$API_PID_FILE" 2>/dev/null || true)"
    if [ -n "${pid:-}" ] && kill -0 "$pid" 2>/dev/null; then
      log "stopping api (pid $pid)"
      kill "$pid" 2>/dev/null || true
      for _ in {1..25}; do kill -0 "$pid" 2>/dev/null || break; sleep 0.2; done
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$API_PID_FILE"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# ------------------------- Package helpers --------------------------
detect_pm() {
  for pm in apt-get dnf yum apk pacman brew; do
    command -v "$pm" >/dev/null 2>&1 && { echo "$pm"; return; }
  done
  echo none
}

as_root() {
  if [ "$(id -u)" -eq 0 ]; then "$@"; else sudo "$@"; fi
}

pkg_install() {
  local pm; pm="$(detect_pm)"
  case "$pm" in
    apt-get) as_root apt-get update -qq && as_root apt-get install -y "$@" ;;
    dnf|yum) as_root "$pm" install -y "$@" ;;
    apk)     as_root apk add --no-cache "$@" ;;
    pacman)  as_root pacman -Sy --noconfirm "$@" ;;
    brew)    brew install "$@" ;;
    *)       return 1 ;;
  esac
}

# ----------------------- Dependency setup ---------------------------
ensure_curl() {
  command -v curl >/dev/null 2>&1 && return 0
  warn "curl not found; attempting install"
  pkg_install curl || true
  command -v curl >/dev/null 2>&1 || die "curl is required — install it manually"
}

ensure_pg_client() {
  command -v pg_isready >/dev/null 2>&1 && return 0
  warn "pg_isready (postgresql-client) not found; attempting install"
  case "$(detect_pm)" in
    apt-get) pkg_install postgresql-client || true ;;
    dnf|yum) pkg_install postgresql       || true ;;
    apk)     pkg_install postgresql-client || true ;;
    pacman)  pkg_install postgresql        || true ;;
    brew)    pkg_install libpq             || true ;;
    *)       die "no package manager; install postgresql-client manually" ;;
  esac
  # brew's libpq is keg-only; expose its bin if needed
  if ! command -v pg_isready >/dev/null 2>&1 && command -v brew >/dev/null 2>&1; then
    local prefix; prefix="$(brew --prefix libpq 2>/dev/null || true)"
    if [ -n "$prefix" ] && [ -x "$prefix/bin/pg_isready" ]; then
      export PATH="$prefix/bin:$PATH"
    fi
  fi
  command -v pg_isready >/dev/null 2>&1 || die "pg_isready still missing — install postgresql-client manually"
}

ensure_go() {
  if command -v go >/dev/null 2>&1; then
    local v major minor
    v="$(go env GOVERSION 2>/dev/null | sed 's/^go//')"
    major="${v%%.*}"; minor="${v#*.}"; minor="${minor%%.*}"
    log "found go ${v:-unknown}"
    if [ -n "${major:-}" ] && [ -n "${minor:-}" ] && { [ "$major" -lt 1 ] || { [ "$major" -eq 1 ] && [ "$minor" -lt 21 ]; }; }; then
      warn "go $v is older than 1.21 — build may fail; upgrade from https://go.dev/dl/"
    fi
    return 0
  fi
  warn "go not found; attempting install via package manager (may be outdated)"
  pkg_install golang-go || pkg_install golang || pkg_install go || true
  if ! command -v go >/dev/null 2>&1; then
    die "could not install go — install Go 1.21+ from https://go.dev/dl/ and re-run"
  fi
  warn "installed $(go version 2>/dev/null || echo go). Upgrade from https://go.dev/dl/ if the build fails."
}

ensure_docker() {
  command -v docker >/dev/null 2>&1 || die "docker is required — see https://docs.docker.com/engine/install/"
  docker info >/dev/null 2>&1 || die "cannot reach the docker daemon — start docker and ensure your user can access it (e.g. add to 'docker' group, or run with sudo)"
}

# --------------------------- Port helpers ---------------------------
port_in_use() {
  local port="$1"
  if command -v lsof >/dev/null 2>&1; then
    lsof -iTCP:"$port" -sTCP:LISTEN -n -P >/dev/null 2>&1
  elif command -v ss >/dev/null 2>&1; then
    ss -ltn "sport = :$port" 2>/dev/null | awk 'NR>1' | grep -q .
  else
    ( exec 3<>"/dev/tcp/127.0.0.1/$port" ) 2>/dev/null
  fi
}

# ------------------------ Container helpers -------------------------
container_exists() {
  docker inspect "$CONTAINER_NAME" >/dev/null 2>&1
}

container_mapped_host_port() {
  docker inspect "$CONTAINER_NAME" \
    --format '{{with (index .HostConfig.PortBindings "5432/tcp")}}{{(index . 0).HostPort}}{{end}}' \
    2>/dev/null || true
}

ensure_container() {
  if container_exists; then
    local mapped
    mapped="$(container_mapped_host_port)"
    if [ -n "$mapped" ] && [ "$mapped" != "$DB_PORT" ]; then
      log "recreating $CONTAINER_NAME: bound to host port $mapped, want $DB_PORT"
      docker rm -f "$CONTAINER_NAME" >/dev/null
    fi
  fi

  if ! container_exists; then
    if port_in_use "$DB_PORT"; then
      die "host port $DB_PORT is already in use; free it or change DB_PORT"
    fi
    log "creating $CONTAINER_NAME (host $DB_PORT → 5432)"
    docker run -d --name "$CONTAINER_NAME" \
      -e POSTGRES_USER="$DB_USER" \
      -e POSTGRES_PASSWORD="$DB_PASS" \
      -e POSTGRES_DB="$DB_NAME" \
      -p "${DB_PORT}:5432" \
      "$PG_IMAGE" >/dev/null
  fi

  log "starting $CONTAINER_NAME"
  if ! docker start "$CONTAINER_NAME" >/dev/null; then
    warn "docker start failed; recent logs:"
    docker logs --tail 80 "$CONTAINER_NAME" 2>&1 || true
    die "could not start $CONTAINER_NAME"
  fi
}

wait_for_postgres() {
  log "waiting for postgres on ${DB_HOST}:${DB_PORT}"
  for _ in {1..90}; do
    if pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; then
      return 0
    fi
    if ! docker ps --format '{{.Names}}' | grep -qx "$CONTAINER_NAME"; then
      warn "container exited while waiting for postgres; logs:"
      docker logs --tail 80 "$CONTAINER_NAME" 2>&1 || true
      die "postgres container stopped unexpectedly"
    fi
    sleep 2
  done
  warn "postgres readiness timeout; recent logs:"
  docker logs --tail 100 "$CONTAINER_NAME" 2>&1 || true
  die "postgres did not become ready in time"
}

# ---------------------------- API helpers ---------------------------
ensure_api_port_free() {
  port_in_use "$API_PORT" || return 0
  if [ -f "$API_PID_FILE" ]; then
    local pid; pid="$(cat "$API_PID_FILE" 2>/dev/null || true)"
    if [ -n "${pid:-}" ] && kill -0 "$pid" 2>/dev/null; then
      warn "api port $API_PORT held by stale pid $pid from a previous run; killing"
      kill "$pid" 2>/dev/null || true
      for _ in {1..25}; do kill -0 "$pid" 2>/dev/null || break; sleep 0.2; done
      kill -9 "$pid" 2>/dev/null || true
      rm -f "$API_PID_FILE"
    fi
  fi
  port_in_use "$API_PORT" && die "api port $API_PORT is already in use by another process"
  return 0
}

# ------------------------------- Main -------------------------------
main() {
  ensure_curl
  ensure_pg_client
  ensure_docker
  ensure_go

  local script_dir backend_dir seed_file
  script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  backend_dir="$(dirname "$script_dir")/backend"
  seed_file="$backend_dir/seed/demo.sql"
  [ -d "$backend_dir" ] || die "backend dir not found at $backend_dir"
  [ -f "$seed_file" ]   || die "seed file not found at $seed_file"

  ensure_container
  wait_for_postgres

  log "building api"
  ( cd "$backend_dir" && go build -o "$API_BIN" ./cmd/api )
  [ -x "$API_BIN" ] || die "build produced no binary at $API_BIN"

  ensure_api_port_free

  log "starting api on :${API_PORT}"
  APP_BASE_URL="http://localhost:8080" \
  DATABASE_URL="postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable" \
  JWT_SECRET='local-dev-secret-at-least-32-characters-long' \
  DEV_MODE=true \
  ADMIN_COOKIE_NAME=admin_session \
  ADMIN_COOKIE_PATH=/admin \
  ADMIN_COOKIE_SECURE=false \
  "$API_BIN" >"$API_LOG" 2>&1 &
  echo $! >"$API_PID_FILE"

  local ready=0
  for _ in {1..90}; do
    if curl -fsS "http://127.0.0.1:${API_PORT}/healthz" >/dev/null 2>&1; then
      ready=1; break
    fi
    if ! kill -0 "$(cat "$API_PID_FILE")" 2>/dev/null; then
      warn "api exited during startup; log tail:"
      tail -80 "$API_LOG" 2>&1 || true
      die "api process exited"
    fi
    sleep 2
  done
  if [ "$ready" != "1" ]; then
    warn "api readiness timeout; log tail:"
    tail -80 "$API_LOG" 2>&1 || true
    die "api did not become ready"
  fi

  log "loading demo data from $seed_file"
  if ! docker exec -i "$CONTAINER_NAME" psql -U "$DB_USER" -d "$DB_NAME" \
        -v ON_ERROR_STOP=1 <"$seed_file" >/dev/null; then
    warn "seed failed; psql output above. The API is still running."
    die "demo data seed failed"
  fi

  cat <<EOF
[run-admin] admin api is up
[run-admin] api listening on http://localhost:${API_PORT}
[run-admin] admin panel on http://localhost:${API_PORT}/admin
[run-admin] health:      curl -fsS http://localhost:${API_PORT}/healthz
[run-admin] demo admin:  mia@demo.connect (Connect Alumni), password: ConnectDemo2026!
[run-admin] api pid:     $(cat "$API_PID_FILE")
[run-admin] press Ctrl-C to stop
EOF

  # Blocks until the API exits or you hit Ctrl-C. The trap cleans up either way.
  wait "$(cat "$API_PID_FILE")"
}

main "$@"
