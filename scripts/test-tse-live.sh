#!/usr/bin/env bash
# test-tse-live.sh — TSE live suite against a TSS of its own in fiskaly TEST
#
# Usage:
#   make test-tse-live   # needs .env.fiskaly-test (template: .env.fiskaly-test.example)
#   FISKALY_TEST_API_KEY=... FISKALY_TEST_API_SECRET=... make test-tse-live
#
# What it does:
#   1. Starts its own Postgres container on its own port, so it runs beside
#      scripts/test-integration.sh, and applies every migration.
#   2. Disables forgotten TSS of earlier runs, then creates one for this run.
#   3. Runs the live signing tests against it.
#   4. Disables the TSS again, also after a failure. A TSS still active fails the run.
# JOTTI_TSE_LIVE_ABLAGE names a directory that receives export.zip, export.tar and qr.txt of the run.
# TSE_TSS_FILE holds the TSS ID until the TSS is disabled, so a caller can finish after a kill.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

TSE_PG_CONTAINER="${TSE_PG_CONTAINER:-jotti-pg-tse-live}"
TSE_PG_PORT="${TSE_PG_PORT:-5453}"

if [[ -z "${FISKALY_TEST_API_KEY:-}" || -z "${FISKALY_TEST_API_SECRET:-}" ]]; then
  [[ -f "$PROJECT_ROOT/.env.fiskaly-test" ]] ||
    fatal "FISKALY_TEST_API_KEY and FISKALY_TEST_API_SECRET are not set and .env.fiskaly-test is missing. Template: .env.fiskaly-test.example"
  # Never print these credentials.
  # shellcheck disable=SC1091
  . "$PROJECT_ROOT/.env.fiskaly-test"
fi
export FISKALY_TEST_API_KEY FISKALY_TEST_API_SECRET

WORK_DIR="$(mktemp -d)"
TSE_TSS_FILE="${TSE_TSS_FILE:-$WORK_DIR/tss-id}"

# The tests run in their package directories, so a relative path would miss.
if [[ -n "${JOTTI_TSE_LIVE_ABLAGE:-}" ]]; then
  mkdir -p "$JOTTI_TSE_LIVE_ABLAGE"
  JOTTI_TSE_LIVE_ABLAGE="$(cd "$JOTTI_TSE_LIVE_ABLAGE" && pwd)"
  export JOTTI_TSE_LIVE_ABLAGE
fi

cleanup() {
  local status=$?
  trap - EXIT
  if [[ -s "$TSE_TSS_FILE" ]]; then
    local tss_id
    tss_id="$(<"$TSE_TSS_FILE")"
    info "Disabling TEST TSS $tss_id ..."
    if "$WORK_DIR/fiskaly-test" abbauen "$tss_id"; then
      rm -f "$TSE_TSS_FILE"
    else
      error "TEST TSS $tss_id is not DISABLED. The next run retries it after two hours."
      status=1
    fi
  fi
  info "Removing $TSE_PG_CONTAINER ..."
  docker rm -fv "$TSE_PG_CONTAINER" >/dev/null 2>&1 || true
  rm -rf "$WORK_DIR"
  exit "$status"
}
trap cleanup EXIT

cd "$PROJECT_ROOT/backend"
go build -tags=integration -o "$WORK_DIR/fiskaly-test" ./cmd/fiskaly-test

start_throwaway_postgres "$TSE_PG_CONTAINER" "$TSE_PG_PORT"

"$WORK_DIR/fiskaly-test" aufraeumen

# The suite's reset keeps this serial number, so the client registered here matches the Kasse.
seriennummer="$(docker exec "$TSE_PG_CONTAINER" psql -U admin -d jotti -Atc 'SELECT seriennummer FROM kassenidentitaet')"
info "Creating a TEST TSS ..."
tss="$("$WORK_DIR/fiskaly-test" anlegen "$seriennummer" "$TSE_TSS_FILE")"
read -r tss_id client_id <<<"$tss"

info "Running TSE live tests against TEST TSS $tss_id ..."
# JOTTI_TSE_LIVE=1 opts in, so plain integration runs skip even with exported credentials.
JOTTI_TSE_LIVE=1 \
FISKALY_TEST_TSS_ID="$tss_id" \
FISKALY_TEST_CLIENT_ID="$client_id" \
POSTGRES_HOST=localhost \
POSTGRES_PORT="$TSE_PG_PORT" \
POSTGRES_USER=admin \
POSTGRES_PASSWORD=admin \
POSTGRES_DBNAME=jotti \
go test -tags=integration -count=1 -v -p 1 -run 'LiveSigniert|LiveSuite' ./api/fiskal/tse_live/ ./repository/tse_repo/

info "TSE live tests passed."
