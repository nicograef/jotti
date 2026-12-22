#!/usr/bin/env bash
# reset-and-seed.sh — resets the jotti.rocks demo database and re-seeds it
#
# Usage:
#   make rocks-reset-and-seed
#
# Deletes the demo stack's database volume, restarts the stack and runs
# `jotti seed`; the certificate volume stays. NOT for self-hosted production.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

(( $# == 0 )) || fatal "reset-and-seed.sh takes no arguments."

COMPOSE_FILE=docker-compose.rocks.yml

PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

require_docker_stack "$COMPOSE_FILE"
require_rocks_stack

info "Stopping jotti.rocks demo stack..."
docker compose -f "$COMPOSE_FILE" down

if docker volume inspect jotti_postgres-data >/dev/null 2>&1; then
  info "Removing database volume: jotti_postgres-data"
  docker volume rm jotti_postgres-data
else
  warn "Database volume jotti_postgres-data not found; continuing"
fi

# The backend waits for a healthy postgres and the finished migrate service, so
# `up -d` returns only once the seed can run.
info "Starting jotti.rocks demo stack..."
docker compose -f "$COMPOSE_FILE" up -d --build

info "Seeding demo data via seed subcommand (guard + projection rebuild included)..."
docker compose -f "$COMPOSE_FILE" exec -T backend jotti seed

echo ""
info "Done. jotti.rocks demo DB reset + seed completed."
info "The certificate volume (caddy-data) is NOT touched."
