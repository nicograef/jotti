#!/usr/bin/env bash
# einzeldatei-assets.sh — fills windows/einzeldatei/assets/files/ for the jotti.exe build
#
# Usage:
#   make build-einzeldatei-windows VERSION=v1.2.3   # or: VERSION=v1.2.3 ./scripts/einzeldatei-assets.sh
#   ./scripts/einzeldatei-assets.sh pruefe-importe <dir>   # only the import check, on an unpacked postgres.zip
#
# Environment:
#   VERSION                  version baked into the app build, default dev
#   EINZELDATEI_CACHE_DIR    where the Postgres ZIP is cached, default ~/.cache/jotti
#
# What it does:
#   1. Downloads the EDB Postgres ZIP for Windows once and checks its SHA-256.
#   2. Fails when an allowlisted EXE or DLL imports a DLL that neither the archive, the Visual C++
#      runtime (jotti.exe installs it) nor Windows provides.
#   3. Packs the allowlisted binaries, DLLs and share/ files into files/postgres.zip.
#   4. Builds the app with VERSION into files/app/ and copies the migrations into files/migrations/.
#   5. Collects the licence texts of Postgres, the Go modules and the npm packages in files/lizenzen/.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"

# check-pins.sh holds this version against the postgres: image tag.
POSTGRES_WINDOWS_VERSION="17.12"
POSTGRES_WINDOWS_BUILD="1"
POSTGRES_WINDOWS_SHA256="a2cd8a774389347b70be7748ac4a37ef43cb6ee539c5fc3e85ae264b15e4a04c"

# Executables the single file runs, and the DLLs they and the two server libraries import.
# plpgsql and dict_snowball are the libraries initdb loads; everything else in lib\ is an extension.
# share/ drops the docs, the SQL of extensions without a DLL here and all messages
# but the German ones of the shipped programs. unzip -W: * stays in one directory, ** crosses.
POSTGRES_ALLOWLIST=(
  bin/postgres.exe bin/pg_ctl.exe bin/initdb.exe bin/pg_dump.exe bin/pg_restore.exe bin/psql.exe
  bin/icudt67.dll bin/icuin67.dll bin/icuuc67.dll
  bin/libcrypto-3-x64.dll bin/libssl-3-x64.dll bin/libpq.dll
  bin/libiconv-2.dll bin/libintl-9.dll
  bin/liblz4.dll bin/libzstd.dll bin/libxml2.dll bin/zlib1.dll
  lib/plpgsql.dll lib/dict_snowball.dll
  'share/*' 'share/timezone/**' 'share/timezonesets/*' 'share/tsearch_data/*'
  'share/extension/plpgsql*'
  'share/locale/de/LC_MESSAGES/initdb-*' 'share/locale/de/LC_MESSAGES/pg_ctl-*'
  'share/locale/de/LC_MESSAGES/pg_dump-*' 'share/locale/de/LC_MESSAGES/libpq5-*'
  'share/locale/de/LC_MESSAGES/postgres-*' 'share/locale/de/LC_MESSAGES/pg_restore-*'
  'share/locale/de/LC_MESSAGES/psql-*'
)

# The DLLs jotti.exe installs with Microsoft's package (windows/einzeldatei/internal/laufzeit).
RUNTIME_DLLS=(vcruntime140.dll vcruntime140_1.dll msvcp140.dll)
# The DLLs every supported Windows has in System32; api-ms-win-crt-* is its Universal CRT.
SYSTEM_DLLS=(
  'api-ms-win-crt-*' advapi32.dll bcrypt.dll crypt32.dll kernel32.dll secur32.dll
  shell32.dll user32.dll wldap32.dll ws2_32.dll
)
# CSS in the app's bundle that frontend/package.json lists under devDependencies.
BUNDLED_DEV_PACKAGES=(tw-animate-css shadcn)

