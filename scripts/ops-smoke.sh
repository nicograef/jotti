#!/usr/bin/env bash
# ops-smoke.sh — end-to-end smoke test of the self-hosted production scripts
#
# Usage:
#   ./scripts/ops-smoke.sh install          # prod-init, set-password, login
#   ./scripts/ops-smoke.sh ops              # login, sale, backup, backup-verify, update
#   ./scripts/ops-smoke.sh release VERSION  # install plus sale, receipt, export
#   LOG_FILE=smoke.tsv ./scripts/ops-smoke.sh ops
#
# Every step logs one line on stdout, and to LOG_FILE when set:
#   <unix_ts>\t<step>\t<status: ok|fail>\t<duration_seconds>\t<detail>
# The first failed step aborts the run.
#
# install and release need a FRESH host: prod-init issues the one-time admin password only on the
# first bootstrap. ops logs in with ADMIN_PASSWORD, so run install with it set too. ops and release
# book a real sale into the kassenjournal, so they belong on a test host only. Host provisioning and
# the TLS acceptance stay manual (docs/leitfaden/self-hosting.md). No mode restores a dump or
# deletes a volume.
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

# mktemp gives mode 0700: the files can hold the admin OTP, a password or a valid token.
SMOKE_TMP="$(mktemp -d "${TMPDIR:-/tmp}/ops-smoke.XXXXXX")"
trap 'rm -rf "$SMOKE_TMP"' EXIT

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

log_line() {
  local step="$1" status="$2" duration="$3" detail="${4:-}"
  local line
  line="$(printf '%s\t%s\t%s\t%s\t%s' "$(date +%s)" "$step" "$status" "$duration" "$detail")"
  echo "$line"
  if [[ -n "${LOG_FILE:-}" ]]; then
    echo "$line" >>"$LOG_FILE"
  fi
}

# run_step STEP CMD... — times CMD, logs ok or fail, and aborts the run on failure.
run_step() {
  local step="$1"
  shift
  local start end duration
  start="$(date +%s)"
  if "$@" >"$SMOKE_TMP/step.log" 2>&1; then
    end="$(date +%s)"
    duration=$((end - start))
    log_line "$step" ok "$duration"
    return 0
  fi
  end="$(date +%s)"
  duration=$((end - start))
  log_line "$step" fail "$duration" "output on stderr"
  error "Step '$step' failed after ${duration}s. Output:"
  cat "$SMOKE_TMP/step.log" >&2
  exit 1
}

fail_step() {
  local step="$1" detail="${2:-}"
  log_line "$step" fail 0 "$detail"
  error "Step '$step' failed: $detail"
  exit 1
}

ok_step() {
  local step="$1" duration="$2" detail="${3:-}"
  log_line "$step" ok "$duration" "$detail"
}

# http_post_status URL DATA [AUTH_HEADER] — echoes the HTTP status code; the
# response body lands in $SMOKE_TMP/body.json.
http_post_status() {
  local url="$1" data="$2"
  curl -sS -o "$SMOKE_TMP/body.json" -w '%{http_code}' --max-time 10 \
    -X POST -H 'Content-Type: application/json' ${3:+-H "$3"} -d "$data" "$url" 2>"$SMOKE_TMP/curl.log" || echo 000
}

# post_expect_200 STEP URL DATA [AUTH_HEADER] — sets STEP_DURATION; aborts the run with the redacted
# body unless the status is 200.
post_expect_200() {
  local step="$1" start status
  start="$(date +%s)"
  status="$(http_post_status "$2" "$3" "${4:-}")"
  STEP_DURATION=$(($(date +%s) - start))
  if [[ "$status" != "200" ]]; then
    fail_step "$step" "expected 200, got $status: $(redacted_body)"
  fi
}

# json_field FIELD — prints a top-level scalar of $SMOKE_TMP/body.json without needing jq.
json_field() {
  local field="$1"
  grep -oE "\"${field}\"[[:space:]]*:[[:space:]]*\"?[^,}\"]*\"?" "$SMOKE_TMP/body.json" \
    | head -n1 | sed -E "s/\"${field}\"[[:space:]]*:[[:space:]]*//; s/^\"//; s/\"\$//"
}

