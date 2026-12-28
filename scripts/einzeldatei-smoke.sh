#!/usr/bin/env bash
# einzeldatei-smoke.sh — smoke test and measurement of jotti.exe on a Windows host (Git Bash)
#
# Usage:
#   bash scripts/einzeldatei-smoke.sh messung <jotti.exe> <tsv>
#   bash scripts/einzeldatei-smoke.sh lan <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh dienst <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh betrieb <old.exe> <new.exe> <broken.exe>
#   bash scripts/einzeldatei-smoke.sh uebernahme <jotti.exe> <docker.exe> <folder>
#   bash scripts/einzeldatei-smoke.sh laufzeit <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh einrichten <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh link
#   bash scripts/einzeldatei-smoke.sh auswerten <tsv>
#
# Every mode drives the console of the file through a pipe on stdin. "Serving" means that
# https://127.0.0.1/api/health answers 200 and https://127.0.0.1/ serves the app (-k: internal CA).
#
# Modes:
#   messung    requires a host jotti never ran on, appends groesse_bytes to <tsv>, sets jotti up,
#              stops the service, starts it again from the menu and appends erststart_s and
#              folgestart_s (process start until serving), one "<key>\t<value>" line each. An Enter
#              sent during the setup must not close the console. The file properties must name the
#              version that health answers. Leaves the service running.
#   lan        checks what the network sees: the status page and the backend answer on loopback
#              only, health answers on the LAN IP with a certificate of the internal CA, and the
#              firewall rule exists. Set ACMEDNS_BASE_URL=http://127.0.0.1:9 when jotti is set up,
#              so the status page names the LAN IP.
#   dienst     requires a running service whose admin has no password yet. Checks the one-time code
#              on the status page, a sale, a Bon on port 9100, the password reset in the menu, the
#              restart of a killed Postgres and of a killed service, the service configuration, that
#              no secret reached a log, and the stop.
#   betrieb    sets an existing installation aside, then walks a club's years: setup over planted
#              secrets, update, refused downgrade, failed update, restore, backup to a folder,
#              a service killed during a restore, a restore whose update fails, removal beside an
#              orphaned Postgres, restore on a "new" computer, a .sql of v0.19.1, repair, a backup
#              newer than the installed version, an empty Kasse after a lost database. After every
#              step the bookings are compared.
#              <broken.exe> carries a migration that fails. Leaves the club's data without the service.
#   uebernahme sets an existing installation aside, then takes over the data in <folder>, which
#              uebernahme-quelle.sh read from a real Docker installation. <docker.exe> stands in for
#              Docker Desktop (windows/einzeldatei/testdata/docker). Refusal, open Kassensitzung,
#              deviating data, a killed service whose Postgres does not stop, a killed console and a
#              Docker proxy that takes port 443 during the first start must each leave the Docker
#              installation running as before; after the takeover the club logs in, keeps its TSE
#              configuration and sells.
#              Leaves the club's data and the stopped service.
#   laufzeit   requires a host without the service and the Visual C++ runtime, then sets jotti up
#              and answers the file's prompt: it downloads Microsoft's package, checks its
#              signature and installs it. Data of an earlier run must survive.
#   einrichten sets jotti up and closes the console once health answers and the status page shows a
#              one-time code. Agrees to Microsoft's licence where the Visual C++ runtime is missing.
#   link       prints the setup link of the status page, which carries the one-time code: for a
#              variable only, never for a log.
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
# UTF-8, because under plain C cygpath prints an umlaut in the ANSI code page.
export LC_ALL=C.UTF-8

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

TIMEOUT="${EINZELDATEI_TIMEOUT:-120}"
API=https://127.0.0.1/api
STATUS_PAGE=http://127.0.0.1:8484/
MENU='Enter allein schliesst nur dieses Fenster'

