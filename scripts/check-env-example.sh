#!/usr/bin/env bash
# check-env-example.sh — repo gate: every variable a compose file reads is in .env.example
#
# Usage:
#   make check-repo   # or: ./scripts/check-env-example.sh
#
# A key counts as present when .env.example sets it or names it commented out
# ("# KEY="). Full comment lines and "$$" escapes in the compose files are skipped.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

cd "$PROJECT_ROOT"

TEMPLATE=".env.example"

mapfile -t compose_files < <(git ls-files ':(glob)docker-compose*.yml')
[[ "${#compose_files[@]}" -gt 0 ]] || fatal "no docker-compose*.yml found."

# "<VAR><TAB><file>:<line>" for every ${VAR} or $VAR a compose file interpolates.
mapfile -t uses < <(
  for file in "${compose_files[@]}"; do
    awk -v file="$file" '
      /^[[:space:]]*#/ { next }
      {
        line = $0
        while (match(line, /(^|[^$])\$\{?[A-Za-z_][A-Za-z0-9_]*/)) {
          ref = substr(line, RSTART, RLENGTH)
          sub(/^[^$]*\$\{?/, "", ref)
          print ref "\t" file ":" FNR
          line = substr(line, RSTART + RLENGTH)
        }
      }
    ' "$file"
  done
)

violations=0
declare -A seen=()
for use in "${uses[@]+"${uses[@]}"}"; do
  var="${use%%$'\t'*}"
  loc="${use#*$'\t'}"
  [[ -n "${seen[$var]:-}" ]] && continue
  seen["$var"]=1

  # The shell or CI passes E2E_HTTP_PORT to the .env-less e2e stack; `make local-up` detects LAN_IP.
  case "$var" in E2E_HTTP_PORT | LAN_IP) continue ;; esac

  if ! grep -qE "^#?[[:space:]]*${var}=" "$TEMPLATE"; then
    error "$loc: \${$var} is missing from $TEMPLATE (add it, commented out if optional)."
    violations=$((violations + 1))
  fi
done

if [[ "$violations" -gt 0 ]]; then
  fatal "$violations compose variable(s) without an entry in $TEMPLATE."
fi

info "Every variable the compose files read is in $TEMPLATE."
