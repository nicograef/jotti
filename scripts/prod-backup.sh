#!/usr/bin/env bash
# prod-backup.sh — database backup of the self-hosted production stack
#
# Usage:
#   make prod-backup
#   BACKUP_DIR=/mnt/usb BACKUP_KEEP=30 ./scripts/prod-backup.sh
#
# What it does:
#   1. Dumps the running Postgres (--clean --if-exists) gzip-compressed to a
#      .partial file in BACKUP_DIR, mode 600.
#   2. Checks the archive with gzip -t, then promotes it to jotti-<timestamp>.sql.gz.
#   3. Run as root, hands the directory and every dump to the project's owner.
#   4. Keeps the newest BACKUP_KEEP dumps and pings BACKUP_PING_URL when set.
#   5. Prints the new dump's path as the only line on stdout; logs go to stderr.
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

require_docker_stack "$COMPOSE_FILE"

resolve_backup_dir
BACKUP_KEEP="${BACKUP_KEEP:-$(read_env BACKUP_KEEP)}"
[[ -n "$BACKUP_KEEP" ]] || BACKUP_KEEP="14"

# Bash reads a leading zero as octal, so 08 would be an error and 010 would mean 8.
if ! [[ "$BACKUP_KEEP" =~ ^(-?)0*([0-9]+)$ ]]; then
  fatal "BACKUP_KEEP must be an integer (got: $BACKUP_KEEP)."
fi
BACKUP_KEEP="${BASH_REMATCH[1]}${BASH_REMATCH[2]}"

BACKUP_PING_URL="${BACKUP_PING_URL:-$(read_env BACKUP_PING_URL)}"

# A dump holds every cash-register record in clear text, so it stays readable by
# its owner alone. umask covers everything created from here on (directory, dump,
# .partial); chmod pulls an already existing, too permissive directory in line.
umask 077
require_readable "$BACKUP_DIR"
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR" || fatal "Cannot set mode 700 on $BACKUP_DIR (owner or filesystem?)."

# The postgres role lives in the container's own POSTGRES_USER env, so the dump
# never drifts from whatever .env configured. Local socket connections inside
# the container are trust-authenticated, so no password is needed.
TIMESTAMP="$(date +%Y%m%d-%H%M%S)"
OUTFILE="$BACKUP_DIR/jotti-$TIMESTAMP.sql.gz"
TMPFILE="$OUTFILE.partial"

cleanup() { rm -f "$TMPFILE"; }
trap cleanup EXIT

info "Dumping database to $OUTFILE ..."
if ! docker compose -f "$COMPOSE_FILE" exec -T postgres \
       sh -c 'pg_dump --clean --if-exists -U "$POSTGRES_USER" -d jotti' \
     | gzip -c > "$TMPFILE"; then
  fatal "pg_dump failed. Is the stack running? Start it with: make prod-up"
fi

# A truncated pipe or a broken gzip stream must never masquerade as a backup.
# Verify the compressed dump before promoting the .partial file; on failure the
# EXIT trap discards it, so no .sql.gz is ever left behind.
if ! gzip -t "$TMPFILE"; then
  fatal "Integrity check failed (gzip -t): the dump is corrupt and was discarded."
fi
mv "$TMPFILE" "$OUTFILE"
chmod 600 "$OUTFILE"

# The success message must not cover a world-readable dump: a target filesystem
# without Unix modes (exFAT, a CIFS mount with fmask) ignores chmod silently.
OUTFILE_MODE="$(stat -c '%a' "$OUTFILE")"
if [[ "$OUTFILE_MODE" != "600" ]]; then
  fatal "Backup file mode is $OUTFILE_MODE, expected 600: $OUTFILE"
fi
own_like_project "$BACKUP_DIR" "$BACKUP_DIR"/jotti-*.sql.gz

info "Backup created: $OUTFILE ($(du -h "$OUTFILE" | cut -f1))"

# Timestamped names sort lexicographically == chronologically, so the oldest
# beyond BACKUP_KEEP are the leading entries. A non-positive keep deletes
# nothing — a misconfiguration must never wipe all backups. The rollback point of
# an unfinished update stays, however long that update is left unfinished.
if (( BACKUP_KEEP <= 0 )); then
  warn "BACKUP_KEEP=$BACKUP_KEEP (<=0): keeping all backups, no rotation."
else
  mapfile -t dumps < <(find "$BACKUP_DIR" -maxdepth 1 -type f -name 'jotti-*.sql.gz' -printf '%f\n' | sort)
  total=${#dumps[@]}
  predump="$(read_env predump "$(deploy_state_file)")"
  if (( total > BACKUP_KEEP )); then
    for ((i = 0; i < total - BACKUP_KEEP; i++)); do
      [[ "${dumps[i]}" != "${predump##*/}" ]] || continue
      info "Rotating old backup: ${dumps[i]}"
      rm -f "$BACKUP_DIR/${dumps[i]}"
    done
  fi
fi

# Only after a fully successful, integrity-checked dump: ping an optional
# monitor so it can alarm when the ping ever stops arriving. A failed ping is a
# warning, never a script error — the backup itself already succeeded.
if [[ -n "$BACKUP_PING_URL" ]]; then
  if curl -fsS --connect-timeout 5 --max-time 10 "$BACKUP_PING_URL" >/dev/null 2>&1; then
    info "Success ping sent to BACKUP_PING_URL."
  else
    warn "Success ping to BACKUP_PING_URL failed (backup is fine)."
  fi
fi

echo "" >&2
info "Done. Copy backups off this server regularly (10-year retention; see docs/leitfaden/datenaufbewahrung.md)."
printf '%s\n' "$OUTFILE"
