#!/usr/bin/env bash
# check-pins.sh — repo gate: one pinned version per third-party image, Go minor and pnpm
#
# Usage:
#   make check-repo   # or: ./scripts/check-pins.sh
#
# Two stacks on different versions of one image behave differently while
# claiming to be the same deployment. Read are `image:` lines in
# docker-compose*.yml and .github/workflows/*.yml, `FROM` lines in every
# Dockerfile, and literal references to those image names in scripts/*.sh and
# windows/**/*.go. The golang image and every go directive (go.mod, go.work)
# share one Go minor, POSTGRES_WINDOWS_VERSION in scripts/einzeldatei-assets.sh
# equals the postgres image tag, the single file's go.mod names the containers'
# versions of Caddy, its plugins and golang-migrate, and frontend, website and e2e name one
# packageManager. The migrate CLI and corepack carry one version in both places that install them.
# jotti's own images (ghcr.io/nicograef/jotti-*) are exempt: their tag follows the
# release on purpose. The tag is compared up to the first "-", so
# caddy:2.11.4-builder and caddy:2.11.4 are one version; a digest pin counts as
# its own version.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

OWN_IMAGE_PREFIX="ghcr.io/nicograef/jotti-"

# `:(glob)` makes `**/` mean "zero or more directories", so a Dockerfile in the
# repository root is matched as well.
mapfile -t compose_files < <(git ls-files ':(glob)docker-compose*.yml')
mapfile -t dockerfiles < <(git ls-files ':(glob)**/Dockerfile*')
mapfile -t workflow_files < <(git ls-files ':(glob).github/workflows/*.yml')
# This script names example images in its comments, so it does not scan itself.
mapfile -t literal_files < <(
  git ls-files ':(glob)scripts/*.sh' ':(glob)windows/**/*.go' | grep -vxF 'scripts/check-pins.sh'
)

# collect_pins prints one "<image reference><TAB><file>:<line>" per pinned image.
collect_pins() {
  local file
  for file in "${compose_files[@]+"${compose_files[@]}"}" "${workflow_files[@]+"${workflow_files[@]}"}"; do
    awk -v file="$file" '
      match($0, /^[[:space:]]*image:[[:space:]]*/) {
        ref = substr($0, RSTART + RLENGTH)
        sub(/[[:space:]#].*$/, "", ref)
        gsub(/["'\'']/, "", ref)
        if (ref != "") print ref "\t" file ":" FNR
      }
    ' "$file"
  done
  # One awk process per file, so `stages` never leaks into the next Dockerfile.
  for file in "${dockerfiles[@]+"${dockerfiles[@]}"}"; do
    awk -v file="$file" '
      toupper($1) == "FROM" {
        ref = $2
        if (ref ~ /^--/) ref = $3
        gsub(/["'"'"']/, "", ref)
        # Not a pinned third-party image: the empty base image, a ref built from
        # a variable, or an earlier build stage of this same file.
        skip = (ref == "" || tolower(ref) == "scratch" || ref ~ /\$/ || tolower(ref) in stages)
        for (i = 3; i < NF; i++) {
          if (toupper($i) == "AS") stages[tolower($(i + 1))] = 1
        }
        if (!skip) print ref "\t" file ":" FNR
      }
    ' "$file"
  done
}

# image_tag prints the tag of a reference without its digest, or nothing. Only
# the last path segment can carry the tag, so the port of a registry host
# (`registry:5000/image`) is not mistaken for one.
image_tag() {
  local base="${1%%@*}" segment
  segment="${base##*/}"
  case "$segment" in
    *:*) printf '%s\n' "${segment##*:}" ;;
  esac
}

# image_name prints a reference without its digest and tag.
image_name() {
  local base="${1%%@*}" tag
  tag="$(image_tag "$1")"
  printf '%s\n' "${base%:"$tag"}"
}

# collect_literal_pins prints the same lines for references in literal_files to
# an image name that collect_pins found ($1: those names as one ERE
# alternation). A match is the name, not preceded by a character that could
# extend it or by the "@" of a URL host (postgres://...@postgres:5432), plus a
# tag that starts with a digit, optionally after "v".
collect_literal_pins() {
  local file
  [[ -n "$1" ]] || return 0
  for file in "${literal_files[@]+"${literal_files[@]}"}"; do
    NAMES_RE="$1" awk -v file="$file" '
      match($0, "(^|[^A-Za-z0-9./_@-])(" ENVIRON["NAMES_RE"] "):v?[0-9][A-Za-z0-9._-]*") {
        ref = substr($0, RSTART, RLENGTH)
        sub(/^[^A-Za-z0-9]/, "", ref)
        print ref "\t" file ":" FNR
      }
    ' "$file"
  done
}

mapfile -t pins < <(collect_pins)
names_re="$(
  for line in "${pins[@]+"${pins[@]}"}"; do
    ref="${line%%$'\t'*}"
    case "$ref" in
      "$OWN_IMAGE_PREFIX"*) continue ;;
    esac
    image_name "$ref"
  done | sort -u | sed 's/[.]/\\./g' | paste -sd '|' -
)"

declare -A version_count=()
declare -A version_seen=()
declare -A version_detail=()
violations=0

while IFS=$'\t' read -r ref loc; do
  case "$ref" in
    "$OWN_IMAGE_PREFIX"*) continue ;;
  esac

  # A digest pin carries its version after the "@"; what precedes it may still
  # carry a tag.
  digest=""
  case "$ref" in
    *@*) digest="${ref#*@}" ;;
  esac
  name="$(image_name "$ref")"
  tag="$(image_tag "$ref")"

  if [[ -n "$digest" ]]; then
    version="$digest"
  elif [[ -z "$tag" ]]; then
    error "$loc: image without a pinned tag: $ref"
    violations=$((violations + 1))
    continue
  else
    version="${tag%%-*}"
  fi
  key="$name"$'\t'"$version"
  if [[ -z "${version_seen[$key]:-}" ]]; then
    version_seen["$key"]=1
    version_count["$name"]=$(( ${version_count[$name]:-0} + 1 ))
    version_detail["$name"]="${version_detail[$name]:-}"$'\n'"  $version at $loc"
  fi
