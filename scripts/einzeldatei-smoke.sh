#!/usr/bin/env bash
# einzeldatei-smoke.sh — smoke test and measurement of jotti.exe on a Windows host (Git Bash)
#
# Usage:
#   bash scripts/einzeldatei-smoke.sh messung <jotti.exe> <tsv>
#   bash scripts/einzeldatei-smoke.sh lan <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh dienst <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh laufzeit <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh auswerten <tsv>
#
# Every mode drives the console of the file through a pipe on stdin. "Serving" means that
# https://127.0.0.1/api/health answers 200 and https://127.0.0.1/ serves the app (-k: internal CA).
#
# Modes:
#   messung    requires a host jotti never ran on, appends groesse_bytes to <tsv>, sets jotti up,
#              stops the service, starts it again from the menu and appends erststart_s and
#              folgestart_s (process start until serving), one "<key>\t<value>" line each. An Enter
#              sent during the setup must not close the console. Leaves the service running.
#   lan        checks what the network sees: the status page and the backend answer on loopback
#              only, health answers on the LAN IP with a certificate of the internal CA, and the
#              firewall rule exists. Set ACMEDNS_BASE_URL=http://127.0.0.1:9 when jotti is set up,
#              so the status page names the LAN IP.
#   dienst     requires a running service whose admin has no password yet. Checks the one-time code
#              on the status page, a sale, the password reset in the menu, the restart of a killed
#              Postgres, the service configuration, that no secret reached a log, and the stop.
#   laufzeit   requires a host without the service and the Visual C++ runtime, then sets jotti up
#              and answers the file's prompt: it downloads Microsoft's package, checks its
#              signature and installs it. Data of an earlier run must survive.
#   auswerten  prints the values of <tsv> and fails when one is missing or over its threshold:
#              groesse_bytes 120000000, erststart_s 60, folgestart_s 15,
#              defender_echtzeitschutz not true, defender_funde over 0,
#              defender_signatur_alter_tage over 7.
#              Over the size threshold, trim the Postgres selection first; never compress.
#
# Environment:
#   EINZELDATEI_TIMEOUT   seconds to wait for jotti to serve, for each console text, for the console
#                         to exit and for each PowerShell query, default 120
set -euo pipefail
# mawk follows LC_NUMERIC: under de_DE it reads 60.5 as 60 and compares 9.4 as a string.
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

TIMEOUT="${EINZELDATEI_TIMEOUT:-120}"
API=https://127.0.0.1/api
STATUS_PAGE=http://127.0.0.1:8484/
MENU='Enter allein schliesst nur dieses Fenster'

usage() {
  fatal "Usage: $0 messung <jotti.exe> <tsv> | lan <jotti.exe> | dienst <jotti.exe> | laufzeit <jotti.exe> | auswerten <tsv>"
}

# now_s prints the wall clock in seconds with milliseconds.
now_s() {
  date +%s.%3N
}

# since_s START prints the seconds since START (from now_s) with one decimal.
since_s() {
  awk -v s="$1" -v n="$(now_s)" 'BEGIN { printf "%.1f", n - s }'
}

# expired START SECONDS succeeds once SECONDS have passed since START.
expired() {
  awk -v s="$1" -v n="$(now_s)" -v t="$2" 'BEGIN { exit !(n - s >= t) }'
}

# data_dir prints %PROGRAMDATA%\jotti (folder ID 35) as a Git Bash path.
data_dir() {
  printf '%s/jotti\n' "$(cygpath -F 35)"
}

# postgres_running succeeds while any postgres.exe process exists.
postgres_running() {
  tasklist //FI "IMAGENAME eq postgres.exe" //NH 2>/dev/null | grep -qi 'postgres.exe'
}

# postmaster_pid prints the process ID of the running Postgres; nothing without one.
postmaster_pid() {
  head -n1 "$(data_dir)/pgdata/postmaster.pid" 2>/dev/null | tr -d '\r' || true
}

healthy() {
  curl -kfsS -o /dev/null --max-time 5 "$API/health" 2>/dev/null
}

# app_serves succeeds once health answers 200 and / serves the app's index.html.
app_serves() {
  healthy && curl -kfsS --max-time 5 https://127.0.0.1/ 2>/dev/null | grep -q '<title>jotti</title>'
}