usage() {
  fatal "Usage: $0 messung <jotti.exe> <tsv> | lan <jotti.exe> | dienst <jotti.exe> | betrieb <old.exe> <new.exe> <broken.exe> | uebernahme <jotti.exe> <docker.exe> <folder> | laufzeit <jotti.exe> | einrichten <jotti.exe> | link | auswerten <tsv>"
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

# file_version EXE prints the product version in the file properties of EXE.
file_version() {
  # shellcheck disable=SC2016 # PowerShell variables
  FILE="$(cygpath -aw "$1")" timeout "$TIMEOUT" powershell -NoProfile -Command '
    $v = (Get-Item -LiteralPath $env:FILE).VersionInfo
    if ($v.ProductName -eq "jotti" -and $v.LegalCopyright) { $v.ProductVersion }' | tr -d '\r'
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

# console_close [STATUS TEXT] — waits for TEXT, default the menu, sends Enter and requires exit STATUS, default 0.
console_close() {
  local want="${1:-0}" status=0 started
  console_expect "${2:-$MENU}"
  console_say ''
  started="$(now_s)"
  while kill -0 "$CONSOLE_PID" 2>/dev/null; do
    ! expired "$started" "$TIMEOUT" || fail "The console did not exit within ${TIMEOUT}s after Enter."
    sleep 0.3
  done
  wait "$CONSOLE_PID" || status=$?
  touch "$WORK/end"
  [[ "$status" -eq "$want" ]] || fail "The console exited with $status after Enter, expected $want."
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
  local exe="$1" tsv="$2" dir started erststart version
  [[ -f "$exe" ]] || fatal "$exe not found."
  version="$(file_version "$exe")"
  [[ -n "$version" ]] || fail "The file properties lack product name, version or copyright."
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
  curl -kfsS --max-time 10 "$API/health" | grep -qF "\"$version\"" || fail "health does not name $version, the version in the file properties."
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
  login "$2"
}

# sale TOKEN [NAME] — one Direktverkauf, as step_sale of ops-smoke.sh; with NAME a further one of a
# product of that name in the open Kassensitzung.
sale() {
  local produkt variante verkauf
  api admin/update-betreiber '{"vereinsname":"Smoke-Verein","strasse":"Testweg 1","plz":"12345","ort":"Teststadt"}' "$1"
  [[ -n "${2:-}" ]] || api admin/kassensitzung-eroeffnen '{"bezeichnung":"smoke","betragCents":0}' "$1"
  api admin/create-produkt "$(printf '{"name":"Smoke-Produkt%s","kategorie":"sonstiges","steuersatz":"regel"}' "${2:+-$2}")" "$1"
  produkt="$(field id)"
  api admin/create-variante "$(printf '{"produktId":%s,"name":"Standard","preisCents":250}' "$produkt")" "$1"
  variante="$(field id)"
  verkauf="$(printf '%04x%04x-%04x-4%03x-8%03x-%04x%04x%04x' "$RANDOM" "$RANDOM" "$RANDOM" $((RANDOM % 4096)) $((RANDOM % 4096)) "$RANDOM" "$RANDOM" "$RANDOM")"
  api service/direktverkauf-taetigen "$(printf '{"verkaufId":"%s","positionen":[{"produktId":%s,"varianteId":%s,"menge":1}],"kommentar":"smoke"}' \
    "$verkauf" "$produkt" "$variante")" "$1"
}

# no_secret_logged SECRET WHAT — requires that SECRET is in no log file and no Windows event. Six digits
# also occur by chance inside a longer number, such as the fraction of a timestamp.
no_secret_logged() {
  local found=0
  grep -rqE -- "(^|[^0-9])$1([^0-9]|\$)" "$(data_dir)/logs" || found=$?
  [[ "$found" -ne 0 ]] || fail "$2 is in a log file."
  [[ "$found" -eq 1 ]] || fail "The log files are not readable."
  found=0
  # shellcheck disable=SC2016 # PowerShell variables
  SECRET="$1" timeout "$TIMEOUT" powershell -NoProfile -Command '
    $e = Get-WinEvent -FilterHashtable @{ LogName = "Application", "System"; StartTime = (Get-Date).AddHours(-1) } -ErrorAction SilentlyContinue
    if (-not $e) { exit 2 }
    $secret = "(?<![0-9])" + [regex]::Escape($env:SECRET) + "(?![0-9])"
    $hit = $e | Where-Object { ($_.ToXml() -replace "(?s)<System>.*?</System>") -match $secret } | Select-Object -First 1
    if ($hit) { "Event $($hit.Id) of $($hit.ProviderName)"; exit 3 }' || found=$?
  case "$found" in
    0) ;;
    3) fail "$2 is in the Windows event log." ;;
    *) fail "The Windows event log is not readable (exit code $found)." ;;
  esac
}

# firewall_names PROGRAM requires that the firewall rule opens exactly PROGRAM.
firewall_names() {
  local program
  program="$(netsh advfirewall firewall show rule name=jotti-einzeldatei verbose | tr -d '\r' | sed -nE 's/^Program: +//p')"
  [[ "${program,,}" == "${1,,}" ]] || fail "The firewall rule names \"$program\", expected $1."
}

# service_pid prints the process ID of the service, 0 while it is stopped.
service_pid() {
  sc.exe queryex jotti | awk '/PID/ { sub(/\r$/, ""); print $3 }'
}

# print_testbon TOKEN — a listener on port 9100 stands in for the printer and must get a Bon.
print_testbon() {
  local out listener status=0
  out="$(mktemp)"
  # shellcheck disable=SC2016 # PowerShell variables
  BON="$(cygpath -w "$out")" timeout "$TIMEOUT" powershell -NoProfile -Command '
    $l = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 9100); $l.Start()
    $a = $l.AcceptTcpClientAsync(); if (-not $a.Wait(60000)) { exit 1 }
    $s = $a.Result.GetStream(); $s.ReadTimeout = 20000; $m = [IO.MemoryStream]::new(); $b = [byte[]]::new(4096)
    try { while (($n = $s.Read($b, 0, 4096)) -gt 0) { $m.Write($b, 0, $n) } } catch { }
    [IO.File]::WriteAllBytes($env:BON, $m.ToArray())' &
  listener=$!
  sleep 3 # PowerShell needs a moment until it listens; the relay repeats a missed Bon
  api admin/update-druckstationen '{"kategorie":"sonstiges","druckerIp":"127.0.0.1","bonmodus":"pro_position"}' "$1"
  api admin/testbon-drucken '{"kategorie":"sonstiges"}' "$1"
  wait "$listener" || status=$?
  [[ "$status" -eq 0 && "$(wc -c <"$out")" -gt 50 ]] || fail "The relay printed no Bon on port 9100."
  info "The relay printed a Bon of $(wc -c <"$out" | tr -d '[:space:]') bytes."
}

mode_dienst() {
  local exe="$1" code password second page binary started postmaster timeout pid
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
  no_secret_logged "$(read_env POSTGRES_PASSWORD "$(data_dir)/zugang/zugangsdaten.env")" "The database password"
  info "One-time code redeemed; no secret in a log."

  sale "$TOKEN"
  info "Direktverkauf booked."
  print_testbon "$TOKEN"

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
  firewall_names "$binary"
  # The service control manager keeps the value there; 0x2bf20 is 180000.
  timeout="$(reg.exe query 'HKLM\SYSTEM\CurrentControlSet\Services\jotti' //v PreshutdownTimeout 2>&1 | tr -d '\r')" || true
  if ! grep -qE 'REG_DWORD +0x2bf20$' <<<"$timeout"; then
    error "$timeout"
    sc.exe qpreshutdowninfo jotti >&2 || true
    fail "The preshutdown timeout is not 180000 ms."
  fi
  info "Firewall rule and service name $binary."

  pid="$(service_pid)"
  taskkill //F //PID "$pid" >/dev/null
  started="$(now_s)"
  until [[ "$(service_pid)" != "$pid" && "$(service_state)" == RUNNING ]] && healthy; do
    ! expired "$started" 60 || fail "The service is not back 60s after its process was killed."
    sleep 0.5
  done
  info "The service is back $(since_s "$started")s after its process was killed."

  stop_jotti "$exe"
}

