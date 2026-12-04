#!/usr/bin/env bash
# check-suppressions.sh — repo gate: every oxlint suppression states its reason
#
# Usage:
#   make check-repo   # or: ./scripts/check-suppressions.sh
#
# An oxlint-disable line in frontend/, website/ or e2e/ must read
# `oxlint-disable<...> <rule> -- <reason>`; oxlint itself reports a stale one.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

violations="$(git grep -n 'oxlint-disable' -- frontend website e2e | grep -vE ' -- +[^ ]' || true)"

if [[ -n "$violations" ]]; then
  printf '%s\n' "$violations" >&2
  fatal "oxlint suppressions without a reason; write '// oxlint-disable-next-line <rule> -- <reason>'."
fi

info "Every oxlint suppression states its reason."
