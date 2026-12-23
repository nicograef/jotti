#!/usr/bin/env bash
# einzeldatei-smoke.sh — smoke test and measurement of jotti.exe on a Windows host (Git Bash)
#
# Usage:
#   bash scripts/einzeldatei-smoke.sh start <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh messung <jotti.exe> <tsv>
#   bash scripts/einzeldatei-smoke.sh lan <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh laufzeit <jotti.exe>
#   bash scripts/einzeldatei-smoke.sh auswerten <tsv>
#
# Modes:
#   start      starts the file with a pipe on stdin, waits until https://127.0.0.1/api/health
#              answers 200, https://127.0.0.1/ serves the app's index.html (both -k: internal CA)
#              and the file prompts for Enter, then sends Enter and requires exit 0 with no
#              postgres.exe left. An Enter sent during the start must not end the file.
#   messung    requires a host jotti never ran on, appends groesse_bytes to <tsv>, then runs
#              `start` twice and appends erststart_s and folgestart_s (process start until health
#              and app answer) after each run, one "<key>\t<value>" line each.
#   lan        runs `start` without a reachable acme-dns and checks what the network sees: the
#              status page and the backend answer on loopback only, health answers on the LAN IP
#              with a certificate of the internal CA, and the firewall rule exists.
#   laufzeit   requires a host without the Visual C++ runtime, then runs `start` and answers the
#              file's prompt: it downloads Microsoft's package, checks its signature and installs it.
#   auswerten  prints the values of <tsv> and fails when one is missing or over its threshold:
#              groesse_bytes 120000000, erststart_s 60, folgestart_s 15,
#              defender_echtzeitschutz not true, defender_funde over 0,
#              defender_signatur_alter_tage over 7.
#              Over the size threshold, trim the Postgres selection first; never compress.
#
# Environment:
#   EINZELDATEI_TIMEOUT   seconds to wait for health, app and the Enter prompt, default 180
set -euo pipefail
# mawk follows LC_NUMERIC: under de_DE it reads 60.5 as 60 and compares 9.4 as a string.
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

TIMEOUT="${EINZELDATEI_TIMEOUT:-180}"

usage() {
  fatal "Usage: $0 start <jotti.exe> | messung <jotti.exe> <tsv> | lan <jotti.exe> | laufzeit <jotti.exe> | auswerten <tsv>"
}

# now_s prints the wall clock in seconds with milliseconds.
now_s() {
  date +%s.%3N
}

# since_s START prints the seconds since START (from now_s) with one decimal.
since_s() {
  awk -v s="$1" -v n="$(now_s)" 'BEGIN { printf "%.1f", n - s }'
}

# postgres_running succeeds while any postgres.exe process exists.
postgres_running() {
  tasklist //FI "IMAGENAME eq postgres.exe" //NH 2>/dev/null | grep -qi 'postgres.exe'
}

# app_serves succeeds once health answers 200 and / serves the app's index.html.
app_serves() {
  curl -kfsS -o /dev/null --max-time 5 https://127.0.0.1/api/health 2>/dev/null \
    && curl -kfsS --max-time 5 https://127.0.0.1/ 2>/dev/null | grep -q '<title>jotti</title>'
}

# start_exe EXE LOG RELEASE [PROMPT] — runs EXE with stdin fed by one Enter during the start, which
# EXE must ignore, one when LOG shows PROMPT, and one more as soon as the file RELEASE exists;
# sets EXE_PID to the pipeline's last process.
start_exe() {
  local exe="$1" log="$2" release="$3" prompt="${4:-}"
  # shellcheck disable=SC2094 # the feeder reads what EXE has written to the log so far
  (
    echo
    if [[ -n "$prompt" ]]; then
      until grep -q "$prompt" "$log" || [[ -e "$release" ]]; do sleep 1; done
      echo
    fi
    while [[ ! -e "$release" ]]; do sleep 1; done
    echo
  ) | "$exe" >"$log" 2>&1 &
  EXE_PID=$!
}

# give_up LOG RELEASE MESSAGE — ends a file that did not get ready and fails with its log.
give_up() {
  local log="$1" release="$2" message="$3"
  # A file stuck before its Enter prompt would never read the release.
  touch "$release"
  kill "$EXE_PID" 2>/dev/null || true
  wait "$EXE_PID" || true
  cat "$log" >&2
  fatal "$message"
}

# keep_waiting EXE LOG RELEASE STARTED WHAT — sleeps half a second; gives up when EXE ended or
# TIMEOUT passed since STARTED before it WHAT.
keep_waiting() {
  local exe="$1" log="$2" release="$3" started="$4" what="$5"
  kill -0 "$EXE_PID" 2>/dev/null || give_up "$log" "$release" "$exe ended before it $what."
  if awk -v s="$started" -v n="$(now_s)" -v t="$TIMEOUT" 'BEGIN { exit !(n - s >= t) }'; then
    give_up "$log" "$release" "$exe had not $what after ${TIMEOUT}s."
  fi
  sleep 0.5
}

