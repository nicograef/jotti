#!/usr/bin/env bash
# check-pins.sh — repo gate: one pinned version per third-party image, SHA-pinned actions
#
# Usage:
#   make check-repo   # or: ./scripts/check-pins.sh
#   Exceptions: scripts/check-pins.allow (image name, "# reason").
#
# Two stacks on different versions of one image behave differently while
# claiming to be the same deployment. Read are `image:` lines in
# docker-compose*.yml and .github/workflows/*.yml, `FROM` lines in every
# Dockerfile, literal references to those image names in scripts/*.sh and
# windows/**/*.go, the packageManager and prettier fields of frontend, website
# and e2e, and the typescript field of frontend and e2e. website stays on
# TypeScript 6: astro check refuses TypeScript 7. The golang image and every go
# directive (go.mod, go.work) share one Go minor. POSTGRES_WINDOWS_VERSION in
# scripts/einzeldatei-assets.sh equals the postgres image tag.
# jotti's own images (ghcr.io/nicograef/jotti-*) are exempt: their tag follows the
# release on purpose. The tag is compared up to the first "-", so
# caddy:2.11.4-builder and caddy:2.11.4 are one version; a digest pin counts as
# its own version. Every `uses:` in .github/workflows/*.yml names a full commit
# SHA plus a `# vX.Y.Z` comment: a tag can be moved to other code after review.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

ALLOWLIST="scripts/check-pins.allow"
OWN_IMAGE_PREFIX="ghcr.io/nicograef/jotti-"
PACKAGE_JSONS=(frontend/package.json website/package.json e2e/package.json)
TYPESCRIPT_PACKAGE_JSONS=(frontend/package.json e2e/package.json)

load_allowlist "$ALLOWLIST" name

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

  allowlisted "$name" && continue

  error "$name is pinned to ${version_count[$name]} versions (allow it in $ALLOWLIST):"
  while IFS= read -r line; do
    [[ -n "$line" ]] && error "$line"
  done <<<"${version_detail[$name]}"
  violations=$((violations + 1))
done

violations=$((violations + $(report_stale_allowlist "exception matches nothing any more: %s")))

# compare_package_field requires one literal value for the JSON key $1 in every
# package.json that follows it. A missing file is a rename that must turn the
# gate red, not silently shrink its scope.
compare_package_field() {
  local key="$1" file value i mismatches
  shift
  local targets=("$@") files=() values=()
  for file in "${targets[@]}"; do
    if [[ ! -f "$file" ]]; then
      fatal "$file is missing: the $key comparison needs ${targets[*]}."
    fi
    value="$(KEY="$key" awk '
      match($0, "\"" ENVIRON["KEY"] "\"[[:space:]]*:[[:space:]]*\"[^\"]*\"") {
        field = substr($0, RSTART, RLENGTH)
        sub(/^"[^"]*"[[:space:]]*:[[:space:]]*"/, "", field)
        sub(/"$/, "", field)
        print field
        exit
      }
    ' "$file")"
    if [[ -z "$value" ]]; then
      error "$file: no $key field."
      violations=$((violations + 1))
      continue
    fi
    files+=("$file")
    values+=("$value")
  done

  mismatches=0
  for i in "${!values[@]}"; do
    if [[ "${values[$i]}" != "${values[0]}" ]]; then
      error "${files[$i]}: $key is ${values[$i]}, ${files[0]} pins ${values[0]}."
      mismatches=$((mismatches + 1))
    fi
  done
  violations=$((violations + mismatches))
  if [[ "$mismatches" -eq 0 && "${#values[@]}" -eq "${#targets[@]}" ]]; then
    info "$key: ${values[0]} in ${targets[*]}."
  fi
}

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

# The single file embeds Postgres for Windows; its version is the postgres image's. Postgres stays on 17
# until a tested upgrade path exists for Linux and Windows.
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

compare_package_field packageManager "${PACKAGE_JSONS[@]}"
compare_package_field typescript "${TYPESCRIPT_PACKAGE_JSONS[@]}"
compare_package_field prettier "${PACKAGE_JSONS[@]}"

# Local actions (./path) come from the checked-out commit itself.
while IFS=$'\t' read -r loc ref; do
  error "$loc: action not pinned to a commit SHA with a # vX.Y.Z comment: $ref"
  violations=$((violations + 1))
done < <(
  for file in "${workflow_files[@]+"${workflow_files[@]}"}"; do
    awk -v file="$file" '
      match($0, /^[[:space:]]*(-[[:space:]]+)?uses:[[:space:]]*/) {
        ref = substr($0, RSTART + RLENGTH)
        gsub(/["'\'']/, "", ref)
        if (ref ~ /^\.\//) next
        if (ref !~ /^[^[:space:]@]+@[0-9a-f]{40}[[:space:]]+#[[:space:]]*v[0-9]+\.[0-9]+\.[0-9]+[[:space:]]*$/) {
          print file ":" FNR "\t" ref
        }
      }
    ' "$file"
  done
)

if [[ "$violations" -gt 0 ]]; then
  fatal "$violations version pin violation(s) found."
fi

info "Every third-party image, action, packageManager, typescript and prettier field carries one pinned version."