# redacted_body — prints $SMOKE_TMP/body.json with "token" masked: no JWT may land in a CI log.
redacted_body() {
  sed -E 's/("token"[[:space:]]*:[[:space:]]*)"[^"]*"/\1"[redacted]"/' "$SMOKE_TMP/body.json" 2>/dev/null
}

MODE="${1:-}"
case "$MODE" in
  install) ;;
  ops)
    [[ -n "${ADMIN_PASSWORD:-}" ]] || { error "ops needs ADMIN_PASSWORD: the admin password set by the install run."; exit 1; }
    ;;
  release)
    RELEASE_VERSION="${2:-}"
    [[ -n "$RELEASE_VERSION" ]] || { error "Usage: $0 release VERSION (e.g. v0.14.0)"; exit 1; }
    ;;
  *)
    error "Usage: $0 <install|ops|release> [VERSION]"
    exit 1
    ;;
esac

PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

require_docker_stack "$COMPOSE_FILE"

DOMAIN="$(read_env JOTTI_DOMAIN)"
BASE_URL="${JOTTI_BASE_URL:-https://$DOMAIN}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-Sm0ke-Test-$(date +%s)!}"

info "Mode: $MODE"
info "Base URL: $BASE_URL"

step_install() {
  # Limits the OTP grep to this run: a host that is not fresh still logs an old, consumed code.
  # The trailing Z matters: `docker compose logs --since` reads a zone-less time as local time.
  local since
  since="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

  run_step "prod-init" "$SCRIPT_DIR/prod-init.sh"

  local start end duration
  start="$(date +%s)"
  local otp
  otp="$(admin_otp_from_logs "$COMPOSE_FILE" "$since")"
  end="$(date +%s)"; duration=$((end - start))
  if [[ -z "$otp" ]]; then
    fail_step "parse-admin-otp" "ADMIN-EINMALPASSWORT marker not found in backend logs"
  fi
  ok_step "parse-admin-otp" "$duration"

  post_expect_200 "set-password" "$BASE_URL/api/auth/set-password" \
    "$(printf '{"username":"admin","password":"%s","onetimePassword":"%s"}' "$ADMIN_PASSWORD" "$otp")"
  ok_step "set-password" "$STEP_DURATION"

  step_login
}

step_login() {
  post_expect_200 "login" "$BASE_URL/api/auth/login" \
    "$(printf '{"username":"admin","password":"%s"}' "$ADMIN_PASSWORD")"
  ADMIN_TOKEN="$(json_field token)"
  if [[ -z "$ADMIN_TOKEN" ]]; then
    fail_step "login" "no token in response body"
  fi
  ok_step "login" "$STEP_DURATION"
}

step_ops() {
  run_step "prod-backup" "$SCRIPT_DIR/prod-backup.sh"
  run_step "prod-backup-verify" "$SCRIPT_DIR/prod-backup-verify.sh"
  run_step "prod-update" "$SCRIPT_DIR/prod-update.sh"
}

