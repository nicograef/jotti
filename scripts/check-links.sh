#!/usr/bin/env bash
# check-links.sh — repo gate: every relative *.md path names an existing file
#
# Usage:
#   make check-repo   # or: ./scripts/check-links.sh
#
# A path counts as relative to the mentioning file, to the repo root (ops scripts
# name docs/ that way) or to packaging/windows/, the root of the release ZIP.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

# A relative *.md path: no whitespace or markup delimiters, ending in ".md".
LINK_RE='[^]"'"'"'`()<>[*[:space:]]+\.md'

# Out: history, frozen, generated and vendored files, lockfiles, this script's own examples, and
# the website files whose paths are relative to docs/.
rc=0
mentions="$(git grep -InoE "$LINK_RE" -- . \
  ':(exclude)CHANGELOG.md' \
  ':(exclude).gitleaksignore' \
  ':(exclude)docs/plans' \
  ':(exclude)docs/rechtsquellen' \
  ':(exclude)database/migrations' \
  ':(exclude)backend/sqlc/dbgen' \
  ':(exclude)*pnpm-lock.yaml' \
  ':(exclude)*go.sum' \
  ':(exclude)scripts/check-links.sh' \
  ':(exclude)website/src/lib/link-rewriter.ts' \
  ':(exclude)website/src/lib/link-rewriter.test.ts' \
  ':(exclude)website/src/lib/published-docs.ts')" || rc=$?
((rc <= 1)) || fatal "git grep failed with exit code $rc."
[[ -n "$mentions" ]] || fatal "no *.md path found; the search is broken."

violations=0
while IFS=: read -r file lineno raw; do
  link="${raw#[@!]}" # CLAUDE.md's `@AGENTS.md` import syntax, a .dockerignore exception
  case "$link" in
    //* | http:* | https:* | \$\{*) continue ;; # a URL or a runtime-built path, not a repo path
  esac

  dir=.
  [[ "$file" == */* ]] && dir="${file%/*}"
  [[ -f "$dir/$link" || -f "$link" || -f "packaging/windows/$link" ]] && continue

  error "$file:$lineno: dead link to '$link'"
  violations=$((violations + 1))
done <<<"$mentions"

((violations == 0)) || fatal "$violations dead markdown link(s)."

info "Every relative *.md path names an existing file."
