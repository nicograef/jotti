#!/usr/bin/env bash
# pre-push.sh – git pre-push hook: runs the push gate before every push
#
# Usage:
#   make hooks    # links .git/hooks/pre-push to this file
#
# What it does:
#   1. Runs `make push-gate`; a failing gate aborts the push.
set -euo pipefail

exec make push-gate