# bookings TOKEN prints every Direktverkauf the database holds.
bookings() {
  api service/get-direktverkauf-historie '{}' "$1"
  grep -q '"verkaufId"' <<<"$BODY" || fail "The history holds no booking."
  printf '%s\n' "$BODY"
}

# login PASSWORD [USER] sets TOKEN, for the admin by default.
login() {
  api auth/login "$(printf '{"username":"%s","password":"%s"}' "${2:-admin}" "$1")"
  TOKEN="$(field token)"
  [[ -n "$TOKEN" ]] || fail "login: no token in the response."
}

# pgdata_owned WHEN — requires that pgdata belongs to the service.
pgdata_owned() {
  local owner
  # shellcheck disable=SC2016 # PowerShell variables
  owner="$(DIR="$(cygpath -w "$(data_dir)/pgdata")" timeout "$TIMEOUT" powershell -NoProfile -Command '(Get-Acl -LiteralPath $env:DIR).Owner' | tr -d '\r')"
  [[ "$owner" == 'NT SERVICE\jotti' ]] || fail "$1: pgdata belongs to $owner, so the next setup would refuse it."
}

# state_is VERSION BOOKINGS WHEN — requires that VERSION serves exactly BOOKINGS (for the admin with
# $PASSWORD), that the firewall opens its program, and that pgdata belongs to the service.
state_is() {
  local version="$1" got
  wait_healthy "$3"
  curl -kfsS --max-time 10 "$API/health" | grep -qF "\"$version\"" || fail "$3: health does not name $version."
  login "$PASSWORD"
  got="$(bookings "$TOKEN")" || exit 1
  [[ "$got" == "$2" ]] || fail "$3: the bookings differ. Expected: $2. Got: $got"
  firewall_names "$(cygpath -w "$(cygpath -F 38)/jotti/$version/jotti.exe")"
  pgdata_owned "$3"
  info "$3: $version runs with the expected bookings."
}

wait_healthy() {
  local started
  started="$(now_s)"
  until healthy; do
    ! expired "$started" 30 || fail "$1: jotti does not answer."
    sleep 0.5
  done
}

# refused EXE TEXT — requires that EXE says TEXT and ends with exit 1.
refused() {
  console_open "$1"
  console_expect "$2"
  console_close 1 'Enter schliesst dieses Fenster'
}

# status_code prints the one-time code on the status page; nothing without one.
status_code() {
  curl -fsS --max-time 20 "$STATUS_PAGE" | sed -nE 's/.*class="code">([0-9]{6})<.*/\1/p'
}

# setup_fresh EXE — sets jotti up on an empty data folder and gives the admin $PASSWORD.
setup_fresh() {
  local code
  console_open "$1"
  console_expect 'jotti wird eingerichtet'
  wait_served "$(now_s)"
  console_close
  code="$(status_code)"
  [[ -n "$code" ]] || fail "The status page shows no one-time code."
  set_password "$code" "$PASSWORD"
}

# save_to EXE FOLDER — menu item 5 with FOLDER.
save_to() {
  console_open "$1"
  console_expect "$MENU"
  console_say 5
  console_expect 'In welchen Ordner?'
  console_say "$(cygpath -w "$2")"
  console_expect 'Gesichert: '
  console_close
}

# wait_for_file FILE WHAT — returns at once when FILE appears. It starts no process: what follows must
# come before a restore ends, which can be 0.7 s after Postgres starts.
wait_for_file() {
  local deadline=$((SECONDS + TIMEOUT))
  until [[ -e "$1" ]]; do
    ((SECONDS < deadline)) || fail "$2 within ${TIMEOUT}s."
  done
}

# kill_service PID — kills the service; its Postgres must survive as an orphan. Windows may not restart
# the service, as after its third crash; it would do so five seconds after the kill.
kill_service() {
  taskkill //F //PID "$1" >/dev/null || [[ "$(service_pid)" == 0 ]] || fail "The service was not killed."
  sc.exe config jotti start= disabled >/dev/null
  postgres_running || fail "Postgres ended with the service, so there is no orphan."
}

# crash_restore EXE FILE FOLDER [console] — starts a restore of FILE, a Windows path, and kills the
# service, with "console" the console too, once Postgres runs on FOLDER of the data folder.
crash_restore() {
  local data started pid=''
  data="$(data_dir)"
  console_open "$1"
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  console_say "$2"
  console_expect 'Jetzt zurueckspielen?'
  console_say j
  console_expect 'jotti startet'
  started="$(now_s)"
  if [[ "$3" == pgdata ]]; then
    # Until the swap, pgdata is the old database.
    until grep -q '"fertig":true' "$data/auftraege/zurueckspielen.json" 2>/dev/null; do
      ! expired "$started" "$TIMEOUT" || fail "The restore did not swap the databases within ${TIMEOUT}s."
      sleep 0.1
    done
    pid="$(service_pid)"
  fi
  wait_for_file "$data/$3/postmaster.pid" "Postgres did not start on $3"
  [[ -n "$pid" ]] || pid="$(service_pid)"
  if [[ "${4:-}" == console ]]; then
    # First, or it would see the service end and go back on its own. The service may share the image name.
    taskkill //F //IM "$(basename "$1")" >/dev/null
    wait "$CONSOLE_PID" || true
    touch "$WORK/end"
  fi
  kill_service "$pid"
  [[ -e "$data/auftraege/zurueckspielen.json" ]] || fail "The restore was complete before the service was killed."
  info "The service was killed while Postgres ran on $3."
}