done < <(
  if [[ "${#pins[@]}" -gt 0 ]]; then
    printf '%s\n' "${pins[@]}"
  fi
  collect_literal_pins "$names_re"
)

# Sorted, so the report is the same on every run. The guard matters: printf
# without arguments would emit one empty line and turn it into an empty name.
names=()
if [[ "${#version_count[@]}" -gt 0 ]]; then
  mapfile -t names < <(printf '%s\n' "${!version_count[@]}" | sort)
fi

for name in "${names[@]+"${names[@]}"}"; do
  [[ "${version_count[$name]}" -le 1 ]] && continue

  error "$name is pinned to ${version_count[$name]} versions:"
  while IFS= read -r line; do
    [[ -n "$line" ]] && error "$line"
  done <<<"${version_detail[$name]}"
  violations=$((violations + 1))
done

# go_minor prints MAJOR.MINOR of a Go version such as 1.27 or 1.27.2.
go_minor() {
  local major rest
  major="${1%%.*}"
  rest="${1#*.}"
  printf '%s.%s\n' "$major" "${rest%%.*}"
}

# The golang image tag names the Go minor; the go directive of every go.mod and
# of go.work names the patch. All of them share one minor.
check_go_minor() {
  local line ref tag file version want="" where="" mismatches=0 seen=()
  for line in "${pins[@]+"${pins[@]}"}"; do
    ref="${line%%$'\t'*}"
    [[ "$(image_name "$ref")" == "golang" ]] || continue
    tag="${ref##*:}"
    seen+=("$(go_minor "${tag%%-*}")"$'\t'"${line#*$'\t'}")
  done
  while IFS= read -r file; do
    version="$(awk '$1 == "go" { print $2; exit }' "$file")"
    if [[ -z "$version" ]]; then
      error "$file: no go directive."
      mismatches=$((mismatches + 1))
      continue
    fi
    seen+=("$(go_minor "$version")"$'\t'"$file")
  done < <(git ls-files ':(glob)**/go.mod' ':(glob)go.work')

  for line in "${seen[@]+"${seen[@]}"}"; do
    if [[ -z "$want" ]]; then
      want="${line%%$'\t'*}"
      where="${line#*$'\t'}"
    elif [[ "${line%%$'\t'*}" != "$want" ]]; then
      error "${line#*$'\t'}: Go ${line%%$'\t'*}, $where pins Go $want."
      mismatches=$((mismatches + 1))
    fi
  done
  violations=$((violations + mismatches))
  if [[ "$mismatches" -eq 0 && -n "$want" ]]; then
    info "Go minor: $want in every golang image, go.mod and go.work."
  fi
}

check_go_minor