# is_provided DLL DIR — 0 when the archive's bin/, the runtime or Windows provides DLL (lower case).
# Windows looks up the imports of lib/*.dll in the program's folder, so only bin/ counts.
is_provided() {
  local dll="$1" dir="$2" pattern
  [[ -z "$(find "$dir/bin" -iname "$dll" -print -quit)" ]] || return 0
  for pattern in "${RUNTIME_DLLS[@]}" "${SYSTEM_DLLS[@]}"; do
    # shellcheck disable=SC2053 # the right side is a glob
    [[ "$dll" != $pattern ]] || return 0
  done
  return 1
}

# check_imports DIR — fails naming every import of the EXEs and DLLs in DIR that nothing provides.
check_imports() {
  local dir="$1" file headers dll checked=0 missing=0
  [[ -d "$dir/bin" ]] || fatal "$dir/bin not found."
  while IFS= read -r -d '' file; do
    headers="$(objdump -p "$file")" || fatal "objdump cannot read $file."
    checked=$((checked + 1))
    while IFS= read -r dll; do
      is_provided "$dll" "$dir" && continue
      error "${file#"$dir"/} imports $dll, which neither the archive, the Visual C++ runtime nor Windows provides."
      missing=$((missing + 1))
    done < <(awk '/DLL Name:/ { print tolower($3) }' <<<"$headers")
  done < <(find "$dir" \( -iname '*.exe' -o -iname '*.dll' \) -print0)
  ((checked > 0)) || fatal "No EXE or DLL in $dir."
  ((missing == 0)) || fatal "$missing import(s) without a DLL."
  info "All imports of $checked EXEs and DLLs are provided."
}

# go_licences — prints the licence texts of Go and of every module jotti.exe links, including those of
# foreign code copied into a module: each linked package's folder is searched up to the module root.
go_licences() {
  local packages module version root dir file files
  printf '=== Go\n\n'
  cat "$(go env GOROOT)/LICENSE"
  cd "$PROJECT_ROOT/windows/einzeldatei"
  # shellcheck disable=SC2016 # $dir belongs to the Go template
  packages="$(GOWORK=off GOOS=windows GOARCH=amd64 go list -deps \
    -f '{{$dir := .Dir}}{{with .Module}}{{if not (or .Main .Replace)}}{{.Path}} {{.Version}} {{.Dir}} {{$dir}}{{end}}{{end}}' .)"
  files="$(while read -r module version root dir; do
    while :; do
      find "$dir" -maxdepth 1 -type f ! -name '*.go' \
        \( -iname 'licen[cs]e*' -o -iname 'copying*' -o -iname 'notice*' -o -iname 'patents*' \) \
        -printf "$module $version $root %p\n"
      [[ "$dir" != "$root" ]] || break
      dir="${dir%/*}"
    done
  done <<<"$packages" | sort -u)"
  while read -r module version root _; do
    grep -qF "$module $version $root $root/" <<<"$files" || fatal "No licence text in $root."
  done < <(sort -u <<<"$packages")
  while read -r module version root file; do
    printf '\n\n=== %s %s: %s\n\n' "$module" "$version" "${file#"$root"/}"
    # Apache-2.0 section 4(b): a changed module says so.
    if [[ "$module" == github.com/caddyserver/caddy/v2 && "$file" == "$root/LICENSE" ]]; then
      printf 'Changed for jotti.exe: the file service_windows.go is left out (scripts/einzeldatei-build.sh).\n\n'
    fi
    cat "$file"
  done <<<"$files"
}

# npm_licences — prints name, licence and licence texts of every npm package the app may bundle.
# A few packages ship no text; their entry names the licence and the author.
npm_licences() {
  local all prod
  cd "$PROJECT_ROOT/frontend"
  all="$(pnpm licenses list --json)"
  prod="$(pnpm licenses list --prod --json)"
  # shellcheck disable=SC2016 # the template literals belong to JavaScript
  node -e '
    const fs = require("node:fs")
    const [all, prod] = fs.readFileSync(0, "utf8").trim().split("\n\0\n").map((s) => Object.values(JSON.parse(s)).flat())
    const extra = process.argv.slice(1).map((name) => {
      const pkg = all.find((p) => p.name === name)
      if (!pkg) throw new Error(`${name} is not installed`)
      return pkg
    })
    for (const pkg of [...prod, ...extra].sort((a, b) => a.name.localeCompare(b.name, "en"))) {
      for (const dir of pkg.paths) {
        console.log(`=== ${pkg.name} (${pkg.license}${pkg.author ? `, ${pkg.author}` : ""})\n`)
        for (const file of fs.readdirSync(dir).filter((f) => /^(licen[cs]e|copying|notice)/i.test(f)).sort()) {
          console.log(`--- ${file}\n\n${fs.readFileSync(`${dir}/${file}`, "utf8")}\n`)
        }
      }
    }' "${BUNDLED_DEV_PACKAGES[@]}" < <(printf '%s\n\0\n%s\n' "$all" "$prod")
}