# open_restore VERSION — leaves a restore that cannot finish and has no version to go back to.
open_restore() {
  local data
  data="$(data_dir)"
  printf 'PGDMP' >"$data/auftraege/einspielen-halb.dump"
  printf '{"datei":"%s","version":"%s","vorher":"","letzteVersion":"%s"}' \
    "$(cygpath -w "$data/auftraege/einspielen-halb.dump" | sed 's/\\/\\\\/g')" "$1" "$1" >"$data/auftraege/zurueckspielen.json"
}

# restore EXE FILE — menu item 3 with FILE, a Windows path or the name of a file in backups.
restore() {
  local choice="$2"
  console_open "$1"
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  if [[ "$choice" != *\\* ]]; then
    choice="$(sed -nE "s/^  ([0-9]+)  $2.*/\1/p" "$WORK/console.log" | tail -n1)"
    [[ -n "$choice" ]] || fail "The menu does not list $2."
  fi
  console_say "$choice"
  console_expect 'Jetzt zurueckspielen?'
  console_say j
  console_expect 'Das Backup ist zurueckgespielt'
  console_close
}

# removed EXE — menu item 4; only the data folder may be left.
removed() {
  console_open "$1"
  console_expect "$MENU"
  console_say 4
  console_expect 'jotti von diesem Rechner entfernen?'
  console_say j
  console_expect 'jotti ist entfernt'
  console_close 0 'Enter allein schliesst dieses Fenster'
  [[ -z "$(service_state)" ]] || fail "The service still exists after the removal."
  ! postgres_running || fail "postgres.exe still runs after the removal."
  [[ -z "$(ls -A "$(cygpath -F 38)/jotti" 2>/dev/null)" ]] || fail "Program files are left after the removal."
  ! netsh advfirewall firewall show rule name=jotti-einzeldatei >/dev/null || fail "The firewall rule is left after the removal."
  [[ -d "$(data_dir)" ]] || fail "The removal deleted the data folder."
}

