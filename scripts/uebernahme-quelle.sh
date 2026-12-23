#!/usr/bin/env bash
# uebernahme-quelle.sh — data of a real Docker installation for the takeover test of jotti.exe
#
# Usage:
#   ./scripts/uebernahme-quelle.sh versionen            # the releases to test, one per line
#   ./scripts/uebernahme-quelle.sh <version> <folder>   # fills the new folder <folder>
#
# Starts the published ZIP of <version> with its own images, seeds it and reads it with the code of
# jotti.exe (TestHole_DockerInstallation), which also checks that no volume changes and that exactly
# the containers that ran before run again. <folder> then holds daten.dump, kennzahlen.json, caddy/
# and install.json for `einzeldatei-smoke.sh uebernahme`. The .env stays out: jotti.exe takes no
# secret from it.
#
# Needs gh and Docker. Publishes no port. Refuses beside an existing installation: it removes the
# containers and volumes of the Compose project at the end.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

REPO=nicograef/jotti
PROJECT=jotti-local

usage() {
  fatal "Usage: $0 versionen | <version> <folder>"
}

# versionen prints v0.19.1 and the newest 0.x release: later majors may ship no Docker ZIP.
versionen() {
  local newest
  newest="$(gh release list --repo "$REPO" --limit 100 --json tagName --jq '.[].tagName' | grep '^v0\.' | sort -V | tail -n1)"
  [[ -n "$newest" ]] || fatal "GitHub lists no 0.x release."
  printf '%s\n' v0.19.1 "$newest" | sort -uV
}

compose() {
  docker compose -f "$WORK/zip/docker-compose.yml" -f "$WORK/ohne-ports.yml" "$@"
}

cleanup() {
  local status=$?
  if [[ "$status" -ne 0 ]]; then
    compose ps -a >&2 || true
    compose logs --tail 40 >&2 || true
  fi
  compose down --volumes --timeout 10 >&2 || true
  rm -rf "$WORK"
}

quelle() {
  local version="$1" folder="$2" file
  [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage
  [[ ! -e "$folder" ]] || fatal "$folder exists."
  if [[ -n "$(docker volume ls -q --filter "name=^${PROJECT}_")$(docker ps -aq --filter "label=com.docker.compose.project=$PROJECT")" ]]; then
    fatal "This host has a jotti installation ($PROJECT); the script would remove its data."
  fi

  WORK="$(mktemp -d)"
  mkdir "$WORK/zip"
  gh release download "$version" --repo "$REPO" --pattern "jotti-windows-$version.zip" --dir "$WORK"
  unzip -q "$WORK/jotti-windows-$version.zip" -d "$WORK/zip"
  file="$(find "$WORK/zip" -name 'docker-compose*.yml')"
  [[ -f "$file" ]] || fatal "The ZIP of $version holds no single Compose file."
  if [[ "$file" != "$WORK/zip/docker-compose.yml" ]]; then
    mv "$file" "$WORK/zip/docker-compose.yml"
  fi
  printf 'services:\n  reverse-proxy:\n    ports: !reset []\n' >"$WORK/ohne-ports.yml"

  export POSTGRES_USER=admin POSTGRES_PASSWORD JWT_SECRET RELAY_AUTH_TOKEN
  POSTGRES_PASSWORD="$(openssl rand -hex 24)"
  JWT_SECRET="$(openssl rand -hex 32)"
  RELAY_AUTH_TOKEN="$(openssl rand -hex 32)"
  # Nothing registers with auth.jotti.rocks or spends Let's Encrypt limits.
  export ACMEDNS_BASE_URL=http://127.0.0.1:9 PROXY_LE_STAGING=1 LAN_IP=192.168.178.20

  trap cleanup EXIT
  compose up --no-start --quiet-pull
  # Made-up credentials of a trusted address, before the proxy would register some.
  printf '{"username":"uebernahme","password":"%s","subdomain":"uebernahme-test"}\n' "$(openssl rand -hex 20)" \
    | docker run --rm -i --network none --tmpfs /var/lib/postgresql/data -v "${PROJECT}_proxy-state:/state" \
      --entrypoint sh "$POSTGRES_IMAGE" -c 'cat >/state/install.json; chmod 644 /state/install.json'
  compose up -d --wait --wait-timeout 180 postgres backend reverse-proxy
  compose run --rm --no-deps -e JOTTI_ALLOW_SEED=1 backend seed
  for _ in $(seq 30); do
    ! docker exec jotti-reverse-proxy-local test -s /data/caddy/pki/authorities/local/root.crt || break
    sleep 1
  done

  mkdir -p "$folder"
  (cd "$PROJECT_ROOT/windows/einzeldatei" &&
    UEBERNAHME_ORDNER="$(realpath "$folder")" go test -tags=integration -count=1 -v -run '^TestHole_DockerInstallation$' ./internal/uebernahme/)
  info "$folder holds the data of $version."
}

case "${1:-}" in
  versionen)
    [[ $# -eq 1 ]] || usage
    versionen
    ;;
  *)
    [[ $# -eq 2 ]] || usage
    quelle "$1" "$(realpath -m "$2")"
    ;;
esac
