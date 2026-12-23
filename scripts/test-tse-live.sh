#!/usr/bin/env bash
# test-tse-live.sh — live tests against a TSS of their own in fiskaly TEST
#
# Usage:
#   make test-tse-live     # needs .env.fiskaly-test (template: .env.fiskaly-test.example)
#   make test-tse-wizard   # the same as: ./scripts/test-tse-live.sh wizard
#   FISKALY_TEST_API_KEY=... FISKALY_TEST_API_SECRET=... make test-tse-live
#
# What it does without an argument:
#   1. Starts its own Postgres container on its own port, so it runs beside
#      scripts/test-integration.sh, and applies every migration.
#   2. Disables forgotten TSS of earlier runs, then creates one for this run.
#   3. Runs the live signing tests against it.
#   4. Disables the TSS again, also after a failure. A TSS still active fails the run.
# What it does with "wizard":
#   1. Disables forgotten TSS, then sets one up in the browser against its own e2e stack.
#   2. Prints the output only after the run and without key, secret, PUK and PIN; one found fails the run.
#   3. Disables the TSS with the PIN the browser received.
#
# Environment:
#   JOTTI_TSE_LIVE_ABLAGE   directory that receives export.zip, export.tar, qr.txt and gegenprobe.zip of the suite
#   TSE_TSS_FILE            holds the suite's TSS ID until the TSS is disabled, so a caller can finish after a kill
#   JOTTI_TSE_GEHEIMNISSE   the same for the wizard: tssId, puk and adminPin, one KEY=VALUE per line
#   E2E_STACK_PORT, E2E_STACK_PROJECT   stack of the wizard, default 8094 and jotti-e2e-live
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

MODE="${1:-suite}"
[[ "$MODE" == suite || "$MODE" == wizard ]] || fatal "Usage: $0 [wizard]"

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

# baue_ab TSS_ID [-] — disables the TSS; with "-" PIN and PUK come on stdin.
baue_ab() {
  info "Disabling TEST TSS $1 ..."
  "$WORK_DIR/fiskaly-test" abbauen "$@"
}

cleanup_suite() {
  if [[ -s "$TSE_TSS_FILE" ]]; then
    local tss_id
    tss_id="$(<"$TSE_TSS_FILE")"
    if baue_ab "$tss_id"; then
      rm -f "$TSE_TSS_FILE"
    else
      error "TEST TSS $tss_id is not DISABLED. The next run retries it after two hours."
      status=1
    fi
  fi
  info "Removing $TSE_PG_CONTAINER ..."
  docker rm -fv "$TSE_PG_CONTAINER" >/dev/null 2>&1 || true
}

cleanup_wizard() {
  [[ -s "$JOTTI_TSE_GEHEIMNISSE" ]] || return 0
  local tss_id
  tss_id="$(read_env tssId "$JOTTI_TSE_GEHEIMNISSE")"
  if { read_env adminPin "$JOTTI_TSE_GEHEIMNISSE"; read_env puk "$JOTTI_TSE_GEHEIMNISSE"; } | baue_ab "$tss_id" -; then
    rm -f "$JOTTI_TSE_GEHEIMNISSE"
  else
    error "TEST TSS $tss_id is not DISABLED. It carries no metadata, so no later run retries it."
    status=1
  fi
}

cleanup() {
  local status=$?
  trap - EXIT
  "cleanup_$MODE"
  rm -rf "$WORK_DIR"
  exit "$status"
}

run_suite() {
  start_throwaway_postgres "$TSE_PG_CONTAINER" "$TSE_PG_PORT"

  "$WORK_DIR/fiskaly-test" aufraeumen

  # The suite's reset keeps this serial number, so the client registered here matches the Kasse.
  local seriennummer tss tss_id client_id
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
}

run_wizard() {
  "$WORK_DIR/fiskaly-test" aufraeumen

  info "Setting up a TEST TSS in the browser; the output follows after the run ..."
  local ausgabe="$WORK_DIR/ausgabe.log" status=0
  # Traces, browser profile and downloads may hold the secrets, so they land in WORK_DIR too.
  mkdir "$WORK_DIR/tmp"
  TMPDIR="$WORK_DIR/tmp" "$SCRIPT_DIR/e2e-stack.sh" \
    pnpm --dir "$PROJECT_ROOT/e2e" exec playwright test \
    --config playwright.live.config.ts --output "$WORK_DIR/playwright" >"$ausgabe" 2>&1 || status=$?

  if ! schwaerze "$FISKALY_TEST_API_KEY" "$FISKALY_TEST_API_SECRET" \
    "$(read_env puk "$JOTTI_TSE_GEHEIMNISSE")" "$(read_env adminPin "$JOTTI_TSE_GEHEIMNISSE")" <"$ausgabe"; then
    error "The output held a secret, shown as *** above."
    status=1
  fi
  ((status == 0)) || fatal "The TSE setup in the browser failed."
  [[ -s "$JOTTI_TSE_GEHEIMNISSE" ]] || fatal "The run left no TSS to disable."
  info "TSE setup in the browser passed."
}

if [[ "$MODE" == suite ]]; then
  TSE_TSS_FILE="${TSE_TSS_FILE:-$WORK_DIR/tss-id}"
  # The tests run in their package directories, so a relative path would miss.
  if [[ -n "${JOTTI_TSE_LIVE_ABLAGE:-}" ]]; then
    mkdir -p "$JOTTI_TSE_LIVE_ABLAGE"
    JOTTI_TSE_LIVE_ABLAGE="$(cd "$JOTTI_TSE_LIVE_ABLAGE" && pwd)"
    export JOTTI_TSE_LIVE_ABLAGE
  fi
else
  export JOTTI_TSE_GEHEIMNISSE="${JOTTI_TSE_GEHEIMNISSE:-$WORK_DIR/geheimnisse}"
  export E2E_STACK_PORT="${E2E_STACK_PORT:-8094}"
  export E2E_STACK_PROJECT="${E2E_STACK_PROJECT:-jotti-e2e-live}"
fi
trap cleanup EXIT

cd "$PROJECT_ROOT/backend"
go build -tags=integration -o "$WORK_DIR/fiskaly-test" ./cmd/fiskaly-test

"run_$MODE"
