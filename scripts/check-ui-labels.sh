#!/usr/bin/env bash
# check-ui-labels.sh — repo gate: every UI label the leitfaden cites exists in frontend/src
#
# Usage:
#   make check-repo   # or: ./scripts/check-ui-labels.sh
#   Exceptions: scripts/check-ui-labels.allow (one quote per line, "# source").
#
# Every „…" citation in docs/leitfaden/** must exist verbatim, as whole words, in frontend/src
# without its tests and comments. Citations of something else (Windows dialogs, a router, ELSTER,
# receipts, legal wording) and labels composed at runtime are allowlisted with their source; an entry
# that matches no citation any more turns the gate red.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
# shellcheck source=scripts/lib-allowlist.sh
. "$SCRIPT_DIR/lib-allowlist.sh"

cd "$PROJECT_ROOT"
# Word boundaries at umlauts in grep -w need a UTF-8 locale.
export LC_ALL=C.UTF-8

ALLOWLIST="scripts/check-ui-labels.allow"

load_allowlist "$ALLOWLIST" quote

ui_source="$(mktemp)"
trap 'rm -f "$ui_source"' EXIT

# A comment opener counts only at line start or after a blank, "{" or "(", so
# URLs and globs in strings survive.
find frontend/src -type f \( -name '*.ts' -o -name '*.tsx' \) \
  ! -name '*.test.ts' ! -name '*.test.tsx' ! -path 'frontend/src/test/*' -exec cat {} + |
  awk '
    {
      rest = $0
      code = ""
      while (rest != "") {
        if (inblock) {
          end = index(rest, "*/")
          if (end == 0) break
          rest = substr(rest, end + 2)
          inblock = 0
        } else if (match(rest, /(^|[[:space:]{(])\/[\/*]/)) {
          code = code substr(rest, 1, RSTART + RLENGTH - 3)
          if (substr(rest, RSTART + RLENGTH - 1, 1) == "/") break
          rest = substr(rest, RSTART + RLENGTH)
          inblock = 1
        } else {
          code = code rest
          break
        }
      }
      print code
    }
  ' >"$ui_source"

mapfile -t files < <(git ls-files ':(glob)docs/leitfaden/**/*.md')

violations=0
for file in "${files[@]}"; do
  # Fenced blocks quote console output, no UI. Joining the lines lets a citation match across a line
  # wrap or a blockquote.
  joined="$(
    awk '
      /^[[:space:]]*```/ { infence = !infence; next }
      infence { next }
      { sub(/^>[[:space:]]?/, ""); printf "%s ", $0 }
    ' "$file" | tr -s '[:space:]' ' '
  )"

  while IFS= read -r quote; do
    [[ -z "$quote" ]] && continue

    allowlisted "$quote" && continue

    if ! grep -qwF -- "$quote" "$ui_source"; then
      error "$file: „$quote\" not found in the UI text of frontend/src (see $ALLOWLIST to allow it)"
      violations=$((violations + 1))
    fi
  done < <(printf '%s' "$joined" | grep -oE '„[^"]*"' | sed -E 's/^„//; s/"$//')
done

violations=$((violations + $(report_stale_allowlist 'entry matches no citation any more: „%s"')))

if [[ "$violations" -gt 0 ]]; then
  fatal "$violations UI-label citation issue(s) (see $ALLOWLIST to allow a quote)."
fi

info "Every „…\" UI-label citation in docs/leitfaden/** matches frontend/src or is allowlisted."