# service_state prints RUNNING, STOPPED or another state; nothing without the service.
service_state() {
  sc.exe query jotti 2>/dev/null | awk '/STATE/ { sub(/\r$/, ""); print $4 }' || true
}

# fail MESSAGE — ends with the logs of the console and the service, one-time passwords masked.
fail() {
  local file
  error "$1"
  if [[ -n "${WORK:-}" ]]; then
    touch "$WORK/end"
  fi
  for file in "${WORK:-/nonexistent}/console.log" "$(data_dir)"/logs/*.log; do
    [[ -f "$file" ]] || continue
    printf -- '--- %s\n' "$file" >&2
    tail -n 60 "$file" | sed -E 's/(Einmalpasswort: *)[0-9]+/\1[redacted]/' >&2
  done
  sc.exe query jotti >&2 || true
  icacls "$(cygpath -w "$(data_dir)/logs")" >&2 || true
  # shellcheck disable=SC2016 # PowerShell variables
  timeout "$TIMEOUT" powershell -NoProfile -Command '
    Get-WinEvent -FilterHashtable @{ LogName = "System", "Application"; Level = 1, 2, 3; StartTime = (Get-Date).AddMinutes(-15) } -MaxEvents 15 |
      Format-List TimeCreated, ProviderName, Id, Message' >&2 || true
  exit 1
}

# console_open EXE — starts EXE with stdin fed from the lines console_say writes.
console_open() {
  [[ -f "$1" ]] || fatal "$1 not found."
  WORK="$(mktemp -d)"
  CONSOLE_LINE=0
  : >"$WORK/input"
  : >"$WORK/console.log"
  # No pipeline: wait on a pipeline's last process also waits for the feeder.
  "$1" < <(
    sent=0
    while [[ ! -e "$WORK/end" ]]; do
      while IFS= read -r line; do
        printf '%s\n' "$line"
        sent=$((sent + 1))
      done < <(tail -n "+$((sent + 1))" "$WORK/input")
      sleep 0.2
    done
  ) >"$WORK/console.log" 2>&1 &
  CONSOLE_PID=$!
}

console_say() {
  sleep 0.3 # the file prints its prompt just before it reads
  printf '%s\n' "$1" >>"$WORK/input"
}

# console_expect TEXT — waits for a line with TEXT after the last expected one.
console_expect() {
  local started line
  started="$(now_s)"
  until line="$(tail -n "+$((CONSOLE_LINE + 1))" "$WORK/console.log" | grep -n -m1 -- "$1")"; do
    kill -0 "$CONSOLE_PID" 2>/dev/null || fail "The console ended before it said \"$1\"."
    ! expired "$started" "$TIMEOUT" || fail "The console did not say \"$1\" within ${TIMEOUT}s."
    sleep 0.3
  done
  CONSOLE_LINE=$((CONSOLE_LINE + ${line%%:*}))
}

# console_close — waits for the menu, sends Enter and requires exit 0.
console_close() {
  local status=0 started
  console_expect "$MENU"
  console_say ''
  started="$(now_s)"
  while kill -0 "$CONSOLE_PID" 2>/dev/null; do
    ! expired "$started" "$TIMEOUT" || fail "The console did not exit within ${TIMEOUT}s after Enter."
    sleep 0.3
  done
  wait "$CONSOLE_PID" || status=$?
  touch "$WORK/end"
  [[ "$status" -eq 0 ]] || fail "The console exited with $status after Enter."
}

# wait_served STARTED — waits until jotti serves; sets SERVED_S to the seconds since STARTED.
wait_served() {
  until app_serves; do
    ! grep -q 'Enter schliesst dieses Fenster' "$WORK/console.log" || fail "The console reports an error."
    kill -0 "$CONSOLE_PID" 2>/dev/null || fail "The console ended before jotti served."
    ! expired "$1" "$TIMEOUT" || fail "jotti did not serve within ${TIMEOUT}s."
    sleep 0.5
  done
  SERVED_S="$(since_s "$1")"
  info "Health and app answer after ${SERVED_S}s."
}

# stop_jotti EXE — menu item 1 of a running jotti; no postgres.exe may be left.
stop_jotti() {
  console_open "$1"
  console_expect 'jotti beenden'
  console_expect "$MENU"
  console_say 1
  console_expect 'jotti ist beendet'
  console_close
  [[ "$(service_state)" == STOPPED ]] || fail "The service is $(service_state) after menu item 1."
  ! postgres_running || fail "postgres.exe still runs after menu item 1."
  info "Menu item 1 stopped the service; no postgres.exe left."
}

mode_messung() {
  local exe="$1" tsv="$2" dir started erststart
  [[ -f "$exe" ]] || fatal "$exe not found."
  # Folder ID 38 is %ProgramFiles%; an earlier run would turn the first start into a later one.
  for dir in "$(data_dir)" "$(cygpath -F 38)/jotti"; do
    [[ ! -e "$dir" ]] || fatal "$dir exists; messung needs a host jotti never ran on."
  done

  # Each value lands as soon as it is known, so a failing later run keeps the earlier ones.
  printf 'groesse_bytes\t%s\n' "$(wc -c <"$exe" | tr -d '[:space:]')" >>"$tsv"
  info "Setting jotti up ..."
  started="$(now_s)"
  console_open "$exe"
  console_expect 'jotti wird eingerichtet'
  console_say ''
  wait_served "$started"
  erststart="$SERVED_S"
  printf 'erststart_s\t%s\n' "$erststart" >>"$tsv"
  console_close
  cat "$WORK/console.log" >&2

  stop_jotti "$exe"
  started="$(now_s)"
  console_open "$exe"
  console_expect 'jotti starten'
  console_expect "$MENU"
  console_say 1
  wait_served "$started"
  printf 'folgestart_s\t%s\n' "$SERVED_S" >>"$tsv"
  console_close
  info "First start ${erststart}s, later start ${SERVED_S}s."
}

mode_lan() {
  local page ip root code port
  healthy || fail "lan needs a running jotti."
  page="$(curl -fsS --max-time 20 "$STATUS_PAGE")" || fail "No status page on 127.0.0.1:8484."
  ip="$(grep -oE 'https://([0-9]{1,3}\.){3}[0-9]{1,3}' <<<"$page" | head -n1)" || true
  ip="${ip#https://}"
  [[ -n "$ip" && "$ip" != 127.* ]] || fail "The status page names no LAN address."
  info "LAN IP $ip."

  # schannel checks revocation, which the internal CA does not offer.
  root="$(data_dir)/caddy/pki/authorities/local/root.crt"
  code="$(curl -sS --ssl-no-revoke --cacert "$root" -o /dev/null -w '%{http_code}' --max-time 10 "https://$ip/api/health")" || true
  [[ "$code" == 200 ]] || fail "https://$ip/api/health answers $code under the internal CA."

  for port in 8484 13000; do
    if curl -sS -o /dev/null --max-time 5 "http://$ip:$port/" 2>/dev/null; then
      fail "Port $port answers on $ip."
    fi
  done
  curl -fsS -o /dev/null --max-time 5 http://127.0.0.1:13000/health || fail "The backend does not answer on 127.0.0.1:13000."
  code="$(curl -sS -H 'Host: boese.example' -o /dev/null -w '%{http_code}' --max-time 5 "$STATUS_PAGE")" || true
  [[ "$code" == 403 ]] || fail "The status page answers a foreign host with $code."

  netsh advfirewall firewall show rule name=jotti-einzeldatei || fail "The firewall rule jotti-einzeldatei is missing."
}

# api PATH JSON [TOKEN] — POSTs and requires 200; the response lands in $BODY.
api() {
  local response status
  response="$(curl -ksS -w '\n%{http_code}' --max-time 15 -X POST -H 'Content-Type: application/json' \
    ${3:+-H "Authorization: Bearer $3"} -d "$2" "$API/$1")" || fail "$1: no answer."
  status="${response##*$'\n'}"
  BODY="${response%$'\n'*}"
  [[ "$status" == 200 ]] || fail "$1: expected 200, got $status: $BODY"
}

# field NAME prints a scalar top-level field of $BODY.
field() {
  sed -nE "s/.*\"$1\"[[:space:]]*:[[:space:]]*\"?([^,}\"]*).*/\1/p" <<<"$BODY" | head -n1
}

