#!/usr/bin/env bash
# pre-push.sh – git pre-push hook: runs the scoped gate before every push
#
# Usage:
#   make hooks    # links .git/hooks/pre-push to this file
#
# What it does:
#   1. Clears the repository variables git exports to hooks. From a linked worktree
#      GIT_DIR is set, and a test's `git -C <tmp> init` would act on this repo.
#   2. Runs `make check`; a failing gate aborts the push. Its scope, the diff from the
#      merge-base with origin/main, covers the unpushed commits and the dirty tree.
set -euo pipefail

mapfile -t repo_vars < <(git rev-parse --local-env-vars)
unset "${repo_vars[@]}"
exec make check