# run_once EXE [PROMPT] [CHECK] — one start-serve-stop cycle as described for `start`, with PROMPT
# answered by Enter and the function CHECK called while jotti serves; sets SERVED_S to the seconds
# from process start until health and app answered.
run_once() {
  local exe="$1" prompt="${2:-}" check="${3:-}" work log release started status=0
  [[ -f "$exe" ]] || fatal "$exe not found."
  work="$(mktemp -d)"
  log="$work/jotti.log"
  release="$work/enter"

  info "Starting $exe ..."
  started="$(now_s)"
  : >"$log"
  start_exe "$exe" "$log" "$release" "$prompt"

  until app_serves; do
    keep_waiting "$exe" "$log" "$release" "$started" 'served health and app'
  done
  SERVED_S="$(since_s "$started")"
  info "Health and app answer after ${SERVED_S}s."
  until grep -q 'Enter beendet jotti' "$log"; do
    keep_waiting "$exe" "$log" "$release" "$started" 'prompted for Enter'
  done
  sleep 3
  if ! kill -0 "$EXE_PID" 2>/dev/null; then
    cat "$log" >&2
    fatal "$exe ended on the Enter sent during its start."
  fi

  if [[ -n "$check" ]] && ! "$check"; then
    give_up "$log" "$release" "$check failed."
  fi

  touch "$release"
  wait "$EXE_PID" || status=$?
  cat "$log" >&2
  [[ "$status" -eq 0 ]] || fatal "$exe exited with $status after Enter."
  if postgres_running; then
    fatal "postgres.exe still runs after $exe ended."
  fi
  info "$exe ended cleanly; no postgres.exe left."
}

mode_messung() {
  local exe="$1" tsv="$2" dir erststart
  [[ -f "$exe" ]] || fatal "$exe not found."
  # Folder IDs 35 and 38 are %PROGRAMDATA% and %ProgramFiles%; an earlier run there would turn
  # the first start into a later one.
  for dir in "$(cygpath -F 35)/jotti" "$(cygpath -F 38)/jotti"; do
    [[ ! -e "$dir" ]] || fatal "$dir exists; messung needs a host jotti never ran on."
  done

  # Each value lands as soon as it is known, so a failing later run keeps the earlier ones.
  printf 'groesse_bytes\t%s\n' "$(wc -c <"$exe" | tr -d '[:space:]')" >>"$tsv"
  run_once "$exe"
  erststart="$SERVED_S"
  printf 'erststart_s\t%s\n' "$erststart" >>"$tsv"
  run_once "$exe"
  printf 'folgestart_s\t%s\n' "$SERVED_S" >>"$tsv"
  info "First start ${erststart}s, later start ${SERVED_S}s."
}

# check_lan — the checks of `lan` against a serving jotti.exe.
check_lan() {
  local page ip root code port
  page="$(curl -fsS --max-time 20 http://127.0.0.1:8484/)" || { error "No status page on 127.0.0.1:8484."; return 1; }
  ip="$(grep -oE 'https://([0-9]{1,3}\.){3}[0-9]{1,3}' <<<"$page" | head -n1)" || true
  ip="${ip#https://}"
  [[ -n "$ip" && "$ip" != 127.* ]] || { error "The status page names no LAN address."; return 1; }
  info "LAN IP $ip."

  # Folder ID 35 is %PROGRAMDATA%. schannel checks revocation, which the internal CA does not offer.
  root="$(cygpath -F 35)/jotti/caddy/pki/authorities/local/root.crt"
  code="$(curl -sS --ssl-no-revoke --cacert "$root" -o /dev/null -w '%{http_code}' --max-time 10 "https://$ip/api/health")" || true
  [[ "$code" == 200 ]] || { error "https://$ip/api/health answers $code under the internal CA."; return 1; }

  for port in 8484 13000; do
    if curl -sS -o /dev/null --max-time 5 "http://$ip:$port/" 2>/dev/null; then
      error "Port $port answers on $ip."
      return 1
    fi
  done
  curl -fsS -o /dev/null --max-time 5 http://127.0.0.1:13000/health \
    || { error "The backend does not answer on 127.0.0.1:13000."; return 1; }

  netsh advfirewall firewall show rule name=jotti-einzeldatei \
    || { error "The firewall rule jotti-einzeldatei is missing."; return 1; }
}

mode_lan() {
  export ACMEDNS_BASE_URL=http://127.0.0.1:9
  run_once "$1" '' check_lan
}

mode_laufzeit() {
  local exe="$1" system dll
  # Folder ID 37 is System32.
  system="$(cygpath -F 37)"
  for dll in vcruntime140.dll vcruntime140_1.dll msvcp140.dll; do
    [[ ! -e "$system/$dll" ]] || fatal "$system/$dll exists; laufzeit needs a host without the Visual C++ runtime."
  done
  run_once "$exe" 'Enter stimmt den Lizenzbedingungen zu'
  for dll in vcruntime140.dll vcruntime140_1.dll msvcp140.dll; do
    [[ -e "$system/$dll" ]] || fatal "$system/$dll is missing after the installation."
  done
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
  start)
    [[ $# -eq 2 ]] || usage
    run_once "$2"
    ;;
  messung)
    [[ $# -eq 3 ]] || usage
    mode_messung "$2" "$3"
    ;;
  lan)
    [[ $# -eq 2 ]] || usage
    mode_lan "$2"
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