# set_password CODE PASSWORD — redeems a one-time code of the admin and logs in; sets TOKEN.
set_password() {
  api auth/set-password "$(printf '{"username":"admin","password":"%s","onetimePassword":"%s"}' "$2" "$1")"
  api auth/login "$(printf '{"username":"admin","password":"%s"}' "$2")"
  TOKEN="$(field token)"
  [[ -n "$TOKEN" ]] || fail "login: no token in the response."
}

# sale TOKEN — one Direktverkauf, as step_sale of ops-smoke.sh.
sale() {
  local produkt variante verkauf
  api admin/update-betreiber '{"vereinsname":"Smoke-Verein","strasse":"Testweg 1","plz":"12345","ort":"Teststadt"}' "$1"
  api admin/kassensitzung-eroeffnen '{"bezeichnung":"smoke","betragCents":0}' "$1"
  api admin/create-produkt '{"name":"Smoke-Produkt","kategorie":"sonstiges","steuersatz":"regel"}' "$1"
  produkt="$(field id)"
  api admin/create-variante "$(printf '{"produktId":%s,"name":"Standard","preisCents":250}' "$produkt")" "$1"
  variante="$(field id)"
  verkauf="$(printf '%04x%04x-%04x-4%03x-8%03x-%04x%04x%04x' "$RANDOM" "$RANDOM" "$RANDOM" $((RANDOM % 4096)) $((RANDOM % 4096)) "$RANDOM" "$RANDOM" "$RANDOM")"
  api service/direktverkauf-taetigen "$(printf '{"verkaufId":"%s","positionen":[{"produktId":%s,"varianteId":%s,"menge":1}],"kommentar":"smoke"}' \
    "$verkauf" "$produkt" "$variante")" "$1"
}

