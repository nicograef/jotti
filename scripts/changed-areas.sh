#!/usr/bin/env bash
# changed-areas.sh – prints the areas of scripts/areas a change touches, one per line
#
# Usage:
#   scripts/changed-areas.sh               # merge-base with origin/<default> to the working tree, untracked files included
#   scripts/changed-areas.sh --base SHA    # SHA to HEAD; CI passes the push's `before` or the PR base
#   scripts/changed-areas.sh --all         # every area; CI's schedule, dispatch and workflow_call
#   scripts/changed-areas.sh --list        # every area; make check-all
#
# What it does:
#   1. Reads the path map: one line per area, `name pattern...`. Patterns are bash globs
#      where * crosses /. A path selects every area it matches; `shared` selects every area;
#      `none` selects nothing when no real area matches; an unmatched path selects every area.
#   2. Lists the changed paths with --no-renames, so a rename counts its old and new path.
#   3. Falls back to the merge-base with origin/<default> when the base is zero or unreachable.
#      That merge-base being HEAD, or a missing remote, selects every area.
#   4. Exits non-zero on any git error, so a caller fails instead of running nothing.
set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"
AREAS_FILE="${AREAS_FILE:-$ROOT/scripts/areas}"

usage() {
  printf 'usage: %s [--base SHA | --all | --list]\n' "$0" >&2
  exit 2
}

MODE=local BASE=""
case "${1:-}" in
  "") ;;
  --base) [[ $# -eq 2 && -n "$2" ]] || usage; MODE=base BASE="$2" ;;
  --all|--list) [[ $# -eq 1 ]] || usage; MODE=all ;;
  *) usage ;;
esac

[[ -r "$AREAS_FILE" ]] || { printf 'changed-areas: cannot read %s\n' "$AREAS_FILE" >&2; exit 1; }

AREAS=()
declare -A PATTERNS=()
while read -r name patterns; do
  [[ -n "$name" ]] || continue
  [[ -n "$patterns" ]] || { printf 'changed-areas: area %s has no pattern\n' "$name" >&2; exit 1; }
  if [[ ! -v "PATTERNS[$name]" ]]; then
    [[ "$name" == shared || "$name" == none ]] || AREAS+=("$name")
    PATTERNS[$name]=""
  fi
  PATTERNS[$name]+=" $patterns"
done < <(sed 's/#.*//' "$AREAS_FILE")

all_areas() {
  printf '%s\n' "${AREAS[@]}"
  exit 0
}

[[ "$MODE" == all ]] && all_areas

cd "$ROOT"

# matches <area> <path>: the path matches one of the area's patterns.
matches() {
  local glob
  # Unquoted on purpose: each pattern is one word, and set -f keeps it from expanding.
  for glob in ${PATTERNS[$1]:-}; do
    # shellcheck disable=SC2053 # the right side is a glob on purpose
    [[ "$2" == $glob ]] && return 0
  done
  return 1
}

# remote_base prints the merge-base of HEAD and origin/<default>; returns 1 without that remote branch.
remote_base() {
  local default
  default="$(git symbolic-ref --quiet --short refs/remotes/origin/HEAD 2>/dev/null || echo origin/main)"
  git rev-parse --quiet --verify "$default^{commit}" >/dev/null || return 1
  git merge-base HEAD "$default"
}

if [[ "$MODE" == local ]]; then
  base="$(remote_base)" || all_areas
  changed="$(git -c core.quotePath=false diff --name-only --no-renames "$base")"
  untracked="$(git -c core.quotePath=false ls-files --others --exclude-standard)"
  changed+=$'\n'"$untracked"
else
  if [[ "$BASE" =~ ^0+$ ]] || ! git cat-file -e "$BASE^{commit}" 2>/dev/null; then
    BASE="$(remote_base)" || all_areas
    [[ "$BASE" != "$(git rev-parse HEAD)" ]] || all_areas
  fi
  changed="$(git -c core.quotePath=false diff --name-only --no-renames "$BASE" HEAD)"
fi

set -f
declare -A SELECTED=()
while IFS= read -r path; do
  [[ -n "$path" ]] || continue
  matches shared "$path" && all_areas
  hit=false
  for area in "${AREAS[@]}"; do
    if matches "$area" "$path"; then
      SELECTED[$area]=1
      hit=true
    fi
  done
  [[ "$hit" == true ]] || matches none "$path" || all_areas
done <<<"$changed"

for area in "${AREAS[@]}"; do
  [[ -v "SELECTED[$area]" ]] && printf '%s\n' "$area"
done
exit 0