# step_sale TOKEN — books one Direktverkauf and sets VERKAUF_ID. Creates a product variant, and a
# Kassensitzung unless one is open.
step_sale() {
  local token="$1"
  local auth_header="Authorization: Bearer $token"
  local start end duration status

  # Ohne Betreiber-Stammdaten liefert kassensitzung-eroeffnen 400 betreiber_nicht_konfiguriert.
  # Gesetzt sind nur die Pflichtfelder.
  post_expect_200 "update-betreiber" "$BASE_URL/api/admin/update-betreiber" \
    '{"vereinsname":"Ops-Smoke-Verein","strasse":"Teststraße 1","plz":"12345","ort":"Teststadt"}' "$auth_header"
  ok_step "update-betreiber" "$STEP_DURATION"

  start="$(date +%s)"
  status="$(http_post_status "$BASE_URL/api/admin/kassensitzung-eroeffnen" \
    '{"bezeichnung":"ops-smoke","betragCents":0}' "$auth_header")"
  end="$(date +%s)"; duration=$((end - start))
  if [[ "$status" == "400" && "$(json_field code)" == "kasse_bereits_geoeffnet" ]]; then
    ok_step "kassensitzung-eroeffnen" "$duration" "already open"
  elif [[ "$status" != "200" ]]; then
    fail_step "kassensitzung-eroeffnen" "expected 200, got $status: $(redacted_body)"
  else
    ok_step "kassensitzung-eroeffnen" "$duration"
  fi

  # Active product names are unique, so every ops rerun names its own product.
  post_expect_200 "create-produkt" "$BASE_URL/api/admin/create-produkt" \
    "$(printf '{"name":"Ops-Smoke-Produkt-%s","kategorie":"sonstiges","steuersatz":"regel"}' "$(date +%s)")" "$auth_header"
  local produkt_id
  produkt_id="$(json_field id)"
  ok_step "create-produkt" "$STEP_DURATION" "id=$produkt_id"

  post_expect_200 "create-variante" "$BASE_URL/api/admin/create-variante" \
    "$(printf '{"produktId":%s,"name":"Standard","preisCents":250}' "$produkt_id")" "$auth_header"
  local variante_id
  variante_id="$(json_field id)"
  ok_step "create-variante" "$STEP_DURATION" "id=$variante_id"

  VERKAUF_ID="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || python3 -c 'import uuid; print(uuid.uuid4())')"
  post_expect_200 "direktverkauf-taetigen" "$BASE_URL/api/service/direktverkauf-taetigen" \
    "$(printf '{"verkaufId":"%s","positionen":[{"produktId":%s,"varianteId":%s,"menge":1}],"kommentar":"ops-smoke"}' "$VERKAUF_ID" "$produkt_id" "$variante_id")" "$auth_header"
  ok_step "direktverkauf-taetigen" "$STEP_DURATION" "verkaufId=$VERKAUF_ID"
}

# step_receipt_export TOKEN — one Kassenbeleg print for step_sale's VERKAUF_ID
# and one DSFinV-K export.
step_receipt_export() {
  local token="$1"
  local auth_header="Authorization: Bearer $token"
  local start end duration status

  # 192.0.2.1 ist eine TEST-NET-1-Adresse (RFC 5737), nie ein echter Drucker. Der Druckauftrag
  # entsteht in der DB auch ohne erreichbaren Drucker.
  post_expect_200 "update-druckstationen" "$BASE_URL/api/admin/update-druckstationen" \
    '{"kategorie":"kassenbeleg","druckerIp":"192.0.2.1"}' "$auth_header"
  ok_step "update-druckstationen" "$STEP_DURATION"

  # "ausstehend" (200, kein Druckauftrag) kommt, solange der asynchrone Worker die TSE-Signatur
  # nicht quittiert hat. Nur "eingereiht" beweist einen Druckauftrag.
  local beleg_status="" attempt
  start="$(date +%s)"
  for attempt in $(seq 1 20); do
    status="$(http_post_status "$BASE_URL/api/service/beleg-drucken" \
      "$(printf '{"verkaufId":"%s"}' "$VERKAUF_ID")" "$auth_header")"
    if [[ "$status" != "200" ]]; then
      fail_step "beleg-drucken" "expected 200, got $status: $(redacted_body)"
    fi
    beleg_status="$(json_field status)"
    if [[ "$beleg_status" == "eingereiht" ]]; then
      break
    fi
    sleep 1
  done
  end="$(date +%s)"; duration=$((end - start))
  if [[ "$beleg_status" != "eingereiht" ]]; then
    fail_step "beleg-drucken" "expected status=eingereiht within ${attempt} attempts, last status field: $beleg_status"
  fi
  ok_step "beleg-drucken" "$duration" "attempts=$attempt"

  post_expect_200 "get-aktive-kassensitzung" "$BASE_URL/api/admin/get-aktive-kassensitzung" '{}' "$auth_header"
  local kassensitzung_nr
  kassensitzung_nr="$(json_field zNr)"
  if ! [[ "$kassensitzung_nr" =~ ^[1-9][0-9]*$ ]]; then
    fail_step "get-aktive-kassensitzung" "no zNr in response: $(redacted_body)"
  fi
  ok_step "get-aktive-kassensitzung" "$STEP_DURATION" "zNr=$kassensitzung_nr"

  start="$(date +%s)"
  status="$(curl -sS -o "$SMOKE_TMP/export.zip" -w '%{http_code}' --max-time 15 \
    -X POST -H 'Content-Type: application/json' -H "$auth_header" \
    -d "$(printf '{"kassensitzungNr":%s}' "$kassensitzung_nr")" "$BASE_URL/api/admin/export/dsfinvk" 2>"$SMOKE_TMP/curl.log" || echo 000)"
  end="$(date +%s)"; duration=$((end - start))
  if [[ "$status" != "200" ]]; then
    fail_step "export-dsfinvk" "expected 200, got $status"
  fi
  ok_step "export-dsfinvk" "$duration" "bytes=$(wc -c <"$SMOKE_TMP/export.zip")"

  # The smoke host has no TSE, so its empty TSE master data is no finding.
  run_step "dsfinvk-pruefen" docker compose -f "$COMPOSE_FILE" exec -T backend \
    jotti dsfinvk-pruefen -ohne-tse - <"$SMOKE_TMP/export.zip"
}

