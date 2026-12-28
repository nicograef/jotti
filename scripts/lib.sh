#!/usr/bin/env bash
# lib.sh — shared shell helpers for scripts/*.sh; source, don't execute.
#
# Usage:
#   . "$SCRIPT_DIR/lib.sh"
#
# Every log helper writes to stderr, so a caller's stdout stays free for a
# machine-readable return value (see ops-smoke.sh's TSV protocol).

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { printf "${GREEN}[INFO]${NC}  %s\n" "$1" >&2; }
warn()  { printf "${YELLOW}[WARN]${NC}  %s\n" "$1" >&2; }
error() { printf "${RED}[ERROR]${NC} %s\n" "$1" >&2; }
fatal() { error "$1"; exit 1; }

# read_env KEY [FILE] — reads a value from .env (or FILE) without executing the file
# (passwords may contain shell-special characters). Trims whitespace including a CRLF's \r,
# then one pair of surrounding quotes, as a .env edited on Windows may carry both.
read_env() {
  local key="$1" value
  value="$({ grep -E "^${key}=" "${2:-.env}" 2>/dev/null || true; } | tail -n1 | cut -d= -f2- | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')"
  if [[ "$value" =~ ^\"(.*)\"$ || "$value" =~ ^\'(.*)\'$ ]]; then
    value="${BASH_REMATCH[1]}"
  fi
  printf '%s\n' "$value"
}

# schwaerze VALUE... — copies stdin to stdout with every VALUE replaced by ***; returns 1 if it
# replaced one. Pure bash, so no VALUE reaches a process list. Empty values are ignored.
schwaerze() {
  local LC_ALL=C wert zeile ersetzt=0
  local -a werte=()
  # Longest first: a value inside another one would leave the rest of it readable.
  while IFS= read -r wert; do
    [[ -n "$wert" ]] && werte+=("${wert#* }")
  done < <(for wert in "$@"; do [[ -z "$wert" ]] || printf '%d %s\n' "${#wert}" "$wert"; done | sort -rn)
  while IFS= read -r zeile || [[ -n "$zeile" ]]; do
    for wert in "${werte[@]}"; do
      [[ "$zeile" == *"$wert"* ]] || continue
      zeile="${zeile//"$wert"/***}"
      ersetzt=1
    done
    printf '%s\n' "$zeile"
  done
  return "$ersetzt"
}

# parse_semver "v1.2.3" — echoes "1 2 3"; returns 1 for a non-semver value
# ("latest", "dev"), a pre-release or build suffix is trimmed first. Mirrors
# core.parseSemver (windows/einzeldatei/internal/core/update.go).
parse_semver() {
  local s="${1#v}"
  s="${s%%[-+]*}"
  [[ "$s" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || return 1
  printf '%s %s %s\n' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}"
}

# is_older A B — 0 when A is a strictly older semver than B; 1 when either is no semver.
is_older() {
  local a b
  a="$(parse_semver "$1")" && b="$(parse_semver "$2")" || return 1
  [[ "$a" != "$b" && "$(printf '%s\n' "${a// /.}" "${b// /.}" | sort -V | head -n1)" == "${a// /.}" ]]
}

# require_pinned_version ACTION — prints JOTTI_VERSION from .env; fatals unless it
# is a pinned release tag. Compose references the tag as a bare ${JOTTI_VERSION}
# with no default: "latest" would pull a moving image and an empty value aborts
# the stack, so this turns both into an early, actionable error.
require_pinned_version() {
  local action="$1" version
  version="$(read_env JOTTI_VERSION)"
  if ! parse_semver "$version" >/dev/null; then
    error "JOTTI_VERSION in .env is not a pinned release tag (found: '${version:-<empty>}')."
    error "Set it to a release tag like vX.Y.Z from https://github.com/nicograef/jotti/releases."
    fatal "Refusing to $action an unpinned version ('latest' and empty are not allowed)."
  fi
  printf '%s\n' "$version"
}

# require_docker_stack COMPOSE_FILE [--no-compose-cli] — fatals unless docker,
# COMPOSE_FILE and .env are there. --no-compose-cli drops the `docker compose`
# (v2) requirement for prod-backup-verify.sh, which drives a throwaway container
# with docker run/exec only.
require_docker_stack() {
  local compose_file="$1"
  local need_compose_cli=1
  [[ "${2:-}" == "--no-compose-cli" ]] && need_compose_cli=0

  if ! command -v docker &>/dev/null; then
    fatal "docker is not installed or not on PATH."
  fi
  if (( need_compose_cli )) && ! docker compose version &>/dev/null; then
    fatal "docker compose (v2) is not available."
  fi
  if [[ ! -f "$compose_file" ]]; then
    fatal "Missing compose file: $compose_file"
  fi
  if [[ ! -f .env ]]; then
    fatal ".env file not found. Run 'make init' first."
  fi
}

# require_dns_tool — fatals unless host or dig is installed; without one the DNS
# preflight would misreport a missing tool as a DNS failure.
require_dns_tool() {
  if ! command -v host &>/dev/null && ! command -v dig &>/dev/null; then
    fatal "Neither 'host' nor 'dig' found. Install one (e.g. dnsutils / bind-tools) for the DNS preflight."
  fi
}

# resolve_a NAME — prints an A record of NAME, or nothing. A failed lookup is no error
# here: under pipefail its exit code would end the caller before its own message.
resolve_a() {
  if command -v dig &>/dev/null; then
    # dig prints CNAMEs and its ';;' error lines to stdout too.
    { dig +short A "$1" 2>/dev/null || true; } | awk '/^[0-9.]+$/ { ip = $0 } END { print ip }'
  else
    { host -t A "$1" 2>/dev/null || true; } | awk '/has address/ { print $NF; exit }'
  fi
}

# require_rocks_stack — fatals unless this host runs the jotti.rocks stack: .env
# sets VPS_PUBLIC_IP and the container jotti-acme-dns exists. A self-hosted
# server shares project name and volume jotti_postgres-data with the rocks stack,
# so a rocks reset there would delete the production cash journal.
require_rocks_stack() {
  if ! grep -qE '^VPS_PUBLIC_IP=.+' .env 2>/dev/null; then
    fatal "VPS_PUBLIC_IP missing or empty in .env: this is not the jotti.rocks server. See docs/jotti-rocks-infra.md."
  fi
  if ! docker inspect jotti-acme-dns &>/dev/null; then
    fatal "Container jotti-acme-dns not found: this is not the jotti.rocks server."
  fi
}

# wait_for_healthy CONTAINER — polls the Docker healthcheck for up to 60 s;
# returns 1 if the container is not healthy by then.
wait_for_healthy() {
  local container="$1" status
  for _ in $(seq 1 30); do
    status="$(docker inspect -f '{{.State.Health.Status}}' "$container" 2>/dev/null || echo unknown)"
    [[ "$status" == "healthy" ]] && return 0
    sleep 2
  done
  return 1
}

# start_stack COMPOSE_FILE — starts the whole stack; returns 1 unless backend and reverse proxy come up
# healthy. `up` waits for the backend itself; the proxy's healthcheck asks port 80 and needs no certificate.
start_stack() {
  if ! docker compose -f "$1" up -d --remove-orphans; then
    error "The stack did not start. Check the logs: docker compose -f $1 logs --tail 50"
    return 1
  fi
  info "Waiting for the reverse proxy ..."
  wait_for_healthy jotti-reverse-proxy && return 0
  error "The reverse proxy is not healthy, so no phone reaches jotti."
  error "Check its logs: docker compose -f $1 logs --tail 50 reverse-proxy"
  return 1
}

# wait_https_ok URL TRIES — true once URL answers 2xx, after at most TRIES
# attempts 3 s apart.
wait_https_ok() {
  curl -fs -o /dev/null --max-time 5 --retry "$(($2 - 1))" --retry-delay 3 --retry-all-errors "$1"
}

# admin_otp_from_logs COMPOSE_FILE [SINCE] — prints the newest admin one-time
# login code from the backend logs (since SINCE when given), or nothing. The
# marker sits inside the msg field of a JSON log line, so the substring is matched.
admin_otp_from_logs() {
  docker compose -f "$1" logs ${2:+--since "$2"} backend 2>/dev/null |
    grep -a "ADMIN-EINMALPASSWORT" |
    grep -aoE 'code=[0-9]{6}' |
    tail -n1 | cut -d= -f2 || true
}

resolve_backup_dir() {
  BACKUP_DIR="${BACKUP_DIR:-$(read_env BACKUP_DIR)}"
  [[ -n "$BACKUP_DIR" ]] || BACKUP_DIR="./backups"
}

# require_readable PATH — fatals when the file or directory exists but this user cannot
# read it: a root-owned backup directory would otherwise look empty.
require_readable() {
  if [[ -e "$1" && ! ( -r "$1" && ( ! -d "$1" || -x "$1" ) ) ]]; then
    fatal "$(id -un) cannot read $1. Take it over once: sudo chown -R $(id -un) '$1'"
  fi
}

# own_like_project PATH... — as root (cron, systemd timer, sudo), hands PATH to the
# project directory's owner, who runs the update and the restore.
own_like_project() {
  (( EUID == 0 )) || return 0
  chown --reference=. "$@" || warn "Could not hand the backups to the project's owner (filesystem without Unix owners?)."
}

# The deploy state sits in the BACKUP_DIR of .env: operators carry .env and that
# directory into a new project folder, and a one-off BACKUP_DIR= must not move it.
#   deployed=   last version that came up healthy
#   attempted=  version of an unfinished deploy; its migrations may have run
#   predump=    dump from before that deploy
deploy_state_file() {
  local dir
  dir="$(read_env BACKUP_DIR)"
  printf '%s/.deploy-state\n' "${dir:-./backups}"
}

# load_deploy_state — sets DEPLOYED, ATTEMPTED and PREDUMP, each empty when unknown. A stack
# that serves wins over the file, which may come from an older project folder; its data is newer than any PREDUMP.
# Docker reports a proxy in a restart loop as running, so its health counts where the image has a check.
load_deploy_state() {
  local file tag running health proxy
  file="$(deploy_state_file)"
  require_readable "$(dirname "$file")"
  require_readable "$file"
  DEPLOYED="$(read_env deployed "$file")"
  ATTEMPTED="$(read_env attempted "$file")"
  PREDUMP="$(read_env predump "$file")"

  read -r tag running health < <(docker inspect -f \
    '{{.Config.Image}} {{.State.Running}} {{.State.Health.Status}}' jotti-backend 2>/dev/null) || return 0
  tag="${tag##*:}"
  parse_semver "$tag" >/dev/null || return 0
  proxy="$(docker inspect -f '{{.State.Running}}{{if .State.Health}} {{.State.Health.Status}}{{end}}' \
    jotti-reverse-proxy 2>/dev/null)" || proxy=""
  if [[ "$running $health" == "true healthy" && ( "$proxy" == "true" || "$proxy" == "true healthy" ) ]]; then
    # Saved at once: if the coming start fails, the next script must not find the finished update as unfinished.
    [[ "$DEPLOYED|$ATTEMPTED|$PREDUMP" == "$tag||" ]] || save_deploy_state "$tag" "" ""
    DEPLOYED="$tag" ATTEMPTED="" PREDUMP=""
  elif [[ -z "$DEPLOYED$ATTEMPTED" ]]; then
    DEPLOYED="$tag"
  fi
}

# save_deploy_state DEPLOYED ATTEMPTED PREDUMP
save_deploy_state() {
  local file dir
  file="$(deploy_state_file)"
  dir="$(dirname "$file")"
  [[ -d "$dir" ]] || install -d -m 700 "$dir"
  printf 'deployed=%s\nattempted=%s\npredump=%s\n' "$@" > "$file.tmp"
  mv "$file.tmp" "$file"
  own_like_project "$dir" "$file"
}

data_volume_exists() { docker volume inspect jotti_postgres-data &>/dev/null; }

# refuse_downgrade VERSION — fatals when VERSION is older than the deployed or the
# attempted one. Needs load_deploy_state.
refuse_downgrade() {
  local known
  for known in "$DEPLOYED" "$ATTEMPTED"; do
    is_older "$1" "$known" || continue
    error "Downgrade refused: JOTTI_VERSION ($1) is older than $known, whose migrations may have run."
    fatal "To go back, restore a backup instead (see docs/leitfaden/aktualisieren-backups.md)."
  done
}

# take_predump COMPOSE_FILE — starts Postgres if it is down, dumps it to FRESH_DUMP and
# sets PREDUMP, the dump to roll back to. Needs load_deploy_state.
take_predump() {
  info "Taking a backup before anything changes..."
  docker compose -f "$1" up -d --no-recreate --wait postgres ||
    fatal "Postgres did not start, so there is no backup. No migration ran."
  FRESH_DUMP="$(scripts/prod-backup.sh)" || fatal "The backup failed. No migration ran."
  if [[ -n "$ATTEMPTED" && -f "$PREDUMP" ]]; then
    info "Keeping $PREDUMP as the rollback point: the deploy of $ATTEMPTED never finished."
    return 0
  fi
  # Without its predump, only the attempted version is sure to read this dump.
  DEPLOYED="${ATTEMPTED:-$DEPLOYED}"
  PREDUMP="$FRESH_DUMP"
}

# select_dump BACKUP_DIR [TARGET] — sets SELECTED (TARGET as a path or a name in
# BACKUP_DIR, otherwise the newest dump there) and DUMPS_FOUND (every dump in
# BACKUP_DIR, oldest first) for callers that also list the backups.
select_dump() {
  local dir="$1"
  local target="${2:-}"

  require_readable "$dir"
  mapfile -t DUMPS_FOUND < <(find "$dir" -maxdepth 1 -type f \
    \( -name 'jotti-*.sql' -o -name 'jotti-*.sql.gz' \) -printf '%f\n' 2>/dev/null | sort)

  if [[ -n "$target" ]]; then
    if [[ -f "$target" ]]; then
      SELECTED="$target"
    elif [[ -f "$dir/$target" ]]; then
      SELECTED="$dir/$target"
    else
      fatal "Backup not found: $target"
    fi
  else
    (( ${#DUMPS_FOUND[@]} > 0 )) || fatal "No backups found in $dir. Pass a dump file explicitly."
    SELECTED="$dir/${DUMPS_FOUND[-1]}"
  fi
  require_readable "$SELECTED"
}

decompress() {
  if [[ "$SELECTED" == *.gz ]]; then
    gzip -dc "$SELECTED"
  else
    cat "$SELECTED"
  fi
}

# require_complete_dump — fatals unless SELECTED is a whole pg_dump. A dump cut at a statement
# boundary restores without an SQL error; only the closing comment proves it is complete.
require_complete_dump() {
  local dump_tail
  if [[ "$SELECTED" == *.gz ]]; then
    info "Checking the archive (gzip -t) ..."
    gzip -t "$SELECTED" || fatal "Integrity check failed (gzip -t): $SELECTED is corrupt. Nothing was changed."
  fi
  # head closes the pipe early, which pipefail reports as an error.
  if [[ "$(decompress | head -c 5 | tr -d '\0' || true)" == PGDMP ]]; then
    fatal "$SELECTED belongs to jotti.exe on Windows and restores only there. Nothing was changed."
  fi
  dump_tail="$(decompress | tail -n 20)"
  if ! grep -qx -- '-- PostgreSQL database dump complete' <<<"$dump_tail"; then
    fatal "$SELECTED lacks pg_dump's closing line, so it is truncated. Nothing was changed."
  fi
}

# wait_for_postgres_tcp CONTAINER USER — polls pg_isready over TCP inside
# CONTAINER for up to 60 s; returns 1 if Postgres is not ready by then. The
# image's temporary init server listens on the socket only, so a socket probe
# would report ready mid-initialisation; TCP answers once the real server is up.
wait_for_postgres_tcp() {
  local container="$1" user="$2"
  for _ in $(seq 1 30); do
    docker exec "$container" pg_isready -h 127.0.0.1 -p 5432 -U "$user" -d jotti &>/dev/null && return 0
    sleep 2
  done
  return 1
}

# start_throwaway_postgres CONTAINER PORT — replaces CONTAINER with a fresh
# Postgres (user, password and database admin/admin/jotti) on 127.0.0.1:PORT,
# waits for it and applies every migration. The caller's EXIT trap removes it.
POSTGRES_IMAGE="postgres:17.12"
start_throwaway_postgres() {
  local container="$1" port="$2" image="$POSTGRES_IMAGE"
  local migrations
  migrations="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/database/migrations"

  docker rm -fv "$container" >/dev/null 2>&1 || true

  info "Starting $image on port $port ..."
  docker run -d \
    --name "$container" \
    -e POSTGRES_USER=admin \
    -e POSTGRES_PASSWORD=admin \
    -e POSTGRES_DB=jotti \
    -p "127.0.0.1:${port}:5432" \
    "$image" >/dev/null

  info "Waiting for PostgreSQL to accept real connections ..."
  if ! wait_for_postgres_tcp "$container" admin; then
    error "PostgreSQL did not become ready in time. Container logs:"
    docker logs "$container" >&2
    exit 1
  fi

  info "Running database migrations (forward-only) ..."
  migrate -path "$migrations" -database "postgres://admin:admin@localhost:${port}/jotti?sslmode=disable" up
}
