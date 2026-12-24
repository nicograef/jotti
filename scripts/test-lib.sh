#!/usr/bin/env bash
# test-lib.sh — fixture test for the lib.sh helpers the prod scripts depend on
#
# Usage:
#   make check-scripts   # or: ./scripts/test-lib.sh
#
# What it does:
#   1. Writes .env fixtures into a throwaway directory.
#   2. Asserts read_env's value for each (quotes, CRLF, "=" in the value, last line wins).
#   3. Asserts that schwaerze replaces made-up secrets and reports it.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

FIXTURE_DIR="$(mktemp -d)"
trap 'rm -rf "$FIXTURE_DIR"' EXIT
cd "$FIXTURE_DIR"

failures=0

# expect_read_env NAME ENV_CONTENT KEY WANT — ENV_CONTENT is a printf format.
expect_read_env() {
  local name="$1" content="$2" key="$3" want="$4" got
  # shellcheck disable=SC2059
  printf "$content" >.env
  got="$(read_env "$key")"
  if [[ "$got" != "$want" ]]; then
    error "read_env $name: want '$want', got '$got'"
    failures=$((failures + 1))
  fi
}

expect_read_env "double quotes + CRLF" 'KEY="x"\r\n' KEY x
expect_read_env "single quotes" "KEY='x'\n" KEY x
expect_read_env "no quotes" 'KEY=x\n' KEY x
expect_read_env "no quotes + CRLF" 'KEY=x\r\n' KEY x
expect_read_env "= in the value" 'KEY=a=b\n' KEY a=b
expect_read_env "= in a quoted value" 'KEY="a=b"\n' KEY a=b
expect_read_env "one quote pair only" 'KEY=""x""\n' KEY '"x"'
expect_read_env "unbalanced quote kept" 'KEY="x\n' KEY '"x'
expect_read_env "surrounding blanks" 'KEY=  x  \n' KEY x
expect_read_env "empty value" 'KEY=\n' KEY ''
expect_read_env "missing key" 'OTHER=x\n' KEY ''
expect_read_env "prefix key not matched" 'KEYX=y\nKEY=x\n' KEY x
expect_read_env "last line wins" 'KEY=old\nKEY=new\n' KEY new

# expect_schwaerze NAME INPUT WANT WANT_STATUS VALUE...
expect_schwaerze() {
  local name="$1" input="$2" want="$3" want_status="$4" got status=0
  shift 4
  got="$(printf '%s' "$input" | schwaerze "$@")" || status=$?
  if [[ "$got" != "$want" || "$status" != "$want_status" ]]; then
    error "schwaerze $name: want '$want' ($want_status), got '$got' ($status)"
    failures=$((failures + 1))
  fi
}

expect_schwaerze "mid-line" 'fill("4711-PUK") failed' 'fill("***") failed' 1 4711-PUK
expect_schwaerze "every occurrence and value" $'a=x1 b=y2 x1\nx1' $'a=*** b=*** ***\n***' 1 x1 y2
# shellcheck disable=SC2016 # the value is literal
expect_schwaerze "special characters" 'k=$a*[b]?\/&.^"'"'"'| end' 'k=*** end' 1 '$a*[b]?\/&.^"'"'"'|'
expect_schwaerze "glob matches only itself" 'abc a*c' 'abc ***' 1 'a*c'
expect_schwaerze "blanks and umlauts" 'PIN: ü 1  2.' 'PIN: ***.' 1 'ü 1  2'
expect_schwaerze "value inside a longer one" 'k=1234567890' 'k=***' 1 345 1234567890
expect_schwaerze "no secret in the text" $'ok\n  12 passed' $'ok\n  12 passed' 0 4711-PUK
expect_schwaerze "empty value" 'ok' 'ok' 0 '' 4711-PUK

if ((failures > 0)); then
  fatal "$failures lib.sh fixture(s) failed."
fi

info "lib.sh fixtures pass: read_env strips blanks, CRLF and one pair of quotes; schwaerze hides every value."

bash "$SCRIPT_DIR/test-tse-abbau.sh"
bash "$SCRIPT_DIR/test-prod-stack.sh"