mode_betrieb() {
  local old="$1" new="$2" broken="$3" data first second later dump stick backup newer password set_aside pg_dump before docker
  local v_old v_new v_broken
  v_old="$(file_version "$old")"
  v_new="$(file_version "$new")"
  v_broken="$(file_version "$broken")"
  [[ -n "$v_old" && -n "$v_new" && -n "$v_broken" ]] || fatal "betrieb reads the versions from the file properties; one file has none."
  data="$(data_dir)"
  PASSWORD="Smoke-$RANDOM-$RANDOM!"
  if [[ -n "$(service_state)" ]]; then
    removed "$old"
    info "Menu item 4 removed the installation and kept the data."
  fi
  [[ ! -e "$data" ]] || mv "$data" "$data-vorher"

  # Another user prepared the folder: its secrets must not become ours.
  mkdir -p "$data/zugang"
  printf 'JWT_SECRET=untergeschoben\n' >"$data/zugang/zugangsdaten.env"
  icacls "$(cygpath -w "$data")" //setowner '*S-1-5-32-544' //T >/dev/null
  password="$PASSWORD"
  setup_fresh "$old"
  ! grep -q untergeschoben "$data/zugang/zugangsdaten.env" || fail "The setup adopted planted secrets."
  set_aside="$(find "$data" -maxdepth 1 -name 'zugang-vorgefunden-*')"
  [[ -n "$set_aside" ]] || fail "The planted secrets are gone instead of renamed."
  sale "$TOKEN"
  first="$(bookings "$TOKEN")" || exit 1
  state_is "$v_old" "$first" "Setup"

  # A second double-click while the first window is open.
  console_open "$old"
  console_expect "$MENU"
  # The || true keeps the exit code 1 of the refused window from ending the script.
  { timeout "$TIMEOUT" "$old" </dev/null || true; } | grep -q 'schon in einem anderen Fenster offen' || fail "A second window opened a second console."
  console_say ''
  wait "$CONSOLE_PID" || fail "The first window did not survive the second."
  touch "$WORK/end"

  console_open "$new"
  console_expect "Jetzt auf $v_new aktualisieren?"
  console_say j
  console_expect "jotti ist jetzt auf Version $v_new"
  console_close
  state_is "$v_new" "$first" "Update"
  dump="$(find "$data/backups" -name "jotti-*-$v_old.dump")"
  [[ -s "$dump" ]] || fail "The update left no backup."

  refused "$old" 'Start verweigert'
  state_is "$v_new" "$first" "Refused old version"

  console_open "$broken"
  console_expect "Jetzt auf $v_broken aktualisieren?"
  console_say j
  console_expect "jotti $v_new laeuft wieder mit allen Daten"
  console_close 1 'Enter schliesst dieses Fenster'
  state_is "$v_new" "$first" "Failed update"
  [[ -n "$(find "$data" -maxdepth 1 -name 'pgdata-verworfen-*')" ]] || fail "The database of the failed update is gone."

  # The size stays the same, so the setup keeps this pg_dump.exe and only the backup fails.
  pg_dump="$(cygpath -F 38)/jotti/$v_broken/postgres/bin/pg_dump.exe"
  tr '\0' 'x' <"$pg_dump" >"$pg_dump.junk"
  mv "$pg_dump.junk" "$pg_dump"
  before="$(find "$data" -maxdepth 2 \( -name 'pgdata-*' -o -name '*.dump*' \) | sort)"
  console_open "$broken"
  console_expect "Jetzt auf $v_broken aktualisieren?"
  console_say j
  console_expect 'ohne Backup keine Migration'
  console_expect "jotti $v_new laeuft wieder mit allen Daten"
  console_close 1 'Enter schliesst dieses Fenster'
  state_is "$v_new" "$first" "Failed backup"
  [[ "$(find "$data" -maxdepth 2 \( -name 'pgdata-*' -o -name '*.dump*' \) | sort)" == "$before" ]] \
    || fail "The failed backup changed the databases or the backups."

  sale "$TOKEN" zweites
  second="$(bookings "$TOKEN")" || exit 1
  [[ "$second" != "$first" ]] || fail "The second sale is not in the history."
  newer="$(mktemp -d)"
  save_to "$new" "$newer"
  newer="$(find "$newer" -name "jotti-*-$v_new.dump")"
  [[ -s "$newer" ]] || fail "Menu item 5 of $v_new left no backup."
  restore "$new" "$(basename "$dump")"
  state_is "$v_old" "$first" "Restore"
  console_open "$old"
  console_close
  info "A double-click after the restore shows the menu."

  # The data folder of a club's USB stick: with a blank and an umlaut.
  stick="$(mktemp -d)/Süd Stick"
  mkdir "$stick"
  head -c "$(($(wc -c <"$dump") * 9 / 10))" "$dump" >"$stick/halb.dump"
  console_open "$old"
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  console_say "$(cygpath -w "$stick/halb.dump")"
  console_expect 'laesst sich nicht einspielen'
  console_expect "$MENU"
  console_say 5
  console_expect 'In welchen Ordner?'
  console_say "$(cygpath -w "$stick")"
  console_expect 'Gesichert: '
  console_close
  backup="$(find "$stick" -name "jotti-*-$v_old.dump")"
  [[ -s "$backup" ]] || fail "Menu item 5 left no backup in the folder."
  state_is "$v_old" "$first" "Refused half backup"

  # A restore that cannot finish and has no version to go back to, met by a newer file.
  stop_jotti "$old"
  open_restore "$v_old"
  console_open "$new"
  console_expect 'ist noch offen'
  console_expect "Jetzt auf $v_new aktualisieren?"
  console_say j
  console_expect 'nicht einspielbar'
  console_expect 'mit n antworten'
  console_close 1 'Enter schliesst dieses Fenster'
  console_open "$new"
  console_expect "Jetzt auf $v_new aktualisieren?"
  console_say n
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  console_say "$(cygpath -w "$backup")"
  console_expect 'Jetzt zurueckspielen?'
  console_say j
  console_expect 'Das Backup ist zurueckgespielt'
  console_close
  state_is "$v_old" "$first" "Way out of an open restore"

  # The window died between the stop and the order.
  stop_jotti "$old"
  printf '{"datei":"%s"}' "$(cygpath -m "$backup")" >"$data/auftraege/zurueckspielen-beginn.json"
  console_open "$old"
  console_expect 'Es ist nichts eingespielt, eure Daten sind wie vorher'
  console_expect "$MENU"
  console_say 1
  console_expect 'jotti laeuft'
  console_close
  state_is "$v_old" "$first" "Interrupted restore"

  # The service dies between the swap and its first healthy answer.
  sale "$TOKEN" drittes
  later="$(bookings "$TOKEN")" || exit 1
  crash_restore "$old" "$(cygpath -w "$backup")" pgdata
  console_expect "jotti $v_old laeuft wieder mit dem vorigen Stand"
  console_close
  state_is "$v_old" "$later" "Service killed during a restore"

  # The club declines the update and restores a .sql with the newer file, which does not come up.
  console_open "$broken"
  console_expect "Jetzt auf $v_broken aktualisieren?"
  console_say n
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  console_say "$(cygpath -w "$SCRIPT_DIR/../windows/einzeldatei/testdata/jotti-v0.19.1.sql")"
  console_expect "Dabei wird jotti von $v_old auf $v_broken aktualisiert"
  console_expect 'Jetzt zurueckspielen?'
  console_say j
  console_expect "jotti $v_old laeuft wieder mit dem vorigen Stand"
  console_close
  state_is "$v_old" "$later" "Failed update by a restore"

  # The computer lost console and service halfway through a restore; the club removes jotti instead.
  crash_restore "$old" "$(cygpath -w "$backup")" pgdata-einspielen console
  removed "$old"
  [[ -s "$data/pgdata/PG_VERSION" ]] || fail "The removal beside an orphan took the database."
  mv "$data" "$data-alter-rechner"
  # Docker Desktop is there but does not answer: only a clear "never" sets up an empty database.
  docker="$(cygpath -F 38)/Docker/Docker"
  mkdir -p "$docker"
  console_open "$old"
  console_expect 'Lief jotti auf diesem Rechner noch nie'
  console_say ''
  console_expect 'Bitte Docker Desktop starten'
  console_close 1 'Enter schliesst dieses Fenster'
  [[ ! -e "$data/pgdata" ]] || fail "The refused setup created a database."
  console_open "$old"
  console_expect 'Lief jotti auf diesem Rechner noch nie'
  console_say nie
  console_expect 'jotti laeuft'
  console_close
  rmdir "$docker"
  removed "$old"
  mv "$data" "$data-nie"
  # Traces of an installation whose database is nowhere.
  mkdir "$data"
  printf 'JWT_SECRET=docker\n' >"$data/.env"
  icacls "$(cygpath -w "$data")" //setowner '*S-1-5-32-544' //T >/dev/null
  console_open "$old"
  console_expect 'aber seine Datenbank fehlt'
  console_say neun
  console_expect 'Nichts geaendert'
  console_close 1 'Enter schliesst dieses Fenster'
  [[ ! -e "$data/pgdata" ]] || fail "An empty database was created beside old traces."
  mv "$data" "$data-spuren"
  setup_fresh "$old"
  restore "$old" "$(cygpath -w "$backup")"
  state_is "$v_old" "$first" "Restore on a new computer"

  restore "$old" "$(cygpath -w "$SCRIPT_DIR/../windows/einzeldatei/testdata/jotti-v0.19.1.sql")"
  PASSWORD='Smoke-v0.19.1!'
  login "$PASSWORD"
  first="$(bookings "$TOKEN")" || exit 1
  [[ "$first" == *'"verkaufId":"0f1e2d3c-4b5a-4978-8695-a4b3c2d1e0f0"'*'"gesamtbetragCents":750'* ]] \
    || fail "The booking of v0.19.1 is missing: $first"
  state_is "$v_old" "$first" "Restore of v0.19.1"

  stop_jotti "$old"
  rm "$(cygpath -F 38)/jotti/$v_old/postgres/bin/psql.exe"
  # Only the service itself creates pgdata; an administrator's folder may come from anywhere.
  icacls "$(cygpath -w "$data/pgdata")" //setowner '*S-1-5-32-544' >/dev/null
  refused "$old" 'Die Datenbank wurde nicht von jotti auf diesem Rechner angelegt'
  icacls "$(cygpath -w "$data/pgdata")" //setowner 'NT SERVICE\jotti' >/dev/null
  console_open "$old"
  console_expect 'Sie wird repariert'
  console_close
  state_is "$v_old" "$first" "Repair"

  # The club declines the update, an open restore cannot finish, and its backup is from the newer version.
  stop_jotti "$old"
  open_restore "$v_old"
  console_open "$new"
  console_expect 'ist noch offen'
  console_expect "Jetzt auf $v_new aktualisieren?"
  console_say n
  console_expect "$MENU"
  console_say 3
  console_expect 'Zahl oder Pfad einer eigenen Datei'
  console_say "$(cygpath -w "$newer")"
  console_expect "mit jotti $v_new"
  console_expect 'Jetzt zurueckspielen?'
  console_say j
  console_expect 'Das Backup ist zurueckgespielt'
  console_close
  PASSWORD="$password"
  state_is "$v_new" "$second" "Restore of a newer backup"

  # The club renamed pgdata, as the refusal of a foreign owner asks; the repair then sets up an empty Kasse.
  stop_jotti "$new"
  rm "$(cygpath -F 38)/jotti/$v_new/postgres/bin/psql.exe"
  mv "$data/pgdata" "$data/pgdata-umbenannt"
  console_open "$new"
  console_expect 'Sie wird repariert'
  console_expect 'aber seine Datenbank fehlt'
  console_say neu
  console_expect 'jotti laeuft'
  console_close
  [[ -n "$(status_code)" ]] || fail "The empty Kasse shows no one-time code."
  [[ -s "$data/pgdata-umbenannt/PG_VERSION" ]] || fail "The renamed database is gone."
  removed "$new"
}