# no_secret_logged SECRET WHAT — requires that SECRET is in no log file and no Windows event.
no_secret_logged() {
  if grep -rqF -- "$1" "$(data_dir)/logs"; then
    fail "$2 is in a log file."
  fi
  # shellcheck disable=SC2016 # PowerShell variables
  SECRET="$1" timeout "$TIMEOUT" powershell -NoProfile -Command '
    $e = Get-WinEvent -FilterHashtable @{ LogName = "Application", "System"; StartTime = (Get-Date).AddHours(-1) } -ErrorAction SilentlyContinue
    if ($e | Where-Object { $_.ToXml().Contains($env:SECRET) }) { exit 1 }' \
    || fail "$2 is in the Windows event log, or the log was not readable within ${TIMEOUT}s."
}

mode_dienst() {
  local exe="$1" code password second page binary started postmaster timeout
  password="Smoke-$RANDOM-$RANDOM!"
  [[ "$(service_state)" == RUNNING ]] || fail "The service is not running without a console: $(service_state)"
  healthy || fail "jotti does not answer without a console."

  page="$(curl -fsS --max-time 20 "$STATUS_PAGE")"
  code="$(sed -nE 's/.*class="code">([0-9]{6})<.*/\1/p' <<<"$page")"
  [[ -n "$code" ]] || fail "The status page shows no one-time code."
  grep -q "/set-password#benutzer=admin&amp;code=$code\"" <<<"$page" || fail "The setup link does not carry the code."
  set_password "$code" "$password"
  page="$(curl -fsS --max-time 20 "$STATUS_PAGE")"
  ! grep -qE "$code|class=\"code\"" <<<"$page" || fail "The status page still shows a code after the password was set."
  no_secret_logged "$code" "The one-time code"
  no_secret_logged "$(read_env POSTGRES_PASSWORD "$(data_dir)/.env")" "The database password"
  info "One-time code redeemed; no secret in a log."

  sale "$TOKEN"
  info "Direktverkauf booked."

  console_open "$exe"
  console_expect "$MENU"
  console_say 2
  console_expect 'Einmalpasswort: [0-9]'
  second="$(sed -nE 's/^Einmalpasswort: ([0-9]{6}).*/\1/p' "$WORK/console.log")"
  console_close
  page="$(curl -fsS --max-time 20 "$STATUS_PAGE")"
  ! grep -q 'class="code"' <<<"$page" || fail "The status page shows a code that no longer counts."
  set_password "$second" "$password-2"
  no_secret_logged "$second" "The reset one-time code"
  info "Menu item 2 reset the admin."

  # Children that end with their postmaster make taskkill complain; the new postmaster is the proof.
  postmaster="$(postmaster_pid)"
  [[ -n "$postmaster" ]] || fail "postmaster.pid names no process."
  taskkill //F //IM postgres.exe >/dev/null || true
  started="$(now_s)"
  sleep 1
  until healthy && [[ -n "$(postmaster_pid)" && "$(postmaster_pid)" != "$postmaster" ]]; do
    ! expired "$started" 30 || fail "health is not back 30s after Postgres was killed."
    sleep 0.5
  done
  info "health is back $(since_s "$started")s after Postgres was killed."

  binary="$(sc.exe qc jotti | tr -d '\r' | sed -nE 's/.*BINARY_PATH_NAME *: "?([^"]*\.exe).*/\1/p')"
  [[ -n "$binary" ]] || fail "The service names no program."
  netsh advfirewall firewall show rule name=jotti-einzeldatei verbose | grep -iqF -- "$binary" \
    || fail "The firewall rule does not name $binary."
  # The service control manager keeps the value there; 0x2bf20 is 180000.
  timeout="$(reg.exe query 'HKLM\SYSTEM\CurrentControlSet\Services\jotti' //v PreshutdownTimeout 2>&1 | tr -d '\r')" || true
  if ! grep -qE 'REG_DWORD +0x2bf20$' <<<"$timeout"; then
    error "$timeout"
    sc.exe qpreshutdowninfo jotti >&2 || true
    fail "The preshutdown timeout is not 180000 ms."
  fi
  info "Firewall rule and service name $binary."

  stop_jotti "$exe"
}

mode_laufzeit() {
  local exe="$1" system dll started had_data=0
  [[ -z "$(service_state)" ]] || fatal "The service jotti exists; laufzeit needs a host without it."
  # Folder ID 37 is System32.
  system="$(cygpath -F 37)"
  for dll in vcruntime140.dll vcruntime140_1.dll msvcp140.dll; do
    [[ ! -e "$system/$dll" ]] || fatal "$system/$dll exists; laufzeit needs a host without the Visual C++ runtime."
  done
  [[ ! -e "$(data_dir)/pgdata" ]] || had_data=1

  started="$(now_s)"
  console_open "$exe"
  console_expect 'Enter stimmt den Lizenzbedingungen zu'
  console_say ''
  wait_served "$started"
  console_close
  cat "$WORK/console.log" >&2
  for dll in vcruntime140.dll vcruntime140_1.dll msvcp140.dll; do
    [[ -e "$system/$dll" ]] || fail "$system/$dll is missing after the installation."
  done
  # An admin with a password proves the old database; a fresh one would show a code.
  if [[ "$had_data" -eq 1 ]] && curl -fsS --max-time 20 "$STATUS_PAGE" | grep -q 'class="code"'; then
    fail "The setup did not keep the existing data."
  fi
  stop_jotti "$exe"
}

mode_auswerten() {
  local tsv="$1"
  [[ -f "$tsv" ]] || fatal "$tsv not found."
  # A line written by PowerShell may end in \r.
  awk -F'\t' '
    function fail(msg) { print "Threshold failed: " msg > "/dev/stderr"; bad = 1 }
    function over(key, max) {
      if (!(key in v) || v[key] !~ /^[0-9]+(\.[0-9]+)?$/) fail(key " is missing or not a number")
      else if (v[key] + 0 > max) fail(key " " v[key] " exceeds " max)
    }
    { sub(/\r$/, "", $2); v[$1] = $2; printf "%s\t%s\n", $1, $2 }
    END {
      over("groesse_bytes", 120000000)
      over("erststart_s", 60)
      over("folgestart_s", 15)
      over("defender_funde", 0)
      over("defender_signatur_alter_tage", 7)
      if (v["defender_echtzeitschutz"] != "true") fail("defender_echtzeitschutz is \"" v["defender_echtzeitschutz"] "\", not true")
      exit bad
    }' "$tsv"
}

[[ $# -ge 1 ]] || usage
case "$1" in
  messung)
    [[ $# -eq 3 ]] || usage
    mode_messung "$2" "$3"
    ;;
  lan)
    [[ $# -eq 2 ]] || usage
    mode_lan
    ;;
  dienst)
    [[ $# -eq 2 ]] || usage
    mode_dienst "$2"
    ;;
  laufzeit)
    [[ $# -eq 2 ]] || usage
    mode_laufzeit "$2"
    ;;
  auswerten)
    [[ $# -eq 2 ]] || usage
    mode_auswerten "$2"
    ;;
  *) usage ;;
esac