# The pin also covers the Postgres embedded in jotti.exe. Neither Linux nor Windows has a major
# upgrade path, so Postgres stays on 17.
check_postgres_windows() {
  local assets="scripts/einzeldatei-assets.sh" want line ref tag mismatches=0 pinned=0
  want="$(sed -n 's/^POSTGRES_WINDOWS_VERSION="\(.*\)"$/\1/p' "$assets")"
  if [[ -z "$want" ]]; then
    error "$assets: no POSTGRES_WINDOWS_VERSION."
    violations=$((violations + 1))
    return
  fi
  for line in "${pins[@]+"${pins[@]}"}"; do
    ref="${line%%$'\t'*}"
    [[ "$(image_name "$ref")" == "postgres" ]] || continue
    pinned=$((pinned + 1))
    tag="$(image_tag "$ref")"
    if [[ "${tag%%-*}" != "$want" ]]; then
      error "${line#*$'\t'}: postgres $tag, $assets pins POSTGRES_WINDOWS_VERSION $want."
      mismatches=$((mismatches + 1))
    fi
  done
  if [[ "$pinned" -eq 0 ]]; then
    error "No postgres image pin to compare POSTGRES_WINDOWS_VERSION $want with."
    mismatches=1
  fi
  violations=$((violations + mismatches))
  if [[ "$mismatches" -eq 0 ]]; then
    info "Postgres: $want in every postgres image and in $assets."
  fi
}

check_postgres_windows

# The single file links Caddy, its plugins and golang-migrate as libraries; the containers run the same versions.
# check_library LABEL MODULE WANT WHERE — compares MODULE in the single file's go.mod with WANT.
check_library() {
  local label="$1" module="$2" want="$3" where="$4" gomod="windows/einzeldatei/go.mod" have
  have="$(awk -v module="$module" '$1 == module { print $2; exit }' "$gomod")"
  if [[ -z "$want" ]]; then
    error "$where: no $label version."
  elif [[ -z "$have" ]]; then
    error "$gomod: no $module."
  elif [[ "$have" != "$want" ]]; then
    error "$gomod: $label $have, $where pins $want."
  else
    info "$label: $want in $where and in $gomod."
    return
  fi
  violations=$((violations + 1))
}

PROXY_DOCKERFILE="reverse-proxy/Dockerfile"
# xcaddy_plugin MODULE prints the version the proxy image builds MODULE with.
xcaddy_plugin() {
  sed -n "s|^ *--with ${1}@\([^ ]*\).*|\1|p" "$PROXY_DOCKERFILE"
}
caddy_version="$(sed -n 's/^FROM caddy:\([0-9.]*\)-builder .*/v\1/p' "$PROXY_DOCKERFILE")"
check_library "Caddy" github.com/caddyserver/caddy/v2 "$caddy_version" "$PROXY_DOCKERFILE"
check_library "acmedns" github.com/caddy-dns/acmedns "$(xcaddy_plugin github.com/caddy-dns/acmedns)" "$PROXY_DOCKERFILE"
check_library "caddy-ratelimit" github.com/mholt/caddy-ratelimit "$(xcaddy_plugin github.com/mholt/caddy-ratelimit)" "$PROXY_DOCKERFILE"
check_library "golang-migrate" github.com/golang-migrate/migrate/v4 \
  "$(sed -n 's/^ARG MIGRATE_VERSION=//p' database/migrate/Dockerfile)" database/migrate/Dockerfile

# check_pair LABEL HAVE FILE WANT WHERE — compares two pins of one tool; an empty one fails.
check_pair() {
  if [[ -n "$2" && "$2" == "$4" ]]; then
    info "$1: $4 in $5 and in $3."
    return
  fi
  error "$3: $1 ${2:-<none>}, $5 pins ${4:-<none>}."
  violations=$((violations + 1))
}
check_pair "migrate CLI" "$(sed -n 's/^MIGRATE_VERSION="\(.*\)"$/\1/p' scripts/setup-dev-tools.sh)" scripts/setup-dev-tools.sh \
  "$(sed -n 's/^ARG MIGRATE_VERSION=//p' database/migrate/Dockerfile)" database/migrate/Dockerfile
check_pair "corepack" "$(sed -n 's/.*npm install -g corepack@\([0-9.]*\).*/\1/p' docker-compose.yml)" docker-compose.yml \
  "$(sed -n 's/^ARG COREPACK_VERSION=//p' "$PROXY_DOCKERFILE")" "$PROXY_DOCKERFILE"

# jq fails on a missing file or field, so a renamed package turns the gate red.
pnpm_pins="$(jq -r '.packageManager // error("no packageManager field")' \
  frontend/package.json website/package.json e2e/package.json)" || fatal "cannot read packageManager."
if [[ "$(sort -u <<<"$pnpm_pins" | wc -l)" -ne 1 ]]; then
  error "packageManager differs in frontend, website and e2e:"$'\n'"$pnpm_pins"
  violations=$((violations + 1))
fi

if [[ "$violations" -gt 0 ]]; then
  fatal "$violations version pin violation(s) found."
fi

info "Every third-party image, Go directive and packageManager field carries one pinned version."
