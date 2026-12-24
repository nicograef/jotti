#!/usr/bin/env bash
# prod-restore.sh — restores a production dump (DESTRUCTIVE)
#
# Usage:
#   make prod-restore
#   ./scripts/prod-restore.sh [--no-start] [DUMP]   # default: the newest dump in BACKUP_DIR
#
# What it does:
#   1. Rejects a corrupt or truncated dump before the stack is touched.
#   2. Asks for confirmation, stops the application services, and replaces the whole
#      schema by the dump in one transaction: a failure leaves the database unchanged.
#   3. Refreshes planner statistics and restarts the full stack. --no-start leaves it
#      stopped, for a rollback: the current version would migrate the old data again.
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

require_docker_stack "$COMPOSE_FILE"

START=true
if [[ "${1:-}" == "--no-start" ]]; then
  START=false
  shift
fi
(( $# <= 1 )) || fatal "Usage: ./scripts/prod-restore.sh [--no-start] [DUMP]"

resolve_backup_dir
select_dump "$BACKUP_DIR" "${1:-}"
load_deploy_state
START_COMMAND="make $([[ -n "$ATTEMPTED" ]] && echo prod-update || echo prod-up)"

if (( ${#DUMPS_FOUND[@]} > 0 )); then
  info "Available backups in $BACKUP_DIR:"
  for d in "${DUMPS_FOUND[@]}"; do
    echo "    $d"
  done
fi

# Reject a corrupt archive before the stack is touched; the same check guards
# the write side in prod-backup.sh.
if [[ "$SELECTED" == *.gz ]]; then
  info "Checking the archive (gzip -t) ..."
  if ! gzip -t "$SELECTED"; then
    fatal "Integrity check failed (gzip -t): $SELECTED is corrupt. Nothing was changed."
  fi
fi

# A dump cut at a statement boundary restores without an SQL error; only
# pg_dump's closing comment proves the file is complete.
dump_tail="$(decompress | tail -n 20)"
if ! grep -qx -- '-- PostgreSQL database dump complete' <<<"$dump_tail"; then
  fatal "$SELECTED lacks pg_dump's closing line, so it is truncated. Nothing was changed."
fi

echo ""
warn "This will OVERWRITE the current jotti database with:"
warn "  Dump:    $SELECTED"
warn "  Stack:   $COMPOSE_FILE"
warn "All data created since that backup will be lost."
read -r -p "Continue? Type 'yes' to proceed: " answer
[[ "$answer" == "yes" ]] || fatal "Aborted by user. Nothing was changed."

info "Starting the database ..."
docker compose -f "$COMPOSE_FILE" up -d --wait postgres

info "Stopping application services during the restore ..."
docker compose -f "$COMPOSE_FILE" stop backend reverse-proxy

# pg_dump --clean drops only what the dump knows, and tables of a newer version would
# block that, so the schema goes first. psql ignores -1 without -f, hence `-f -` for stdin.
info "Restoring $SELECTED ..."
if ! decompress | docker compose -f "$COMPOSE_FILE" exec -T postgres \
       sh -c 'psql -U "$POSTGRES_USER" -d jotti -q -1 -v ON_ERROR_STOP=1 \
         -c "SET client_min_messages = warning; DROP SCHEMA public CASCADE; CREATE SCHEMA public" -f -'; then
  error "Restore failed and was rolled back; the database is unchanged."
  error "Application services are stopped. Restart them: $START_COMMAND"
  exit 1
fi

# A restored database has no planner statistics until autovacuum reaches it.
info "Updating planner statistics ..."
if ! docker compose -f "$COMPOSE_FILE" exec -T postgres \
       sh -c 'vacuumdb -U "$POSTGRES_USER" -d jotti --analyze-in-stages'; then
  warn "vacuumdb failed; the data is restored, autovacuum will analyze it later."
fi

if [[ "$START" == false ]]; then
  # Outside an unfinished update, only the operator knows which version the dump fits.
  save_deploy_state "${ATTEMPTED:+$DEPLOYED}" "" ""
  echo ""
  info "Restore complete. jotti is stopped. Next: the project files and JOTTI_VERSION of the dump's version, then make prod-up."
  exit 0
fi

info "Restarting the full stack ..."
if ! start_stack "$COMPOSE_FILE"; then
  error "The backup is restored, but jotti did not come up healthy."
  fatal "Fix the cause, then start jotti: $START_COMMAND"
fi
save_deploy_state "$(read_env JOTTI_VERSION)" "" ""

echo ""
info "Restore complete. jotti is running again."