step_security_headers() {
  local start end duration headers
  start="$(date +%s)"
  headers="$(curl -sS -D - -o /dev/null --max-time 10 "$BASE_URL/api/health" 2>"$SMOKE_TMP/curl.log" || true)"
  end="$(date +%s)"; duration=$((end - start))

  local missing=""
  for h in "Content-Security-Policy" "Strict-Transport-Security" "X-Frame-Options" "X-Content-Type-Options"; do
    if ! grep -qi "^${h}:" <<<"$headers"; then
      missing="$missing $h"
    fi
  done

  if [[ -n "$missing" ]]; then
    fail_step "security-headers" "missing:$missing"
  fi
  ok_step "security-headers" "$duration"
}

step_login_rate_limit() {
  local start end duration status got_429=false
  start="$(date +%s)"
  for _ in $(seq 1 40); do
    status="$(http_post_status "$BASE_URL/api/auth/login" '{"username":"ops-smoke-does-not-exist","password":"wrong"}')"
    if [[ "$status" == "429" ]]; then
      got_429=true
      break
    fi
  done
  end="$(date +%s)"; duration=$((end - start))

  if [[ "$got_429" != true ]]; then
    fail_step "login-rate-limit" "no 429 seen after 40 attempts (last status: $status)"
  fi
  ok_step "login-rate-limit" "$duration"
}

case "$MODE" in
  install)
    step_install
    step_security_headers
    step_login_rate_limit
    ;;
  ops)
    step_login
    step_sale "$ADMIN_TOKEN"
    step_ops
    step_security_headers
    step_login_rate_limit
    ;;
  release)
    # The pin changes the .env of the host, so the previous value comes back on exit.
    PREVIOUS_JOTTI_VERSION="$(read_env JOTTI_VERSION)"
    restore_jotti_version() {
      # An empty previous value is written back too; without a JOTTI_VERSION line both sed calls match nothing.
      sed -i.bak "s/^JOTTI_VERSION=.*/JOTTI_VERSION=$PREVIOUS_JOTTI_VERSION/" .env && rm -f .env.bak
      rm -rf "$SMOKE_TMP"
    }
    trap restore_jotti_version EXIT

    info "Pinning JOTTI_VERSION=$RELEASE_VERSION for the release smoke run..."
    sed -i.bak "s/^JOTTI_VERSION=.*/JOTTI_VERSION=$RELEASE_VERSION/" .env && rm -f .env.bak
    step_install
    step_sale "$ADMIN_TOKEN"
    step_receipt_export "$ADMIN_TOKEN"
    step_security_headers
    step_login_rate_limit
    ;;
esac

echo "" >&2
info "Ops smoke ($MODE) completed — all steps ok."
