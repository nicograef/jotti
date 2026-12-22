#!/usr/bin/env bash
# pre-push.sh – git pre-push hook: runs the private-data gate before every push, make check before a protected one
#
# Usage:
#   make hooks    # links .git/hooks/pre-push to this file
#   PROTECTED="refs/heads/trunk" git push    # the refs that take make check, as globs
#
# What it does:
#   1. Reads the pushed lines. Only a line that updates a PROTECTED ref asks for make check,
#      and not for a commit `make check` stamped green on a clean tree.
#   2. Clears the repository variables git exports to hooks. From a linked worktree
#      GIT_DIR is set, and a test's `git -C <tmp> init` would act on this repo.
#   3. Runs scripts/check-private-data.sh on every push: the repo is public and CI has no register.
#   4. Runs `make check` for a protected ref; a failing gate aborts the push. Its scope, the diff
#      from the merge-base with origin/main, covers the unpushed commits and the dirty tree.
set -euo pipefail

PROTECTED="${PROTECTED:-refs/heads/main refs/heads/release/*}"

read -ra patterns <<<"$PROTECTED"
stamp="$(cat "$(git rev-parse --git-path check-stamp)" 2>/dev/null || true)"
gate=0
while read -r _ local_sha remote_ref _; do
  [[ "$local_sha" =~ ^0+$ || "$local_sha" == "$stamp" ]] && continue
  for pattern in "${patterns[@]}"; do
    # shellcheck disable=SC2053 # the pattern is a glob on purpose
    [[ "$remote_ref" == $pattern ]] && gate=1
  done
done

mapfile -t repo_vars < <(git rev-parse --local-env-vars)
unset "${repo_vars[@]}"
bash scripts/check-private-data.sh
[[ "$gate" == 0 ]] || exec make check
