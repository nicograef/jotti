#!/usr/bin/env bash
# check-attribution.sh — repo gate: no commit carries AI attribution
#
# Usage:
#   make check-repo   # or: ATTRIBUTION_RANGE=<from>..<to> ./scripts/check-attribution.sh
#
# Fails on a commit whose author or committer email is noreply@anthropic.com, or
# whose message has a `Co-Authored-By: Claude` or `Claude-Session:` trailer.
# Range: $ATTRIBUTION_RANGE, else @{upstream}..HEAD, else origin/main..HEAD. A start
# that is no commit here falls back to origin/main..HEAD: empty, all-zero (a new
# branch's first push) or gone (the old tip of a force-push).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

fallback="origin/main..HEAD"
range="${ATTRIBUTION_RANGE:-}"
if [[ -z "$range" ]]; then
  if git rev-parse --verify --quiet '@{upstream}' >/dev/null; then
    range="@{upstream}..HEAD"
  else
    range="$fallback"
  fi
fi
start="${range%%..*}"
if [[ -z "$start" ]] || ! git cat-file -e "$start^{commit}" 2>/dev/null; then
  range="$fallback"
fi

commits="$(git rev-list "$range")" || fatal "Cannot list the commits of range $range."

violations=0
for sha in $commits; do
  emails="$(git log -1 --format='%ae%n%ce' "$sha")"
  body="$(git log -1 --format='%B' "$sha")"
  if grep -qix 'noreply@anthropic\.com' <<<"$emails" ||
    grep -qiE '^(Co-Authored-By: *Claude|Claude-Session:)' <<<"$body"; then
    error "$sha carries AI attribution."
    violations=$((violations + 1))
  fi
done

if [[ "$violations" -gt 0 ]]; then
  fatal "$violations commit(s) in $range carry AI attribution; reword them before pushing."
fi

info "No commit in $range carries AI attribution."
