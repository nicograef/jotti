#!/usr/bin/env bash
# test-integration.sh — integration tests of the backend and of jotti.exe against a throwaway Postgres
#
# Usage:
#   make check-integration
#   TEST_PG_PORT=5433 ./scripts/test-integration.sh   # when 5432 is taken
#   TEST_PKG='./repository/produkt_repo/' TEST_RUN='^TestCreateProdukt$' make check-integration
#
# Environment:
#   TEST_PG_CONTAINER, TEST_PG_PORT   container name and host port; parallel runs need their own
#   TEST_PKG                          space-separated packages relative to backend/, default ./... ;
#                                     setting it leaves out windows/einzeldatei
#   TEST_RUN                          go test -run pattern; also sets -v
#
# What it does:
#   1. Starts a fresh Postgres container and waits until a TCP query passes.
#   2. Applies every migration in database/migrations.
#   3. Runs `go test -tags=integration` serially and removes the container on exit.
#   4. Runs the takeover test of windows/einzeldatei against the same container.
#   5. Runs the service tests of windows/einzeldatei inside the Postgres image, because the
#      service starts and stops its own Postgres.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

TEST_PG_CONTAINER="${TEST_PG_CONTAINER:-jotti-postgres-test}"
TEST_PG_PORT="${TEST_PG_PORT:-5432}"
EINZELDATEI=1
[[ -z "${TEST_PKG:-}" ]] || EINZELDATEI=0
TEST_PKG="${TEST_PKG:-./...}"
TEST_RUN="${TEST_RUN:-}"

cleanup() {
  info "Removing $TEST_PG_CONTAINER ..."
  docker rm -fv "$TEST_PG_CONTAINER" "$TEST_PG_CONTAINER-dienst" >/dev/null 2>&1 || true
  [[ -z "${TEST_DIR:-}" ]] || rm -rf "$TEST_DIR"
}
trap cleanup EXIT

start_throwaway_postgres "$TEST_PG_CONTAINER" "$TEST_PG_PORT"

# -p 1: every package shares this one database, so parallel packages would
# pollute each other's data.
info "Running integration tests ..."
cd "$PROJECT_ROOT/backend"
read -r -a test_pkgs <<<"$TEST_PKG"
run_args=()
if [[ -n "$TEST_RUN" ]]; then
  run_args=(-run "$TEST_RUN" -v)
fi
export TEST_PG_CONTAINER
export POSTGRES_HOST=localhost
export POSTGRES_PORT="$TEST_PG_PORT"
export POSTGRES_USER=admin
export POSTGRES_PASSWORD=admin
export POSTGRES_DBNAME=jotti
export JWT_SECRET=test-secret
export RELAY_AUTH_TOKEN=test-relay-token
go test -tags=integration -count=1 -shuffle=on -race -p 1 "${run_args[@]}" "${test_pkgs[@]}"

if [[ "$EINZELDATEI" -eq 1 ]]; then
  info "Running the takeover test of jotti.exe ..."
  (cd "$PROJECT_ROOT/windows/einzeldatei" &&
    go test -tags=integration -count=1 -race "${run_args[@]}" ./internal/uebernahme/)

  info "Running the service tests of jotti.exe inside $POSTGRES_IMAGE ..."
  TEST_DIR="$(mktemp -d)"
  # Without cgo, because the image may carry an older glibc than this host.
  (cd "$PROJECT_ROOT/windows/einzeldatei" &&
    CGO_ENABLED=0 go test -c -tags=integration -o "$TEST_DIR/dienst.test" ./internal/service/)
  chmod 755 "$TEST_DIR"
  # The tests read the migrations relative to their package, as go test runs them.
  docker run --rm --name "$TEST_PG_CONTAINER-dienst" --user postgres --network none \
    --tmpfs /var/lib/postgresql/data \
    -v "$TEST_DIR/dienst.test:/dienst.test:ro" \
    -v "$PROJECT_ROOT/database/migrations:/jotti/database/migrations:ro" \
    -w /jotti/windows/einzeldatei/internal/service \
    -e POSTGRES_BIN=/usr/lib/postgresql/17/bin -e ACMEDNS_BASE_URL=http://127.0.0.1:9 \
    "$POSTGRES_IMAGE" /dienst.test -test.v -test.run "${TEST_RUN:-^TestStack_}"
fi

info "Integration tests passed."
