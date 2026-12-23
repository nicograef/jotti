#!/usr/bin/env bash
# einzeldatei-build.sh — cross-compiles windows/einzeldatei/jotti.exe; every build of the file uses it
#
# Usage:
#   make build-einzeldatei-windows VERSION=v1.2.3   # fills the assets first
#   VERSION=v1.2.3 ./scripts/einzeldatei-build.sh [output]
#
# Environment:
#   VERSION   version baked into the file, default dev
#   KAPUTT    1 adds a migration that works and one that fails, for a -ci version only: the smoke mode
#             betrieb needs an update that breaks halfway
#
# Caddy's service_windows.go registers Caddy at the service control manager from an init function, in
# every process Windows starts as a service. A process has one such registration, so jotti's own handler
# would never run. Go replaces no single file of a module, so the build uses a copy of the verified
# module without that file, through a go.work of its own. Both live in build/einzeldatei/, outside
# every Go module, because goimports walks those. Tests, lint and govulncheck use the module itself.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

VERSION="${VERSION:-dev}"
OUTPUT="$(realpath -m "${1:-$PROJECT_ROOT/windows/einzeldatei/jotti.exe}")"
mkdir -p "$(dirname "$OUTPUT")"
CADDY=github.com/caddyserver/caddy/v2
LEFT_OUT=service_windows.go

cd "$PROJECT_ROOT/windows/einzeldatei"
GOWORK=off go mod download # with the workspace it would rewrite go.work.sum
GOWORK=off go mod verify >&2
module="$(GOWORK=off go list -m -f '{{.Dir}}' "$CADDY")"
version="$(GOWORK=off go list -m -f '{{.Version}}' "$CADDY")"
[[ -f "$module/$LEFT_OUT" ]] || fatal "$CADDY $version has no $LEFT_OUT; check where Caddy registers its Windows service now."

# The copy stays for the next build, which holds it against the module again.
build="$PROJECT_ROOT/build/einzeldatei"
copy="$build/caddy-$version"
mkdir -p "$copy"
if [[ ! -f "$copy/go.mod" ]]; then
  # go.mod comes last: a copy cut short is completed by the next build. The module cache is read-only.
  tar -C "$module" --mode=u+w --exclude="./$LEFT_OUT" --exclude=./go.mod -cf - . | tar -C "$copy" -xf -
  cp --no-preserve=mode "$module/go.mod" "$copy/go.mod"
fi
difference="$(diff -rq "$module" "$copy" || true)"
[[ "$difference" == "Only in $module: $LEFT_OUT" ]] \
  || fatal "$copy differs from $CADDY $version in more than $LEFT_OUT; remove it and build again:"$'\n'"$difference"

# The workspace takes the highest version any member asks for, so it holds only what jotti.exe links.
sed -E "/^[[:space:]]+\.\/resolver$/d; s|^([[:space:]]+)\./(.*)$|\1\"$PROJECT_ROOT/\2\"|" "$PROJECT_ROOT/go.work" >"$build/go.work"
printf '\nreplace %s => %s\n' "$CADDY" "\"$copy\"" >>"$build/go.work"
if [[ -f "$PROJECT_ROOT/go.work.sum" ]]; then
  cp "$PROJECT_ROOT/go.work.sum" "$build/go.work.sum"
fi

broken=("$PROJECT_ROOT/windows/einzeldatei/assets/files/migrations/998_kaputt.up.sql"
  "$PROJECT_ROOT/windows/einzeldatei/assets/files/migrations/999_kaputt.up.sql")
rm -f "${broken[@]}"
if [[ "${KAPUTT:-}" == 1 ]]; then
  [[ "$VERSION" == *-ci ]] || fatal "KAPUTT=1 builds only a -ci version, not $VERSION."
  trap 'rm -f "${broken[@]}"' EXIT
  echo 'CREATE TABLE kaputt (id integer);' >"${broken[0]}"
  echo 'SELECT fehlt FROM kaputt;' >"${broken[1]}"
fi

copyright="$(sed -nE 's/^Copyright \(c\) ([0-9-]+ [^,]+),.*/\1/p' "$PROJECT_ROOT/LICENSE")"
[[ -n "$copyright" ]] || fatal "LICENSE names no copyright holder."
GOWORK=off go run ./internal/dateiinfo -version "$VERSION" -copyright "(c) $copyright" \
  -manifest jotti.manifest -o rsrc_windows_amd64.syso

# -w drops 18 MB of debug information; the symbol table stays for the check below.
info "Building $OUTPUT ($VERSION) with Caddy $version without $LEFT_OUT ..."
GOWORK="$build/go.work" GOOS=windows GOARCH=amd64 go build -ldflags "-w -X main.version=$VERSION" -o "$OUTPUT" .

# The first check proves that the second one can see symbols at all.
symbols="$(go tool nm "$OUTPUT")"
grep -qF 'einzeldatei/internal/service.handler' <<<"$symbols" || fatal "$OUTPUT carries no service handler of jotti."
if grep -qF "$CADDY.runner" <<<"$symbols"; then
  fatal "$OUTPUT still registers Caddy as the Windows service."
fi
info "$OUTPUT: $(wc -c <"$OUTPUT") bytes; jotti owns the Windows service."
