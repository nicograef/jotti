#!/usr/bin/env bash
# druck-emulator.sh — prints every Bon type through the real relay into a third-party printer simulator
#
# Usage:
#   ./scripts/druck-emulator.sh
#
# Environment:
#   DRUCK_EMULATOR_OUT   directory for the PNGs, default a new one under TMPDIR
#
# What it does:
#   1. Builds the simulator from a pinned commit. Only this step has network access.
#   2. Runs it in a container without network, mounts, privileges or secrets.
#   3. Runs the relay and TestBons_FremderEmulator in a second container on the same loopback.
#      The test compares each QR code in the PNG with the Beleg and keeps all PNGs.
#   4. Removes both containers and the simulator image.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

# MIT. If it breaks, macchie/escpos-virtual-printer is the alternative.
SIMULATOR_REPO="https://github.com/yoandryrf/escpos-printer-simulator.git"
SIMULATOR_COMMIT="9e1164d57895a6b4f595d608709c9d8c09d35a6c"
IMAGE="jotti-druck-emulator:$SIMULATOR_COMMIT"
GO_IMAGE="golang:1.27-alpine"

WORK="$(mktemp -d)"
OUT="${DRUCK_EMULATOR_OUT:-$(mktemp -d)}"
mkdir -p "$OUT" "$WORK/simulator" "$WORK/bin"
OUT="$(cd "$OUT" && pwd)"
SIMULATOR=""

cleanup() {
  [[ -z "$SIMULATOR" ]] || docker rm -f "$SIMULATOR" >/dev/null 2>&1 || true
  docker rmi -f "$IMAGE" >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

info "Building the simulator at $SIMULATOR_COMMIT ..."
git init -q "$WORK/simulator"
git -C "$WORK/simulator" fetch -q --depth 1 "$SIMULATOR_REPO" "$SIMULATOR_COMMIT"
git -C "$WORK/simulator" -c advice.detachedHead=false checkout -q FETCH_HEAD
# go build runs no code from the module; go.sum pins its dependencies.
docker build -q -t "$IMAGE" -f - "$WORK/simulator" >/dev/null <<DOCKERFILE
FROM $GO_IMAGE AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /printersim ./cmd/printersim
FROM scratch
COPY --from=build /printersim /printersim
USER 65534:65534
ENTRYPOINT ["/printersim", "--http", "127.0.0.1:8080", "--jobs-dir", "/jobs"]
DOCKERFILE

info "Building the relay and the test ..."
CGO_ENABLED=0 go -C "$PROJECT_ROOT/windows/relay" build -o "$WORK/bin/relay" .
CGO_ENABLED=0 go -C "$PROJECT_ROOT/backend" test -c -o "$WORK/bin/bons.test" ./api/druck/bondruck/application/escpos

LOCKED=(--read-only --cap-drop ALL --security-opt no-new-privileges)
SIMULATOR="$(docker run -d --network none "${LOCKED[@]}" --tmpfs /jobs:mode=1777 "$IMAGE")"

info "Printing every Bon type ..."
# The token only satisfies the relay's config check; the Kasse is the test itself.
if ! docker run --rm --network "container:$SIMULATOR" "${LOCKED[@]}" --user "$(id -u):$(id -g)" \
  -v "$WORK/bin:/jotti:ro" -v "$OUT:/out" \
  -e RELAY_BACKEND_URL=http://127.0.0.1:3000 -e RELAY_AUTH_TOKEN=emulator -e RELAY_POLL_SECONDS=1 \
  -e JOTTI_DRUCK_EMULATOR=/out "$GO_IMAGE" \
  sh -c 'cd /tmp && /jotti/relay & exec /jotti/bons.test -test.run "^TestBons_FremderEmulator$" -test.v'; then
  docker logs "$SIMULATOR" >&2
  fatal "The simulator disagrees; PNGs so far: $OUT"
fi
info "PNGs: $OUT"
