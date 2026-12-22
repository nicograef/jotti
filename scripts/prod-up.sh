#!/usr/bin/env bash
# prod-up.sh — starts or restarts the self-hosted production stack at its pinned version
#
# Usage:
#   make prod-up
#
# What it does:
#   1. Refuses a JOTTI_VERSION newer than the deployed one: its migrations need the
#      backup make prod-update takes.
#   2. Takes that backup itself when the deployed version is unknown.
#   3. Starts the stack and records the version that came up healthy.
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
cd "$SCRIPT_DIR/.."

require_docker_stack "$COMPOSE_FILE"
VERSION="$(require_pinned_version start)"

load_deploy_state
if is_older "${DEPLOYED:-$ATTEMPTED}" "$VERSION"; then
  fatal "JOTTI_VERSION ($VERSION) is newer than the deployed ${DEPLOYED:-$ATTEMPTED}. Run 'make prod-update': it takes a backup first."
fi
if [[ -z "$DEPLOYED" ]] && data_volume_exists; then
  take_predump "$COMPOSE_FILE"
  save_deploy_state "$DEPLOYED" "$VERSION" "$PREDUMP"
fi

# reverse-proxy depends on a healthy backend, so a clean exit proves the version runs.
if ! docker compose -f "$COMPOSE_FILE" up -d --remove-orphans; then
  [[ -z "$PREDUMP" ]] || error "The backup from before the last version change: $PREDUMP"
  fatal "The stack did not come up healthy. Check the logs: make prod-logs"
fi
save_deploy_state "$VERSION" "" ""
info "jotti $VERSION is running."
