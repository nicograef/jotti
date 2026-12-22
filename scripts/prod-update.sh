#!/usr/bin/env bash
# prod-update.sh — safe update of the self-hosted production stack
#
# Usage:
#   make prod-update   # updates to JOTTI_VERSION from .env
#
# What it does:
#   1. Refuses a downgrade and any version that is not a pinned vX.Y.Z tag.
#   2. Takes a backup BEFORE any migration runs, starting Postgres if it is down.
#   3. Pulls, applies and waits for a healthy backend; on failure it prints a
#      copy-pasteable rollback path and exits non-zero. A rerun after a failed
#      update keeps that rollback path.
#   4. Removes jotti images other than the target and the previous release.
# Mirrors the Windows starter's update flow (windows/starter/main.go).
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

require_docker_stack "$COMPOSE_FILE"

# A pinned target also keeps the downgrade guard working: "latest" has no order.
TARGET_VERSION="$(require_pinned_version "update against")"

data_volume_exists || fatal "No jotti data found on this server. Use 'make prod-init' for the first deploy."
load_deploy_state
refuse_downgrade "$TARGET_VERSION"
take_predump "$COMPOSE_FILE"

if [[ -z "$DEPLOYED" ]]; then
  warn "The previous version is unknown. Updating to $TARGET_VERSION."
elif [[ "$TARGET_VERSION" == "$DEPLOYED" ]]; then
  warn "Target version ($TARGET_VERSION) equals the deployed version — re-deploying the same version."
else
  info "Updating: $DEPLOYED -> $TARGET_VERSION"
fi

rollback_guidance() {
  local previous="${DEPLOYED:-<previous version>}"
  echo "" >&2
  error "Update failed: the stack did not come up healthy."
  echo "" >&2
  warn "The backup from before the update:"
  warn "  $PREDUMP"
  if [[ "$PREDUMP" != "$FRESH_DUMP" ]]; then
    warn "It dates from the first failed attempt. Everything recorded since is only in:"
    warn "  $FRESH_DUMP"
  fi
  echo "" >&2
  warn "Roll back to $previous in four steps, the restore first:"
  warn "  1. ./scripts/prod-restore.sh --no-start $PREDUMP"
  warn "  2. Switch to the $previous project files (git checkout $previous)"
  warn "  3. Set JOTTI_VERSION=$previous in .env"
  warn "  4. make prod-up"
}

info "Pulling pinned images for $TARGET_VERSION..."
if ! docker compose -f "$COMPOSE_FILE" pull; then
  error "docker compose pull failed. No migration ran; the previous version is untouched."
  fatal "Check that $COMPOSE_FILE comes from the $TARGET_VERSION project files: each release ships its own."
fi

# --remove-orphans stops the containers of services the new compose file dropped.
info "Applying the update (this runs database migrations) and waiting for a healthy backend..."
save_deploy_state "$DEPLOYED" "$TARGET_VERSION" "$PREDUMP"
if ! docker compose -f "$COMPOSE_FILE" up -d --remove-orphans || ! wait_for_healthy jotti-backend; then
  rollback_guidance
  exit 1
fi
save_deploy_state "$TARGET_VERSION" "" ""
info "Backend healthy."

# The target and the previous release stay: the previous one is the rollback path.
if [[ -n "$DEPLOYED" ]]; then
  info "Removing jotti images other than $TARGET_VERSION and $DEPLOYED ..."
  while read -r image; do
    tag="${image##*:}"
    [[ "$tag" == "$TARGET_VERSION" || "$tag" == "$DEPLOYED" || "$tag" == "<none>" ]] && continue
    docker image rm "$image" >/dev/null || warn "Could not remove $image; the update itself succeeded."
  done < <(docker image ls --format '{{.Repository}}:{{.Tag}}' | grep '^ghcr\.io/nicograef/jotti-' || true)
fi
docker image prune -f >/dev/null || warn "docker image prune failed; the update itself succeeded."

DOMAIN="$(read_env JOTTI_DOMAIN)"
https_ok=false
if [[ -n "$DOMAIN" ]]; then
  info "Verifying https://$DOMAIN/api/health ..."
  wait_https_ok "https://$DOMAIN/api/health" 10 && https_ok=true
fi

echo ""
echo "=========================================="
printf "${GREEN} %s${NC}\n" "jotti — Update Complete"
echo "=========================================="
echo ""
echo "  Version: ${DEPLOYED:-unknown} -> $TARGET_VERSION"
if [[ -n "$DOMAIN" ]]; then
  echo "  Domain:  https://$DOMAIN"
  if [[ "$https_ok" == true ]]; then
    info "HTTPS check: OK (/api/health answered)"
  else
    warn "HTTPS did not return 200 yet — re-check in a minute or follow logs:"
    warn "  docker compose -f $COMPOSE_FILE logs -f reverse-proxy"
  fi
fi
echo ""
echo "  Pre-update backup: $PREDUMP"
echo "=========================================="
