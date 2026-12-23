#!/usr/bin/env bash
# test-tse-abbau.sh — stub test: a wizard run never loses a TSS or its PIN silently
#
# Usage:
#   make check-scripts   # or: ./scripts/test-tse-abbau.sh
#
# What it does:
#   1. Puts stubs for go, docker, curl and pnpm on PATH, so no stack starts and fiskaly gets no request.
#   2. Runs test-tse-live.sh wizard through a lost answer, a signal before the answer and a failed teardown.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

FIXTURE_DIR="$(mktemp -d)"
trap 'rm -rf "$FIXTURE_DIR"' EXIT
mkdir "$FIXTURE_DIR/bin" "$FIXTURE_DIR/state"

export PATH="$FIXTURE_DIR/bin:$PATH" XDG_STATE_HOME="$FIXTURE_DIR/state"
export FISKALY_TEST_API_KEY=stub-key FISKALY_TEST_API_SECRET=stub-secret
export STUB_LOG="$FIXTURE_DIR/fiskaly.log" STUB_FALL="" STUB_ABBAU_SCHEITERT=""
unset JOTTI_TSE_GEHEIMNISSE
AUSGABE="$FIXTURE_DIR/ausgabe.log"

# `go build -o FILE` yields a fiskaly-test that logs its arguments and stdin.
cat >"$FIXTURE_DIR/bin/go" <<'STUB'
#!/usr/bin/env bash
while [[ "$1" != -o ]]; do shift; done
cat >"$2" <<'FISKALY'
#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG"
if [[ "$1" == abbauen ]]; then
  cat >>"$STUB_LOG"
  [[ -z "$STUB_ABBAU_SCHEITERT" ]]
fi
FISKALY
chmod +x "$2"
STUB
printf '#!/usr/bin/env bash\n' >"$FIXTURE_DIR/bin/docker"
printf '#!/usr/bin/env bash\nprintf 200\n' >"$FIXTURE_DIR/bin/curl"
# Stands for the spec: marker at the click, then the answer.
cat >"$FIXTURE_DIR/bin/pnpm" <<'STUB'
#!/usr/bin/env bash
printf 'begonnen=1700000000\n' >"$JOTTI_TSE_GEHEIMNISSE"
[[ "$STUB_FALL" != verloren ]] || exit 1
[[ "$STUB_FALL" != signal ]] || sleep 3
printf 'tssId=tss-1\npuk=stub-puk\nadminPin=4711\n' >"$JOTTI_TSE_GEHEIMNISSE"
[[ "$STUB_FALL" != signal ]] || sleep 60
STUB
chmod +x "$FIXTURE_DIR/bin/"*

failures=0
pruefe() { # NAME COMMAND...
  local name="$1"
  shift
  "$@" && return 0
  error "test-tse-live.sh: $name"
  failures=$((failures + 1))
}
nicht() { ! "$@"; }
abgelegt() { find "$FIXTURE_DIR/state" -type f; }
nichts_abgelegt() { [[ -z "$(abgelegt)" ]]; }

lauf() { # MODE — sets STATUS
  STATUS=0
  : >"$STUB_LOG"
  "$SCRIPT_DIR/test-tse-live.sh" "$1" >"$AUSGABE" 2>&1 || STATUS=$?
}
ABBAU=$'aufraeumen\nabbauen tss-1 -\n4711\nstub-puk'

STUB_FALL=gut lauf wizard
pruefe "a good run passes" test "$STATUS" -eq 0
pruefe "a good run disables with PIN and PUK" test "$(<"$STUB_LOG")" = "$ABBAU"
pruefe "a good run leaves no file" nichts_abgelegt

STUB_FALL=verloren lauf wizard
pruefe "a lost answer fails" test "$STATUS" -ne 0
pruefe "a lost answer only lists" test "$(<"$STUB_LOG")" = $'aufraeumen\nauflisten 1700000000'
pruefe "a lost answer is reported" grep -q 'PUK and PIN never arrived' "$AUSGABE"

# The signal goes to the whole group, as a terminal sends Ctrl-C.
: >"$STUB_LOG"
STUB_FALL=signal setsid "$SCRIPT_DIR/test-tse-live.sh" wizard >"$AUSGABE" 2>&1 &
lauf_pid=$!
for _ in $(seq 1 100); do
  [[ -z "$(find "$FIXTURE_DIR/state" -type f -size +0)" ]] || break
  sleep 0.1
done
kill -TERM -- "-$lauf_pid"
STATUS=0
wait "$lauf_pid" || STATUS=$?
pruefe "an interrupted run fails" test "$STATUS" -ne 0
pruefe "an interrupted run waits for the PIN and disables" test "$(<"$STUB_LOG")" = "$ABBAU"
pruefe "an interrupted run leaves no file" nichts_abgelegt

STUB_FALL=gut STUB_ABBAU_SCHEITERT=1 lauf wizard
datei="$(abgelegt)"
pruefe "a failed teardown fails" test "$STATUS" -ne 0
pruefe "a failed teardown keeps the PIN" grep -qx 'adminPin=4711' "$datei"
pruefe "the kept file is private" test "$(stat -c %a "$datei")" = 600
pruefe "the retry command is printed" grep -qF "JOTTI_TSE_GEHEIMNISSE='$datei'" "$AUSGABE"
pruefe "no secret is printed" nicht grep -qE '4711|stub-(puk|key|secret)' "$AUSGABE"

JOTTI_TSE_GEHEIMNISSE="$datei" lauf abbau
pruefe "the retry passes" test "$STATUS" -eq 0
pruefe "the retry disables with PIN and PUK" test "$(<"$STUB_LOG")" = "${ABBAU#*$'\n'}"
pruefe "the retry removes the file" nichts_abgelegt

JOTTI_TSE_GEHEIMNISSE="$PROJECT_ROOT/geheimnisse" lauf wizard
pruefe "a file in the repository is refused" grep -q 'must not lie in the repository' "$AUSGABE"

((failures == 0)) || fatal "$failures check(s) of the TSS teardown failed."
info "TSS teardown passes: lost answer, signal, failed teardown and retry."
