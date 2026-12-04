#!/usr/bin/env bash
# pre-push.sh – git pre-push hook: runs the scoped gate before every push
#
# Usage:
#   make hooks    # links .git/hooks/pre-push to this file
#
# What it does:
#   1. Runs `make check`; a failing gate aborts the push. Its scope, the diff from the
#      merge-base with origin/main, covers the unpushed commits and the dirty tree.
set -euo pipefail

exec make check