# docker_as_before CONTAINERS WHEN — requires exactly CONTAINERS running and nothing of jotti.exe left.
docker_as_before() {
  [[ "$(sort "$UEBERNAHME_QUELLE/laeuft" | xargs)" == "$1" ]] || fail "$2: Docker runs $(xargs <"$UEBERNAHME_QUELLE/laeuft"), before it was $1."
  [[ -z "$(service_state)" ]] || fail "$2: the service jotti is left."
  [[ ! -e "$(data_dir)/pgdata" && ! -e "$(data_dir)/auftraege/uebernahme.json" ]] || fail "$2: the database or the note is left."
  grep -qx 'JWT_SECRET=docker' "$(data_dir)/.env" || fail "$2: the .env of the Docker installation changed."
  info "$2: the Docker installation runs as before."
}

# offered EXE ANSWER — opens the console and answers the offer of the takeover.
offered() {
  console_open "$1"
  console_expect 'Daten aus der Docker-Installation uebernehmen?'
  console_say "$2"
}

# taken_back WHEN CAUSE — requires that the takeover names CAUSE and goes back to the Docker installation.
taken_back() {
  console_expect "$2"
  console_expect 'Die Uebernahme ist gescheitert'
  console_close 1 'Enter schliesst dieses Fenster'
  docker_as_before "$RUNNING" "$1"
}

# killed_at_dump EXE — kills the console between the stop of the containers and the dump.
killed_at_dump() {
  local started
  touch "$UEBERNAHME_QUELLE/haengt"
  offered "$1" j
  started="$(now_s)"
  until grep -q ' pg_dump ' <(tail -n1 "$UEBERNAHME_QUELLE/befehle.log"); do
    ! expired "$started" "$TIMEOUT" || fail "The takeover did not reach pg_dump within ${TIMEOUT}s."
    sleep 0.5
  done
  taskkill //F //IM "$(basename "$1")" >/dev/null
  taskkill //F //IM docker.exe >/dev/null
  wait "$CONSOLE_PID" || true
  touch "$WORK/end"
  rm "$UEBERNAHME_QUELLE/haengt"
  [[ -z "$(xargs <"$UEBERNAHME_QUELLE/laeuft")" ]] || fail "The containers still ran at the dump."
}

