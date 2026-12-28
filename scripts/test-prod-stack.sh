#!/usr/bin/env bash
# test-prod-stack.sh — stub test: the prod scripts report failures and keep the way back
#
# Usage:
#   make check-scripts   # or: ./scripts/test-prod-stack.sh
#
# What it does:
#   1. Copies the scripts into a throwaway project with its own .env.
#   2. Puts stubs for docker, curl, dig, date and sleep on PATH, so no container starts and nothing waits.
#   3. Runs the real scripts and checks exit code, .deploy-state and the docker calls.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

FIXTURE_DIR="$(mktemp -d)"
trap 'rm -rf "$FIXTURE_DIR"' EXIT
PROJECT="$FIXTURE_DIR/project"
OUTPUT="$FIXTURE_DIR/output.log"
mkdir -p "$FIXTURE_DIR/bin" "$PROJECT/scripts"
cp "$SCRIPT_DIR"/*.sh "$PROJECT/scripts/"
cp "$PROJECT_ROOT/Makefile" "$PROJECT_ROOT/docker-compose.prod.yml" "$PROJECT/"

unset COMPOSE_FILE BACKUP_DIR BACKUP_KEEP BACKUP_PING_URL POSTGRES_USER
export PATH="$FIXTURE_DIR/bin:$PATH" STUB="$FIXTURE_DIR/stub"
mkdir "$STUB"

# STUB_PULL and STUB_UP make that call fail, STUB_PROXY is the proxy's health after the next `up`
# (none: an image without a healthcheck). STUB_DIG makes dig fail as without a reachable resolver. $STUB/{version,backend,proxy} describe the running stack.
export STUB_PULL="" STUB_UP="" STUB_PROXY="healthy" STUB_DIG=""
cat >"$FIXTURE_DIR/bin/docker" <<'STUB'
#!/usr/bin/env bash
echo "$*" >>"$STUB/docker.log"
case "$*" in
  "compose -f "*" pull") [[ -z "$STUB_PULL" ]] ;;
  "compose -f "*" up "*postgres) ;;
  "compose -f "*" up "*)
    sed -n 's/^JOTTI_VERSION=//p' .env >"$STUB/version"
    echo "$STUB_PROXY" >"$STUB/proxy"
    [[ -z "$STUB_UP" ]] && echo healthy >"$STUB/backend" || { echo unhealthy >"$STUB/backend"; exit 1; } ;;
  *pg_dump*) printf '%s\n' 'SELECT 1;' '--' '-- PostgreSQL database dump complete' '--' ;;
  *"SELECT count("*) echo 5 ;;
  *psql*) cat >/dev/null ;;
  "inspect -f "*)
    [[ -s "$STUB/version" ]] || exit 1
    text="$3"
    [[ "$4" == jotti-backend ]] && health="$(<"$STUB/backend")" || health="$(<"$STUB/proxy")"
    [[ "$health" != none ]] || text="${text/'{{if .State.Health}}'*'{{end}}'/}"
    [[ "$health" != none || "$text" != *.State.Health* ]] || exit 1
    text="${text/'{{if .State.Health}}'/}"
    text="${text/'{{end}}'/}"
    text="${text/'{{.Config.Image}}'/ghcr.io/nicograef/$4:$(<"$STUB/version")}"
    text="${text/'{{.State.Running}}'/true}"
    echo "${text/'{{.State.Health.Status}}'/$health}" ;;
esac
STUB
printf '#!/usr/bin/env bash\nexit 7\n' >"$FIXTURE_DIR/bin/curl"
cat >"$FIXTURE_DIR/bin/dig" <<'STUB'
#!/usr/bin/env bash
[[ -z "$STUB_DIG" ]] || { echo ';; no servers could be reached'; exit 9; }
printf '%s\n' proxy.example.org. 192.0.2.1
STUB
printf '#!/usr/bin/env bash\n' >"$FIXTURE_DIR/bin/sleep"
# Every dump gets its own second: 20260101-000001, 20260101-000002, ...
cat >"$FIXTURE_DIR/bin/date" <<'STUB'
#!/usr/bin/env bash
echo x >>"$STUB/dates"
printf '20260101-%06d\n' "$(wc -l <"$STUB/dates")"
STUB
chmod +x "$FIXTURE_DIR/bin/"*
[[ "$(command -v docker)" == "$FIXTURE_DIR/bin/docker" ]] || fatal "The docker stub is not first on PATH."

failures=0
case_name=""
check() { # NAME COMMAND...
  local name="$1"
  shift
  "$@" && return 0
  error "$case_name: $name"
  failures=$((failures + 1))
}
absent() { ! grep -qE -- "$1" "$2"; }

# server NAME RUNNING STATE — a fresh project on a server that runs version RUNNING.
server() {
  case_name="$1"
  rm -rf "$PROJECT/backups" "$STUB"
  mkdir -p "$PROJECT/backups" "$STUB"
  printf '%s\n' "$2" >"$STUB/version"
  echo healthy | tee "$STUB/backend" >"$STUB/proxy"
  printf '%s' "$3" >"$PROJECT/backups/.deploy-state"
}

# run VERSION SCRIPT [ARG...] — runs SCRIPT with JOTTI_VERSION=VERSION and sets STATUS.
run() {
  local version="$1" script="$2" filler="only-a-test-fixture"
  shift 2
  printf '%s\n' "JOTTI_VERSION=$version" JOTTI_DOMAIN=jotti.example.org LETSENCRYPT_EMAIL=a@example.org \
    POSTGRES_USER=admin "JWT_SECRET=$filler" "RELAY_AUTH_TOKEN=$filler" \
    "POSTGRES_PASSWORD=$filler" >"$PROJECT/.env"
  : >"$STUB/docker.log"
  STATUS=0
  "$PROJECT/scripts/$script" "$@" >"$OUTPUT" 2>&1 <<<yes || STATUS=$?
}
passes() { check "passes" test "$STATUS" -eq 0; }
fails() { check "fails" test "$STATUS" -ne 0; }
says() { check "says '$1'" grep -qF -- "$1" "$OUTPUT"; }
state() { check "state is ${1//$'\n'/ }" test "$(<"$PROJECT/backups/.deploy-state")" = "$1"; }
no_start() { check "starts nothing" absent ' up -d( --remove-orphans)?$' "$STUB/docker.log"; }

V1=$'deployed=v1.0.0\nattempted=\npredump='
V2=$'deployed=v1.1.0\nattempted=\npredump='
UNFINISHED=$'deployed=v1.0.0\nattempted=v1.1.0\npredump=./backups/jotti-20260101-000001.sql.gz'
PROXY_LOGS='docker compose -f docker-compose.prod.yml logs --tail 50 reverse-proxy'

server "update with a dead proxy" v1.0.0 "$V1"
STUB_PROXY=starting run v1.1.0 prod-update.sh
fails
state "$UNFINISHED"
says "$PROXY_LOGS"
says './scripts/prod-restore.sh --no-start ./backups/jotti-20260101-000001.sql.gz'
check "claims no success" absent 'Update Complete' "$OUTPUT"
STUB_PROXY=starting run v1.1.0 prod-update.sh
fails
state "$UNFINISHED"
run v1.1.0 prod-update.sh
passes
state "$V2"

server "start with a dead proxy" v1.0.0 "$V1"
STUB_PROXY=starting run v1.0.0 prod-up.sh
fails
state "$V1"
says "$PROXY_LOGS"

server "restore with a dead proxy" v1.0.0 "$V1"
run v1.0.0 prod-backup.sh
STUB_PROXY=starting run v1.0.0 prod-restore.sh
fails
state "$V1"
says 'The backup is restored, but jotti did not come up healthy.'
says 'start jotti: make prod-up'

server "restore after a failed update whose proxy recovered" v1.1.0 "$UNFINISHED"
run v1.1.0 prod-backup.sh
STUB_PROXY=starting run v1.1.0 prod-restore.sh
fails
state "$V2"
says 'start jotti: make prod-up'
run v1.1.0 prod-up.sh
passes

server "restore after an update that is still failed" v1.1.0 "$UNFINISHED"
echo starting >"$STUB/proxy"
run v1.1.0 prod-backup.sh
STUB_PROXY=starting run v1.1.0 prod-restore.sh
fails
state "$UNFINISHED"
says 'start jotti: make prod-update'

server "prod-init on existing data with a dead proxy" "" ""
STUB_PROXY=starting run v1.1.0 prod-init.sh
fails
state $'deployed=\nattempted=v1.1.0\npredump=./backups/jotti-20260101-000001.sql.gz'
says "$PROXY_LOGS"

server "prod-init without a reachable DNS resolver" "" ""
STUB_DIG=fails run v1.1.0 prod-init.sh
fails
says "DNS resolution failed for jotti.example.org"
no_start

server "a proxy image without a healthcheck serves" v1.0.0 $'deployed=v0.9.0\nattempted=v2.0.0\npredump='
echo none >"$STUB/proxy"
run v1.1.0 prod-update.sh
passes
state "$V2"

server "a truncated dump" v1.0.0 "$V1"
printf "SELECT 1;\n" >"$PROJECT/backups/jotti-20260101-000001.sql"
for script in prod-restore.sh prod-backup-verify.sh; do
  run v1.0.0 "$script"
  fails
  says "so it is truncated"
  check "$script calls no container" absent " exec | run " "$STUB/docker.log"
done
run v1.0.0 prod-backup.sh
run v1.0.0 prod-backup-verify.sh
passes

server "a dump of jotti.exe" v1.0.0 "$V1"
printf 'PGDMP\001\020\000\004' >"$PROJECT/backups/uebernahme.dump"
for script in prod-restore.sh prod-backup-verify.sh; do
  run v1.0.0 "$script" uebernahme.dump
  fails
  says "belongs to jotti.exe"
  check "$script says nothing else" absent "truncated|null byte" "$OUTPUT"
done

# rotation KEEP WANT — 11 dumps lie there, the run adds one; WANT are left.
rotation() {
  server "BACKUP_KEEP=$1" v1.0.0 "$V1"
  local i
  for i in $(seq 10 20); do : >"$PROJECT/backups/jotti-20250101-0000$i.sql.gz"; done
  BACKUP_KEEP="$1" run v1.0.0 prod-backup.sh
  passes
  check "keeps $2 dumps" test "$(find "$PROJECT/backups" -name "jotti-*.sql.gz" | wc -l)" -eq "$2"
}
rotation 8 8
rotation 08 8
rotation 010 10
rotation 0 12
rotation -08 12

server "make local-up with a failed build" v1.0.0 "$V1"
STATUS=0
STUB_UP=fails make -C "$PROJECT" local-up >"$OUTPUT" 2>&1 || STATUS=$?
fails
check "prints no address" absent "Zugangsadresse" "$OUTPUT"

server "a downgrade" v1.1.0 "$V2"
run v1.0.0 prod-update.sh
fails
says "Downgrade refused"
no_start
state "$V2"

server "a failed pull" v1.0.0 "$V1"
STUB_PULL=fails run v1.1.0 prod-update.sh
fails
no_start
state "$V1"

server "a failed migration" v1.0.0 "$V1"
STUB_UP=fails run v1.1.0 prod-update.sh
fails
state "$UNFINISHED"
BACKUP_KEEP=1 STUB_UP=fails run v1.1.0 prod-update.sh
fails
state "$UNFINISHED"
says "./backups/jotti-20260101-000002.sql.gz"
check "the rotation keeps the first dump" test -f "$PROJECT/backups/jotti-20260101-000001.sql.gz"

server "make prod-up with a newer version" v1.0.0 "$V1"
run v1.1.0 prod-up.sh
fails
says "make prod-update"
no_start
state "$V1"

server "a good update" v1.0.0 "$V1"
run v1.1.0 prod-update.sh
passes
state "$V2"
check "backs up before the pull and the start" test \
  "$(grep -oE "pg_dump|pull$|up -d --remove-orphans$" "$STUB/docker.log" | paste -sd " ")" = "pg_dump pull up -d --remove-orphans"

((failures == 0)) || fatal "$failures check(s) of the prod scripts failed."
info "The prod scripts pass: a failed start is reported and keeps the way back."
