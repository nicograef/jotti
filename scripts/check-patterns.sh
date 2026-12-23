#!/usr/bin/env bash
# check-patterns.sh — repo gate: line patterns no tracked file may contain
#
# Usage:
#   make check-repo   # or: ./scripts/check-patterns.sh
#
# Each `forbid` below is one rule: its message, then the git grep that finds violations.
# A Go or oxlint rule belongs in .golangci.yml or oxlintrc.base.json instead.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

# The C locale matches bytes: a CP1252 umlaut is then as visible as a UTF-8 one.
export LC_ALL=C

violations=0

# forbid MESSAGE GIT-GREP-ARG... — every line or file git grep prints breaks the rule.
forbid() {
  local message="$1" hits rc=0
  shift
  hits="$(git grep "$@")" || rc=$?
  ((rc <= 1)) || fatal "git grep failed with exit code $rc for the rule: $message"
  [[ -n "$hits" ]] || return 0
  printf '%s\n' "$hits" >&2
  error "$message"
  violations=$((violations + 1))
}

# Any other tag drops the file silently from `go test ./...` and golangci-lint. The tag also keeps the
# setup of the TEST TSS (fiskaly-test, fiskaly_*testbetrieb) out of the program.
INTEGRATION_FILES=('backend/*_integration_test.go' 'backend/cmd/fiskaly-test/*.go' 'backend/repository/tse_repo/fiskaly_*testbetrieb*.go')
forbid "an integration file needs the line //go:build integration" \
  -L '^//go:build integration$' -- "${INTEGRATION_FILES[@]}"
forbid "only integration files carry a //go:build line in backend/" \
  -n '^//go:build' -- 'backend/*.go' "${INTEGRATION_FILES[@]/#/:(exclude)}"

# A non-ASCII byte inside a "..." or `...` literal of one line; comments may hold umlauts.
# shellcheck disable=SC2016 # the backticks delimit Go raw strings
GO_STRING_NON_ASCII='^(?:[^"`/'"'"']|'"'"'(?:[^'"'"'\\]|\\.)+'"'"'|/(?!/)|"(?:[^"\\\x80-\xff]|\\.)*"|`[^`\x80-\xff]*`)*+(?:"(?:[^"\\\x80-\xff]|\\.)*+|`[^`\x80-\xff]*+)[\x80-\xff]'
forbid "a Windows console mangles non-ASCII output; keep Go strings under windows/ ASCII" \
  -nP "$GO_STRING_NON_ASCII" -- 'windows/*.go'
forbid "a .cmd file stays ASCII, REM lines included" \
  -nP '[\x80-\xff]' -- 'packaging/*.cmd'

# A word is an identifier, not prose, when it opens the line with a capital (Go doc convention), has an
# inner capital, or touches a quote or path character. The lookahead names the identifiers left over.
STEMS='fuer|ueber|uebrig|koenn|muess|duerf|wuerd|waehr|waehl|waer|kaem|zurueck|naechst|aeltest|moeglich|noetig|pruef|groess|gemaess|schliess|aender|laeuf|laess|laeng|haelt|haeng|faell|zaehl|klaer|gueltig|schluess|spaet|frueh|oeffn|hoeh|hoech|kuerz|fuehr|fuell|genueg|stoer|hoer|faehig|gewoehn|fuenf|abzuegl|buend|schaerf|lueck|tatsaech|beruehr|flaech|geraet|geschaeft|stueck|stuetz|raeum'
forbid "backend comments use real umlauts (für, not fuer)" \
  -nP "(?:^|\s)//\s+(?:\S+\s(?:.*?[^\w\"\`/.:\x80-\xff-])?|(?=[a-z]))(?!schluessel\b|dsfinvkpruefung\b|geprueft\b)(?=(?i:[a-z]*(?:$STEMS)))[A-Za-z][a-z]*(?![\w\"\`]|[/.:-]\w)" \
  -- 'backend/*.go' ':(exclude)backend/sqlc/dbgen'

# Docker kills only the shell of a slow probe. The orphaned pg_isready then exits with 2 as a child of the
# postmaster, which takes that for a crashed backend and ends every session.
forbid "a Postgres health check runs pg_isready without a shell: test: ['CMD', 'pg_isready', ...]" \
  -nE 'CMD-SHELL.*pg_isready' -- '*.yml'

forbid "an oxlint-disable states its reason: oxlint-disable-next-line <rule> -- <reason>" \
  -nP 'oxlint-disable(?!.* -- +\S)' -- frontend website e2e
forbid "a '?? 0' fallback lets a failed e2e measurement pass as 0" \
  -nP '^(?!\s*//).*\?\?\s*0(?!\d)' -- 'e2e/tests/*.ts' 'e2e/support/*.ts'

# enum_values TYPE FILE — the values of TYPE's constants as one alternation. druckstation's
# Kategorien are a superset of produkt's, so one file per type defines the set.
enum_values() {
  sed -nE "s/.*\b$1\s*=\s*\"([a-z]+)\".*/\1/p" "$2" | paste -sd '|'
}
kategorien="$(enum_values Kategorie backend/domain/druckstation/druckstation.go)"
steuersaetze="$(enum_values Steuersatz backend/domain/steuer/steuer.go)"
[[ -n "$kategorien" ]] || fatal "no Kategorie constants in backend/domain/druckstation/druckstation.go."
[[ -n "$steuersaetze" ]] || fatal "no Steuersatz constants in backend/domain/steuer/steuer.go."
forbid "Kategorie and Steuersatz literals live in backend/domain only; use the constants" \
  -nE "\"($kategorien|$steuersaetze)\"" \
  -- 'backend/*.go' ':(exclude)backend/domain' ':(exclude)backend/sqlc/dbgen' ':(exclude)*_test.go'

# The German additions to the history words of the handbook's check-docs.sh, plus the
# jargon of a plan or handoff in flight. utils.test.ts means calendar days.
HISTORY='bisher|bisherige[nrs]?|früher|frühere[nrs]?|frueher|fruehere[nrs]?|bislang|vormals|neuerdings|Phase [0-9]+|NEU[0-9]{2}|Muster [0-9]+|Befund #[0-9]*|Design-Handoff|design_handoff|Seit Version [0-9]+|Ab Version [0-9]+|D[0-9]{2}'
forbid "files state what is true now, without history words or plan jargon" \
  -InwiE "($HISTORY)" \
  -- . ':(exclude)CHANGELOG.md' ':(exclude)docs/plans' ':(exclude)docs/rechtsquellen' \
  ':(exclude)database/migrations' ':(exclude)backend/sqlc/dbgen' \
  ':(exclude)*pnpm-lock.yaml' ':(exclude)*go.sum' \
  ':(exclude)frontend/src/lib/utils.test.ts' ':(exclude)scripts/check-patterns.sh'

((violations == 0)) || fatal "$violations pattern rule(s) broken."

info "No forbidden pattern in the tracked files."