mode_uebernahme() {
  local exe="$1" stub="$2" folder="$3" data bin hosts serial started before proxy pg_ctl pid
  [[ -s "$folder/daten.dump" && -s "$folder/kennzahlen.json" ]] || fatal "$folder holds no data of uebernahme-quelle.sh."
  data="$(data_dir)"
  bin="$(cygpath -F 38)/Docker/Docker/resources/bin"
  [[ ! -e "$bin" ]] || fatal "$bin exists; uebernahme needs a host without Docker Desktop."
  export PROXY_LE_STAGING=1
  UEBERNAHME_QUELLE="$(cygpath -m "$(mktemp -d)")"
  export UEBERNAHME_QUELLE
  cp -r "$folder/." "$UEBERNAHME_QUELLE/"
  # The made-up TSE credentials must not reach fiskaly. Folder ID 37 is System32.
  hosts="$(cygpath -F 37)/drivers/etc/hosts"
  grep -q fiskaly "$hosts" || printf '\r\n127.0.0.1 kassensichv-middleware.fiskaly.com\r\n' >>"$hosts"

  if [[ -n "$(service_state)" ]]; then
    removed "$exe"
  fi
  [[ ! -e "$data" ]] || mv "$data" "$data-vor-uebernahme-$(date +%s)"
  mkdir "$data"
  printf 'JWT_SECRET=docker\n' >"$data/.env"
  # The short guide of the Docker installation creates backups as a user without administrator rights.
  mkdir "$data/backups"
  printf 'alt\n' >"$data/backups/manuell-20270102.sql"
  icacls "$(cygpath -w "$data")" //setowner '*S-1-5-32-544' //T >/dev/null
  icacls "$(cygpath -w "$data/backups")" //setowner '*S-1-5-32-545' >/dev/null
  mkdir -p "$bin"
  cp "$stub" "$bin/docker.exe"
  # The backend was stopped before: it must stay so.
  printf '%s\n' jotti-postgres-local jotti-reverse-proxy-local >"$UEBERNAHME_QUELLE/laeuft"
  RUNNING='jotti-postgres-local jotti-reverse-proxy-local'

  offered "$exe" n
  console_expect 'Nichts geaendert'
  console_close 1 'Enter schliesst dieses Fenster'
  ! grep -qE ' (stop|run) ' "$UEBERNAHME_QUELLE/befehle.log" || fail "A refused takeover stopped or started a container."
  docker_as_before "$RUNNING" "Refused takeover"

  touch "$UEBERNAHME_QUELLE/offen"
  offered "$exe" j
  console_expect 'noch ein Kassentag offen'
  console_close 1 'Enter schliesst dieses Fenster'
  ! grep -qE ' (stop|run) ' "$UEBERNAHME_QUELLE/befehle.log" || fail "The open Kassensitzung was found only after the stop."
  docker_as_before "$RUNNING" "Open Kassensitzung"
  mv "$UEBERNAHME_QUELLE/offen" "$UEBERNAHME_QUELLE/offen-kopie"
  offered "$exe" j
  console_expect 'Eure alten Backups liegen jetzt in'
  taken_back "Kassensitzung opened in between" 'noch ein Kassentag offen'
  [[ "$(cat "$data"/backups-vorgefunden-*/manuell-20270102.sql)" == alt ]] || fail "The old backups are gone."
  icacls "$(cygpath -w "$data/backups")" | grep -qiF "$USERNAME:(OI)(CI)(M)" || fail "The user cannot write backups after the rollback."
  rm "$UEBERNAHME_QUELLE/offen-kopie"

  cp "$UEBERNAHME_QUELLE/kennzahlen.json" "$UEBERNAHME_QUELLE/kennzahlen.gut"
  sed -i -E 's/"journal":([0-9]+)/"journal":1\1/' "$UEBERNAHME_QUELLE/kennzahlen.json"
  offered "$exe" j
  taken_back "Deviating data" 'hoechste Journal-ID'
  mv "$UEBERNAHME_QUELLE/kennzahlen.gut" "$UEBERNAHME_QUELLE/kennzahlen.json"
  [[ -n "$(find "$data" -maxdepth 1 -name 'pgdata-verworfen-*')" ]] || fail "The deviating database is gone."

  # The service dies while it restores, and its Postgres does not stop: the till in Docker still comes
  # back, and nothing touches the folder that Postgres holds. The stub stands in for pg_ctl.exe.
  pg_ctl="$(cygpath -F 38)/jotti/$(file_version "$exe")/postgres/bin/pg_ctl"
  cp "$stub" "$pg_ctl.stub"
  offered "$exe" j
  wait_for_file "$data/pgdata-einspielen/PG_VERSION" "The takeover did not create its database"
  pid="$(service_pid)"
  wait_for_file "$data/pgdata-einspielen/postmaster.pid" "The takeover did not restore"
  mv "$pg_ctl.exe" "$pg_ctl.echt"
  mv "$pg_ctl.stub" "$pg_ctl.exe"
  kill_service "$pid"
  console_expect 'Enter schliesst dieses Fenster'
  [[ "$(sort "$UEBERNAHME_QUELLE/laeuft" | xargs)" == "$RUNNING" ]] || fail "Postgres did not stop, and the Docker installation stays down."
  grep -q 'laesst sich nicht aufraeumen' "$WORK/console.log" || fail "The console does not say that the takeover is still to be cleaned up."
  grep -q 'verwaisten Postmaster stoppen' "$WORK/console.log" || fail "The console does not name the Postgres that does not stop."
  [[ -e "$data/auftraege/uebernahme.json" && -s "$data/pgdata-einspielen/PG_VERSION" ]] || fail "The cleanup went on beside a running Postgres."
  console_say ''
  wait "$CONSOLE_PID" || true
  touch "$WORK/end"
  mv "$pg_ctl.exe" "$pg_ctl.stub"
  mv "$pg_ctl.echt" "$pg_ctl.exe"
  rm "$pg_ctl.stub"
  console_open "$exe"
  console_expect 'Uebernahme aus Docker wurde unterbrochen'
  console_expect 'Daten aus der Docker-Installation uebernehmen?'
  console_say n
  console_close 1 'Enter schliesst dieses Fenster'
  ! postgres_running || fail "postgres.exe still runs after the second try."
  docker_as_before "$RUNNING" "Postgres that does not stop"

  killed_at_dump "$exe"
  console_open "$exe"
  console_expect 'Uebernahme aus Docker wurde unterbrochen'
  console_expect 'Daten aus der Docker-Installation uebernehmen?'
  console_say n
  console_close 1 'Enter schliesst dieses Fenster'
  docker_as_before "$RUNNING" "Killed console"

  # As before, but the club went on with Docker and ended it with jotti-stop.cmd, which removes the containers.
  killed_at_dump "$exe"
  touch "$UEBERNAHME_QUELLE/weg"
  console_open "$exe"
  console_expect 'inzwischen mit jotti-stop.cmd beendet'
  console_expect 'Daten aus der Docker-Installation uebernehmen?'
  console_say n
  console_close 1 'Enter schliesst dieses Fenster'
  docker_as_before '' "Removed containers"
  rm "$UEBERNAHME_QUELLE/weg"
  printf '%s\n' jotti-postgres-local jotti-reverse-proxy-local >"$UEBERNAHME_QUELLE/laeuft"

  # jotti-start.exe comes up on port 443 while the service still restores; its proxy uses the same CA.
  offered "$exe" j
  started="$(now_s)"
  until [[ "$(service_state)" == RUNNING ]]; do
    ! expired "$started" "$TIMEOUT" || fail "The service did not start within ${TIMEOUT}s."
    sleep 0.2
  done
  "$stub" proxy &
  proxy=$!
  taken_back "Docker proxy on port 443" 'benutzt Port 443, den jotti braucht'
  kill "$proxy"
  wait "$proxy" || true

  offered "$exe" j
  console_expect 'Eure Daten sind uebernommen'
  console_close
  [[ -z "$(xargs <"$UEBERNAHME_QUELLE/laeuft")" ]] || fail "After the takeover Docker still runs $(xargs <"$UEBERNAHME_QUELLE/laeuft")."
  [[ ! -e "$data/auftraege/uebernahme.json" ]] || fail "The note is left after the takeover."
  [[ -s "$(find "$data/backups" -name 'uebernahme-*.dump' | tail -n1)" ]] || fail "The dump of the source is missing."
  cmp "$data/install.json" "$UEBERNAHME_QUELLE/install.json" || fail "install.json is not the one of the source."
  cmp "$data/caddy/pki/authorities/local/root.crt" "$UEBERNAHME_QUELLE/caddy/pki/authorities/local/root.crt" \
    || fail "The internal CA is not the one of the source."
  ! grep -q 'JWT_SECRET=docker' "$data/zugang/zugangsdaten.env" || fail "The takeover adopted the secrets of Docker."
  pgdata_owned "Takeover"

  # Admin and password of the demo scenario; uebernahme-quelle.sh wrote the TSE configuration.
  login jotti123 thomas
  api admin/get-tse-konfiguration '{}' "$TOKEN"
  [[ "$(field tssId)" == uebernahme-tss && "$(field clientId)" == uebernahme-client ]] || fail "The TSE configuration is lost: $BODY"
  serial="$(sed -nE 's/.*"seriennummer":"([^"]+)".*/\1/p' "$UEBERNAHME_QUELLE/kennzahlen.json")"
  api admin/get-kassenidentitaet '{}' "$TOKEN"
  [[ -n "$serial" && "$BODY" == *"$serial"* ]] || fail "The Seriennummer is not $serial: $BODY"
  api service/get-direktverkauf-historie '{}' "$TOKEN"
  before="$BODY"
  sale "$TOKEN"
  api service/get-direktverkauf-historie '{}' "$TOKEN"
  [[ "$BODY" != "$before" ]] || fail "The new sale is not in the history."
  info "Takeover: login, TSE configuration, Seriennummer, address and CA are kept, and a new sale is booked."

  console_open "$exe"
  console_close
  stop_jotti "$exe"
  rm -r "$(cygpath -F 38)/Docker/Docker"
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

mode_einrichten() {
  local started agreed=0
  started="$(now_s)"
  console_open "$1"
  console_expect 'jotti wird eingerichtet'
  until healthy; do
    if ((agreed == 0)) && grep -q 'Enter stimmt den Lizenzbedingungen zu' "$WORK/console.log"; then
      console_say ''
      agreed=1
    fi
    kill -0 "$CONSOLE_PID" 2>/dev/null || fail "The console ended before jotti served."
    ! expired "$started" "$TIMEOUT" || fail "jotti did not serve within ${TIMEOUT}s."
    sleep 0.5
  done
  console_close
  [[ -n "$(status_code)" ]] || fail "The status page shows no one-time code."
  info "jotti is set up after $(since_s "$started")s."
}

mode_link() {
  local link
  link="$(curl -fsS --max-time 20 "$STATUS_PAGE" | sed -nE 's/.*href="(https:[^"]*\/set-password#[^"]*)".*/\1/p' | head -n1 | sed 's/&amp;/\&/g')"
  [[ -n "$link" ]] || fatal "The status page shows no setup link."
  printf '%s\n' "$link"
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
  betrieb)
    [[ $# -eq 4 ]] || usage
    mode_betrieb "$2" "$3" "$4"
    ;;
  uebernahme)
    [[ $# -eq 4 ]] || usage
    mode_uebernahme "$2" "$3" "$4"
    ;;
  laufzeit)
    [[ $# -eq 2 ]] || usage
    mode_laufzeit "$2"
    ;;
  einrichten)
    [[ $# -eq 2 ]] || usage
    mode_einrichten "$2"
    ;;
  link)
    [[ $# -eq 1 ]] || usage
    mode_link
    ;;
  auswerten)
    [[ $# -eq 2 ]] || usage
    mode_auswerten "$2"
    ;;
  *) usage ;;
esac