if [[ "${1:-}" == pruefe-importe ]]; then
  [[ $# -eq 2 ]] || fatal "Usage: $0 pruefe-importe <dir>"
  check_imports "$2"
  exit 0
fi
[[ $# -eq 0 ]] || fatal "Usage: $0 [pruefe-importe <dir>]"

VERSION="${VERSION:-dev}"
CACHE_DIR="${EINZELDATEI_CACHE_DIR:-$HOME/.cache/jotti}"
FILES_DIR="$PROJECT_ROOT/windows/einzeldatei/assets/files"
ZIP_NAME="postgresql-${POSTGRES_WINDOWS_VERSION}-${POSTGRES_WINDOWS_BUILD}-windows-x64-binaries.zip"
ZIP_URL="https://get.enterprisedb.com/postgresql/${ZIP_NAME}"

for tool in curl sha256sum unzip zip objdump go node pnpm; do
  command -v "$tool" >/dev/null 2>&1 || fatal "Missing tool: $tool"
done

mkdir -p "$CACHE_DIR"
zip_path="$CACHE_DIR/$ZIP_NAME"
if ! echo "$POSTGRES_WINDOWS_SHA256  $zip_path" | sha256sum -c --status - 2>/dev/null; then
  info "Downloading $ZIP_URL ..."
  curl -fsSL --retry 5 --retry-delay 5 --retry-all-errors -o "$zip_path.part" "$ZIP_URL"
  echo "$POSTGRES_WINDOWS_SHA256  $zip_path.part" | sha256sum -c --quiet - \
    || fatal "SHA-256 of $ZIP_NAME does not match the pin."
  mv "$zip_path.part" "$zip_path"
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

info "Packing the Postgres allowlist ..."
unzip -q -W "$zip_path" "${POSTGRES_ALLOWLIST[@]/#/pgsql/}" \
  pgsql/server_license.txt pgsql/commandlinetools_3rd_party_licenses.txt -d "$work"
check_imports "$work/pgsql"
find "$FILES_DIR" -mindepth 1 ! -name .gitkeep -delete
(cd "$work/pgsql" && zip -qr -9 "$FILES_DIR/postgres.zip" bin lib share)

info "Building the app ($VERSION) ..."
(cd "$PROJECT_ROOT/frontend" && pnpm install --frozen-lockfile --prefer-offline && VERSION="$VERSION" pnpm build)
cp -r "$PROJECT_ROOT/frontend/dist" "$FILES_DIR/app"

mkdir -p "$FILES_DIR/migrations"
cp "$PROJECT_ROOT"/database/migrations/*.up.sql "$FILES_DIR/migrations/"

info "Collecting the licence texts ..."
mkdir -p "$FILES_DIR/lizenzen"
cp "$work/pgsql/server_license.txt" "$FILES_DIR/lizenzen/postgresql.txt"
cp "$work/pgsql/commandlinetools_3rd_party_licenses.txt" "$FILES_DIR/lizenzen/postgresql-bibliotheken.txt"
# libintl and libiconv are LGPL v3, which also asks for the text of the GPL v3 it refers to.
cp "$PROJECT_ROOT/windows/einzeldatei/lizenzen/GPL-3.0.txt" "$FILES_DIR/lizenzen/"
(go_licences) >"$FILES_DIR/lizenzen/go-module.txt"
(npm_licences) >"$FILES_DIR/lizenzen/npm-pakete.txt"

info "Assets ready in $FILES_DIR."
