#!/usr/bin/env bash
# windows-vm.sh — jotti.exe on a fresh Windows 11 in a local VM
#
# Usage:
#   make windows-vm-test EXE=windows/einzeldatei/jotti.exe
#   make windows-vm-test EXE=windows/einzeldatei/jotti.exe UMZUG=v0.20.0
#
# What it does:
#   1. Installs the German evaluation of Windows 11 Enterprise once in the dockurr/windows container
#      and keeps the disk in ~/.cache/jotti/windows-vm/basis. It needs KVM and is rebuilt after 80
#      days, because the evaluation ends after 90. The first run therefore takes far longer.
#   2. Starts a copy-on-write layer of that disk, so every run sees a Windows jotti never ran on:
#      UAC on, no Visual C++ runtime.
#   3. Starts jotti.exe from the downloads folder of the signed-in user as a double-click does,
#      confirms SmartScreen, UAC and Microsoft's licence over QEMU's keyboard.
#   4. Requires that the firewall refuses a caller outside the local subnet. A MASQUERADE rule in the
#      container then makes this computer a neighbour of the VM, and e2e/einzeldatei runs against it.
#   5. Lets Windows sleep and wake, signs the user out, shuts Windows down and starts it again.
#   6. Lists what Smart App Control logged (events 3076 and 3077).
# With UMZUG, steps 3 to 6 give way to the move from that version: Docker Desktop (installed once, a
# layer of its own over the Windows disk) and the ZIP of the version run a sale and close the Kasse.
# jotti.exe then takes the data over, once with the stack running and once after jotti-stop.cmd.
# Screenshots land in dist/windows-vm/. None is taken while a one-time code is on the screen.
#
# The EXIT trap removes the container and the layer. Every port listens on 127.0.0.1.
# shellcheck disable=SC2016 # single-quoted PowerShell
set -euo pipefail
shopt -s inherit_errexit

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
cd "$PROJECT_ROOT"

# Version 6.06.
WINDOWS_IMAGE="dockurr/windows@sha256:16fd7c39a3e48bb946d29c59dc6015942e5b900a1fa5d7e5552053bfc48ee2ea"
CONTAINER="jotti-windows-vm-test"
CACHE_DIR="$HOME/.cache/jotti/windows-vm"
BASE="$CACHE_DIR/basis"
BASE_MAX_AGE_DAYS=80
SHOTS="$PROJECT_ROOT/dist/windows-vm"
SSH_PORT=2422
HTTPS_PORT=18444
VM_USER="verein"

usage() {
  fatal "Usage: $0 <jotti.exe> [vX.Y.Z]"
}

cleanup() {
  local status=$?
  # A one-time code on the screen must not reach the screenshot.
  if ((status != 0)) && [[ -z "${CODE_ON_SCREEN:-}" && -n "$(docker ps -q --filter "name=^$CONTAINER$")" ]]; then
    shot fehler || true
  fi
  if ((status != 0)) && [[ -n "$(docker ps -q --filter "name=^$CONTAINER$")" ]]; then
    smart_app_control || true
    restarts || true
    save_logs || true
  fi
  docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
  [[ -z "${WORK:-}" ]] || rm -rf "$WORK"
  ((status == 0)) || error "windows-vm: failed"
}

# restarts — who shut Windows down or held it up, when it started, every crash, every update, and what
# jotti logged about its own end.
restarts() {
  in_vm <<'PS'
Get-WinEvent -FilterHashtable @{ LogName = 'System'; Id = 19, 41, 43, 109, 1001, 1074, 6005, 6006, 6008, 7043, 10149 } -MaxEvents 30 |
  ForEach-Object { "$($_.TimeCreated.ToString('s')) $($_.ProviderName) $($_.Id) $(($_.Message -replace '\s+', ' '))" }
Get-ChildItem "$env:ProgramData\jotti\logs" -Filter *.log -ErrorAction SilentlyContinue | ForEach-Object {
  $name = $_.Name
  Get-Content $_.FullName | Select-String 'jotti wird beendet', 'jotti ist beendet', 'shutdown request', 'shut down' | Select-Object -Last 8 |
    ForEach-Object { "${name}: $_" }
}
PS
}

# save_logs — copies jotti's logs and the System event log out of the VM, without one-time codes.
save_logs() {
  mkdir -p "$SHOTS"
  in_vm >"$SHOTS/protokolle.zip.b64" <<'PS'
$dir = "$env:TEMP\protokolle"
Remove-Item $dir, "$dir.zip" -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory $dir | Out-Null
wevtutil.exe epl System "$dir\System.evtx"
foreach ($file in (Get-ChildItem "$env:ProgramData\jotti\logs" -File -ErrorAction SilentlyContinue)) {
  # The service keeps its log open for writing.
  $reader = [IO.StreamReader]::new([IO.File]::Open($file.FullName, 'Open', 'Read', 'ReadWrite, Delete'))
  $text = $reader.ReadToEnd()
  $reader.Dispose()
  [IO.File]::WriteAllText("$dir\$($file.Name)", ($text -replace '(?i)(code|password|passwort)("?\s*[=:]\s*"?)[^\s"&]+', '$1$2***'))
}
Compress-Archive "$dir\*" "$dir.zip"
[Convert]::ToBase64String([IO.File]::ReadAllBytes("$dir.zip"))
PS
  base64 -d "$SHOTS/protokolle.zip.b64" >"$SHOTS/protokolle.zip"
  rm "$SHOTS/protokolle.zip.b64"
  info "Logs dist/windows-vm/protokolle.zip"
}

# boot DIR — starts the VM on the disk in DIR.
boot() {
  # Without disable_s3=0 the firmware offers no sleep. With the Hyper-V enlightenments (HV) Windows crashes
  # when it wakes.
  # Docker Desktop needs nested virtualization, which dockurr switches off for Windows by default.
  docker run -d --name "$CONTAINER" -e "VMX=${NESTED:-N}" -e HV=N --device /dev/kvm --device /dev/net/tun --cap-add NET_ADMIN \
    --stop-timeout 120 -e VERSION=11e -e LANGUAGE=German -e REGION=de-DE -e KEYBOARD=de-DE \
    -e RAM_SIZE=7G -e CPU_CORES=4 -e DISK_SIZE=64G -e DISK_FMT=qcow2 -e "USERNAME=$VM_USER" -e PASSWORD \
    -e "ARGUMENTS=-global ICH9-LPC.disable_s3=0" \
    -p "127.0.0.1:$SSH_PORT:22" -p "127.0.0.1:$HTTPS_PORT:443" \
    -v "$1:/storage" -v "$CACHE_DIR:/cache:ro" -v "$CACHE_DIR/oem:/oem:ro" "$WINDOWS_IMAGE" >/dev/null
}

# in_vm — runs the PowerShell script on stdin in the VM and fails when it throws. The script travels
# over stdin, so nothing in it shows up in a process list.
in_vm() {
  local loader
  loader="$(iconv -t UTF-16LE <<'PS' | base64 -w0
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$text = [IO.StreamReader]::new([Console]::OpenStandardInput(), [Text.Encoding]::UTF8).ReadToEnd()
try { & ([scriptblock]::Create($text)); exit 0 } catch { [Console]::Error.WriteLine($_.Exception.Message); exit 1 }
PS
  )"
  ssh -F /dev/null -i "$CACHE_DIR/key/id" -p "$SSH_PORT" -o UserKnownHostsFile="$CACHE_DIR/key/known_hosts" \
    -o StrictHostKeyChecking=accept-new -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=10 -o LogLevel=ERROR \
    -o ServerAliveInterval=10 -o ServerAliveCountMax=3 \
    "$VM_USER@127.0.0.1" "powershell -NoProfile -ExecutionPolicy Bypass -EncodedCommand $loader" | tr -d '\r'
}

# wait_vm SECONDS WHAT — repeats the PowerShell condition on stdin until it holds.
wait_vm() {
  local condition deadline=$((SECONDS + $1))
  condition="$(cat)"
  until in_vm <<<"if (-not ($condition)) { throw 'not yet' }" >/dev/null 2>&1; do
    ((SECONDS < deadline)) || fatal "Not within ${1}s: $2"
    sleep 2
  done
}

wait_desktop() {
  wait_vm "$1" "the desktop of $VM_USER" <<<'Get-Process explorer -ErrorAction SilentlyContinue'
}

# monitor COMMAND... — QEMU's monitor inside the container.
monitor() {
  printf '%s\n' "$@" | docker exec -i "$CONTAINER" nc -q 1 -w 1 -U /run/shm/monitor.sock >/dev/null
}

# keys KEY... — types QEMU key names, each after a short pause.
keys() {
  local key
  for key in "$@"; do
    monitor "sendkey $key"
    sleep 0.4
  done
}

shot() {
  mkdir -p "$SHOTS"
  monitor "screendump /tmp/shot.png -f png"
  docker cp -q "$CONTAINER:/tmp/shot.png" "$SHOTS/$1.png"
  info "Screenshot dist/windows-vm/$1.png"
}

# power_off — shuts Windows down as the start menu does and waits for the end of the VM.
power_off() {
  local answer
  # The connection may end before the answer does, so only an answer of shutdown.exe counts as a refusal.
  answer="$(in_vm <<<'shutdown.exe /s /t 0; "exit $LASTEXITCODE"' || true)"
  [[ -z "$answer" || "$answer" == "exit 0" ]] || fatal "Windows refuses the shutdown: $answer"
  [[ "$(timeout 300 docker wait "$CONTAINER")" == 0 ]] || fatal "Windows did not shut down within 300s."
}

write_setup() {
  mkdir -p "$CACHE_DIR/oem" "$CACHE_DIR/key"
  rm -f "$CACHE_DIR/key/"*
  ssh-keygen -q -t ed25519 -N '' -C "$CONTAINER" -f "$CACHE_DIR/key/id"
  cp "$CACHE_DIR/key/id.pub" "$CACHE_DIR/oem/"
  cat >"$CACHE_DIR/oem/install.bat" <<'BAT'
@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File C:\OEM\setup.ps1 > C:\OEM\setup.log 2>&1
BAT
  cat >"$CACHE_DIR/oem/setup.ps1" <<'PS'
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0
New-Item -ItemType Directory -Force C:\ProgramData\ssh | Out-Null
Copy-Item C:\OEM\id.pub C:\ProgramData\ssh\administrators_authorized_keys
icacls C:\ProgramData\ssh\administrators_authorized_keys /inheritance:r /grant 'SYSTEM:F' /grant '*S-1-5-32-544:F'
Set-Service sshd -StartupType Automatic
New-NetFirewallRule -Name jotti-vm-ssh -DisplayName 'jotti VM SSH' -Direction Inbound -Protocol TCP -LocalPort 22 -Action Allow -Profile Any
Start-Service sshd
PS
}

# ensure_base — installs Windows into $BASE unless a young enough disk of this image is there.
ensure_base() {
  if [[ "$(cat "$BASE/fertig" 2>/dev/null)" == "$WINDOWS_IMAGE" ]] \
    && [[ -n "$(find "$BASE/fertig" -mtime "-$BASE_MAX_AGE_DAYS")" ]]; then
    return 0
  fi
  info "Installing Windows 11 for later runs too; this takes about 30 minutes ..."
  rm -rf "$BASE"
  mkdir -p "$BASE"
  write_setup
  PASSWORD="$(openssl rand -hex 16)"
  export PASSWORD
  boot "$BASE"
  wait_vm 5400 "SSH in the new Windows" <<<'$true'
  finish_base
}

# finish_base — dockurr switches UAC off; a club's computer has it on. No run may register at
# auth.jotti.rocks or spend Let's Encrypt limits: the Docker stack and a CI build read the variable, a
# release build meets the entry in hosts.
finish_base() {
  in_vm <<'PS'
Set-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System' -Name EnableLUA -Value 1
Add-Content "$env:SystemRoot\System32\drivers\etc\hosts" "`r`n127.0.0.1 auth.jotti.rocks"
[Environment]::SetEnvironmentVariable('ACMEDNS_BASE_URL', 'http://127.0.0.1:9', 'Machine')
PS
  wait_desktop 600
  power_off
  docker rm "$CONTAINER" >/dev/null
  rm -f "$BASE"/*.iso
  printf '%s\n' "$WINDOWS_IMAGE" >"$BASE/fertig"
}

# start_layer PARENT DIR — boots a new copy-on-write layer in DIR over the disk in PARENT, a folder of
# $CACHE_DIR; the VM never writes to PARENT.
start_layer() {
  local file
  mkdir -p "$2"
  for file in "$1"/windows.*; do cp "$file" "$2/"; done
  docker run --rm --network none --entrypoint qemu-img -v "$2:/storage" -v "$CACHE_DIR:/cache:ro" "$WINDOWS_IMAGE" \
    create -q -f qcow2 -F qcow2 -b "/cache/${1##*/}/data.qcow2" /storage/data.qcow2
  info "Starting Windows 11 (4 cores, 7 GB) ..."
  boot "$2"
  wait_desktop 600
}

# new_work sets WORK to a folder for the layer of this run.
new_work() {
  [[ -z "${WORK:-}" ]] || rm -rf "$WORK"
  WORK="$(mktemp -d "$CACHE_DIR/lauf.XXXXXX")"
}

require_club_pc() {
  in_vm <<'PS' || fatal "This Windows is no fresh club computer."
if (Get-Service jotti -ErrorAction SilentlyContinue) { throw 'The service jotti exists.' }
if (Test-Path "$env:ProgramData\jotti") { throw 'The data folder exists.' }
foreach ($dll in 'vcruntime140.dll', 'vcruntime140_1.dll', 'msvcp140.dll') {
  if (Test-Path "$env:SystemRoot\System32\$dll") { throw "$dll is installed." }
}
if ((Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System').EnableLUA -ne 1) { throw 'UAC is off.' }
PS
}

# copy_exe — puts jotti.exe into the downloads folder, marked as a browser marks a download.
copy_exe() {
  scp -F /dev/null -q -i "$CACHE_DIR/key/id" -P "$SSH_PORT" -o UserKnownHostsFile="$CACHE_DIR/key/known_hosts" \
    -o StrictHostKeyChecking=yes -o IdentitiesOnly=yes -o BatchMode=yes "$EXE" "$VM_USER@127.0.0.1:Downloads/jotti.exe"
  in_vm <<'PS'
Set-Content -LiteralPath "$HOME\Downloads\jotti.exe" -Stream Zone.Identifier -Value "[ZoneTransfer]`r`nZoneId=3`r`nHostUrl=https://github.com/nicograef/jotti/releases"
# SSH has no desktop. The task runs in the user's session, where Explorer opens the file.
$action = New-ScheduledTaskAction -Execute explorer.exe -Argument "`"$HOME\Downloads\jotti.exe`""
$user = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName jotti-doppelklick -Action $action -Principal $user -Force | Out-Null
PS
}

# double_click [SHOT] — opens jotti.exe and confirms UAC; with SHOT it confirms SmartScreen before and
# takes a screenshot of both.
double_click() {
  in_vm <<<'Start-ScheduledTask -TaskName jotti-doppelklick'
  if [[ -n "${1:-}" ]]; then
    wait_vm 60 "SmartScreen" <<<'Get-Process smartscreen -ErrorAction SilentlyContinue'
    sleep 6
    shot "$1-smartscreen"
    keys tab ret
    sleep 2
    shot "$1-smartscreen-details"
    keys tab tab ret # first the text, then the button
  fi
  wait_vm 60 "the UAC prompt" <<<'Get-Process consent -ErrorAction SilentlyContinue'
  sleep 3
  [[ -z "${1:-}" ]] || shot "$1-uac"
  keys alt-j
  wait_vm 60 "jotti.exe after the UAC prompt" <<<'Get-Process jotti -ErrorAction SilentlyContinue | Where-Object SessionId -ne 0'
}

wait_healthy() {
  wait_vm "$1" "jotti serves in the VM" <<<'(curl.exe -ks -o NUL -w "%{http_code}" --max-time 5 https://127.0.0.1/api/health) -eq "200"'
}

reaches_vm() {
  curl -kfsS -o /dev/null --max-time 10 "https://127.0.0.1:$HTTPS_PORT/api/health" 2>/dev/null
}

# wait_reachable WHAT — right after the start a published port can still be closed to the network.
wait_reachable() {
  local deadline=$((SECONDS + 60))
  until reaches_vm; do
    ((SECONDS < deadline)) || fatal "$1 does not answer from outside."
    sleep 2
  done
}

require_healthy() {
  wait_healthy 60
  wait_reachable "$1: jotti"
  info "$1: jotti answers."
}

# admit_laptop — the rule makes this computer a neighbour of the VM, as a phone in the club's network is.
admit_laptop() {
  docker exec "$CONTAINER" iptables -t nat -A POSTROUTING -o docker -p tcp --dport 443 -j MASQUERADE
}

# require_refusal — without that rule this computer calls from outside the VM's subnet.
require_refusal() {
  ! reaches_vm || fatal "The firewall lets a caller outside the local subnet in."
}

# api PATH — POSTs the JSON on stdin with $TOKEN, requires 200 and prints the answer. Neither the
# body nor the token shows up in a process list.
api() {
  local answer status
  answer="$(curl -ksS --max-time 30 -w '\n%{http_code}' -H 'Content-Type: application/json' \
    -K <(printf 'header = "Authorization: Bearer %s"\n' "${TOKEN:-}") --data-binary @- "https://127.0.0.1:$HTTPS_PORT/api/$1")"
  status="${answer##*$'\n'}"
  [[ "$status" == 200 ]] || fatal "$1 answers $status $(jq -r '.code // empty' <<<"${answer%$'\n'*}" 2>/dev/null)."
  printf '%s\n' "${answer%$'\n'*}"
}

login() {
  TOKEN="$(printf '{"username":"admin","password":"%s"}' "$ADMIN_PASSWORD" | api auth/login | jq -er .token)"
}

# till_state prints what must survive the move: serial number, closed days, the report of the
# first one, master data, TSE configuration, the addresses of the status page and the CA the phones know.
till_state() {
  api admin/get-kassenidentitaet <<<'{}' | jq -ec '.seriennummer'
  api admin/get-abgeschlossene-kassensitzungen <<<'{}' | jq -ecS '[.. | objects | select(has("zNr")) | {zNr, bezeichnung}] | select(length > 0)'
  # The container answers in UTC and Windows in its own zone, so times count from the minute on.
  api admin/get-abrechnung <<<'{"kassensitzungNr":1}' \
    | jq -ecS '.metadaten |= map_values(if type == "string" then sub("^.*T[0-9]{2}:"; "") | sub("(Z|[+-][0-9:]+)$"; "") else . end)'
  api admin/get-betreiber <<<'{}' | jq -ecS '.. | objects | select(has("vereinsname")) | {vereinsname, plz}'
  api admin/get-tse-konfiguration <<<'{}' | jq -ecS .
  in_vm <<'PS'
$addresses = [regex]::Matches((Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8484/).Content, 'https://[a-z0-9.-]+') | ForEach-Object Value | Sort-Object -Unique
if (-not $addresses) { throw 'The status page shows no address.' }
$addresses
PS
  openssl s_client -connect "127.0.0.1:$HTTPS_PORT" -noservername -showcerts </dev/null 2>/dev/null \
    | awk '/BEGIN CERT/ { pem = "" } { pem = pem $0 "\n" } /END CERT/ { last = pem } END { printf "%s", last }' \
    | openssl x509 -noout -subject -fingerprint -sha256
}

# in_docker — runs the PowerShell script on stdin in the VM with $docker as Docker's command line.
in_docker() {
  in_vm <<<'$docker = "$env:ProgramFiles\Docker\Docker\resources\bin\docker.exe"'$'\n'"$(cat)"
}

# old_containers lists the containers of the Docker installation with their state.
old_containers() {
  in_docker <<'PS'
$list = & $docker ps -a --filter label=com.docker.compose.project=jotti-local --format '{{.ID}} {{.Names}} {{.State}}'
if ($LASTEXITCODE -ne 0) { throw 'docker lists no containers.' }
$list | Sort-Object
PS
}

# old_volumes prints a checksum over the content of each volume of the Docker installation.
old_volumes() {
  in_docker <<'PS'
$image = @(& $docker image ls --filter reference=postgres -q)[0]
$volumes = & $docker volume ls -q --filter name=jotti-local_
if ($LASTEXITCODE -ne 0 -or -not $image) { throw 'docker lists no volumes or no image of Postgres.' }
foreach ($volume in 'jotti-local_postgres-data', 'jotti-local_caddy-data', 'jotti-local_proxy-state') {
  if ($volumes -notcontains $volume) { throw "The volume $volume is missing." }
}
foreach ($volume in ($volumes | Sort-Object)) {
  $sum = & $docker run --rm --network none --tmpfs /var/lib/postgresql/data -v "${volume}:/v:ro" --entrypoint bash $image -o pipefail -c 'cd /v && find . -type f -exec sha256sum {} + | sort | sha256sum'
  if ($LASTEXITCODE -ne 0) { throw "$volume is not readable." }
  "$volume $sum"
}
PS
}

# start_docker — starts Docker Desktop in the user's session and waits for its engine.
start_docker() {
  in_vm <<'PS'
$action = New-ScheduledTaskAction -Execute "$env:ProgramFiles\Docker\Docker\Docker Desktop.exe"
$user = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName docker-desktop -Action $action -Principal $user -Force | Out-Null
Start-ScheduledTask -TaskName docker-desktop
PS
  wait_vm 600 "the Docker engine" <<<'(& "$env:ProgramFiles\Docker\Docker\resources\bin\docker.exe" info -f "{{.OSType}}" 2>$null) -eq "linux"'
  # Its window would take the keyboard from jotti.exe. A user closes it; the engine keeps running. The
  # task keeps watching, because the window may come late. Windows Terminal would show the task itself.
  in_vm <<'PS'
$closed = "$HOME\docker-fenster.txt"
Remove-Item $closed -ErrorAction SilentlyContinue
$cmd = "while (`$true) { `$w = Get-Process 'Docker Desktop' -ErrorAction SilentlyContinue | Where-Object MainWindowHandle -ne 0; if (`$w) { Start-Sleep 5; `$w.CloseMainWindow(); Set-Content '$closed' closed }; Start-Sleep 1 }"
$action = New-ScheduledTaskAction -Execute conhost.exe -Argument "--headless powershell.exe -NoProfile -Command `"$cmd`""
$user = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Limited
Stop-ScheduledTask -TaskName docker-fenster -ErrorAction SilentlyContinue
Register-ScheduledTask -TaskName docker-fenster -Action $action -Principal $user -Force | Out-Null
Start-ScheduledTask -TaskName docker-fenster
foreach ($i in 1..60) { if (Test-Path $closed) { break }; Start-Sleep 1 }
if (-not (Test-Path $closed)) { 'Docker Desktop showed no window within 60s.' }
PS
}

# ensure_docker_layer — Docker Desktop over $BASE, kept for later runs.
ensure_docker_layer() {
  DOCKER="$CACHE_DIR/docker"
  [[ ! -e "$DOCKER/fertig" || "$DOCKER/fertig" -ot "$BASE/fertig" ]] || return 0
  info "Installing Docker Desktop for later runs too ..."
  rm -rf "$DOCKER"
  start_layer "$BASE" "$DOCKER"
  in_vm <<'PS'
foreach ($feature in 'VirtualMachinePlatform', 'Microsoft-Windows-Subsystem-Linux') {
  Enable-WindowsOptionalFeature -Online -FeatureName $feature -All -NoRestart 3>$null | Out-Null
}
PS
  restart_windows
  # The installation under test asks Let's Encrypt's staging CA, if any.
  in_vm <<'PS'
[Environment]::SetEnvironmentVariable('PROXY_LE_STAGING', '1', 'Machine')
function Assert-Signer($path, $name) {
  $signature = Get-AuthenticodeSignature $path
  if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notlike "CN=$name, O=$name, *") {
    throw "$path is not signed by ${name}: $($signature.Status) $($signature.SignerCertificate.Subject)"
  }
}
# Over SSH the wsl.exe of Windows installs nothing, so WSL comes as Microsoft's package.
$url = ((curl.exe -fsSL --retry 3 https://api.github.com/repos/microsoft/WSL/releases/latest | Out-String | ConvertFrom-Json).assets |
  Where-Object name -like 'wsl.*.x64.msi').browser_download_url
$msi = "$env:TEMP\wsl.msi"
curl.exe -fsSL --retry 3 -o $msi $url
Assert-Signer $msi 'Microsoft Corporation'
$p = Start-Process msiexec.exe -ArgumentList '/i', $msi, '/quiet', '/norestart' -Wait -PassThru
if ($p.ExitCode -notin 0, 3010) { throw "The WSL package ends with $($p.ExitCode)." }
Remove-Item $msi
$setup = "$env:TEMP\DockerDesktop.exe"
curl.exe -fsSL --retry 3 -o $setup https://desktop.docker.com/win/main/amd64/Docker%20Desktop%20Installer.exe
Assert-Signer $setup 'Docker Inc'
$p = Start-Process $setup -ArgumentList 'install', '--quiet', '--accept-license', '--backend=wsl-2' -Wait -PassThru
if ($p.ExitCode -ne 0) { throw "The Docker Desktop installer ends with $($p.ExitCode)." }
Remove-Item $setup
PS
  restart_windows
  start_docker
  power_off
  docker rm "$CONTAINER" >/dev/null
  touch "$DOCKER/fertig"
}

restart_windows() {
  power_off
  docker start "$CONTAINER" >/dev/null
  wait_desktop 600
}

# set_admin_password CODE — sets ADMIN_PASSWORD.
set_admin_password() {
  ADMIN_PASSWORD="$(openssl rand -hex 12)"
  TOKEN=''
  printf '{"username":"admin","password":"%s","onetimePassword":"%s"}' "$ADMIN_PASSWORD" "$1" | api auth/set-password >/dev/null
}

# run_a_day — books a sale and closes the Kasse of $UMZUG.
run_a_day() {
  local nr produkt variante soll abschluss
  login
  api admin/update-betreiber <<<'{"vereinsname":"Umzugsverein","strasse":"Testweg 1","plz":"79098","ort":"Freiburg"}' >/dev/null
  nr="$(api admin/kassensitzung-eroeffnen <<<'{"bezeichnung":"Vor dem Umzug","betragCents":10000}' | jq -er .zNr)"
  produkt="$(api admin/create-produkt <<<'{"name":"Bratwurst","kategorie":"essen","steuersatz":"regel"}' | jq -er .id)"
  variante="$(api admin/create-variante <<<"{\"produktId\":$produkt,\"name\":\"Normal\",\"preisCents\":350}" | jq -er .id)"
  api admin/activate-variante <<<"{\"id\":$variante}" >/dev/null # v0.19.1 creates it inactive
  api service/direktverkauf-taetigen <<<"{\"verkaufId\":\"$(cat /proc/sys/kernel/random/uuid)\",\"positionen\":[{\"produktId\":$produkt,\"varianteId\":$variante,\"menge\":2}],\"kommentar\":\"\"}" >/dev/null
  soll="$(api admin/get-kassenbestand <<<"{\"kassensitzungNr\":$nr}" | jq -er .sollBestandCents)"
  # v0.19.1 rejects the field that later versions require.
  abschluss="{\"istBestandCents\":$soll}"
  is_older "$UMZUG" v0.20.0 || abschluss="{\"istBestandCents\":$soll,\"sollBestandCents\":$soll}"
  api admin/kasse-abschliessen <<<"$abschluss" >/dev/null
}

# run_club — starts the ZIP of $UMZUG and runs a day with it; sets BEFORE.
run_club() {
  local code sha256
  # GitHub publishes the checksum of every release file.
  sha256="$(curl -fsSL --retry 3 "https://api.github.com/repos/nicograef/jotti/releases/tags/$UMZUG" \
    | jq -er --arg name "jotti-windows-$UMZUG.zip" '.assets[] | select(.name == $name) | .digest | ltrimstr("sha256:")')"
  # On the first start Windows asks whether both may listen; the club has answered "Zulassen".
  in_vm <<PS
foreach (\$exe in "\$env:ProgramFiles\\Docker\\Docker\\resources\\com.docker.backend.exe", "\$HOME\\Downloads\\jotti-windows-$UMZUG\\jotti-start.exe") {
  New-NetFirewallRule -DisplayName 'vom Verein zugelassen' -Direction Inbound -Action Allow -Program \$exe | Out-Null
}
PS
  start_docker
  in_vm <<PS
\$zip = "\$HOME\\Downloads\\jotti.zip"
curl.exe -fsSL --retry 3 -o \$zip https://github.com/nicograef/jotti/releases/download/$UMZUG/jotti-windows-$UMZUG.zip
if ((Get-FileHash \$zip).Hash -ne '$sha256') { throw 'The ZIP has another checksum than the release.' }
Expand-Archive \$zip "\$HOME\\Downloads"
\$action = New-ScheduledTaskAction -Execute explorer.exe -Argument "\`"\$HOME\\Downloads\\jotti-windows-$UMZUG\\jotti-start.exe\`""
\$user = New-ScheduledTaskPrincipal -UserId \$env:USERNAME -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName jotti-start -Action \$action -Principal \$user -Force | Out-Null
Start-ScheduledTask -TaskName jotti-start
PS
  wait_vm 60 "the UAC prompt of jotti-start.exe" <<<'Get-Process consent -ErrorAction SilentlyContinue'
  sleep 3
  keys alt-j
  CODE_ON_SCREEN=1 # the console of jotti-start.exe prints it
  wait_healthy 900
  admit_laptop
  wait_reachable "$UMZUG"

  code="$(in_vm <<'PS'
$log = & "$env:ProgramFiles\Docker\Docker\resources\bin\docker.exe" logs jotti-backend-local 2>&1 | Out-String
if ($log -notmatch 'ADMIN-EINMALPASSWORT benutzer=admin code=(\d{6})') { throw 'The backend logs no one-time code.' }
$Matches[1]
PS
  )"
  set_admin_password "$code"
  in_vm <<<'Get-Process jotti-start, msedge -ErrorAction SilentlyContinue | Stop-Process -Force'
  CODE_ON_SCREEN=
  run_a_day
  # The API would check the made-up credentials with fiskaly, which the VM must not reach.
  in_docker <<'PS'
Add-Content "$env:SystemRoot\System32\drivers\etc\hosts" '127.0.0.1 kassensichv-middleware.fiskaly.com'
"UPDATE tse_konfiguration SET api_key = 'umzug', api_secret = 'nur-fuer-den-test', tss_id = '11111111-1111-4111-8111-111111111111', client_id = '22222222-2222-4222-8222-222222222222'" |
  & $docker exec -i jotti-postgres-local psql -q -v ON_ERROR_STOP=1 -U admin -d jotti
if ($LASTEXITCODE -ne 0) { throw 'tse_konfiguration is not written.' }
PS
  # Made-up credentials of a trusted address; the VM cannot reach the registration.
  in_docker <<'PS'
'{"username":"umzug","password":"nur-fuer-den-test","subdomain":"umzug-test"}' | & $docker exec -i jotti-reverse-proxy-local sh -c 'cat >/state/install.json'
if ($LASTEXITCODE -ne 0) { throw 'install.json is not written.' }
& $docker restart jotti-reverse-proxy-local | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'The proxy did not restart.' }
PS
  wait_healthy 120
  BEFORE="$(till_state)"
  info "$UMZUG booked a sale and closed the Kasse."
}

# take_over NAME — jotti.exe takes the data of the running or stopped Docker installation over.
take_over() {
  copy_exe
  double_click "$1-1"
  sleep 20
  shot "$1-2-frage"
  keys j ret
  wait_vm 600 "the console asks for Microsoft's licence" <<<'Test-Path "$env:ProgramFiles\jotti\*\jotti.exe"'
  sleep 5
  shot "$1-3-laufzeit"
  keys ret
  wait_vm 900 "the service jotti" <<<'(Get-Service jotti -ErrorAction SilentlyContinue).Status -eq "Running"'
  wait_healthy 600
  same_till "$1: after the move"
  dismiss_firewall_prompt
  shot "$1-4-status-seite"
  close_windows
  shot "$1-5-konsole"
}

# same_till WHEN — requires jotti.exe in the state the Docker installation had.
same_till() {
  local after
  login
  after="$(till_state)"
  [[ "$after" == "$BEFORE" ]] || fatal "$1 differs:"$'\n'"$(diff <(printf '%s\n' "$BEFORE") <(printf '%s\n' "$after"))"
  in_vm <<<'if ((Get-Service jotti).Status -ne "Running") { throw "stopped" }' || fatal "$1: something else than jotti.exe answers."
  info "$1: closed days, report, login, TSE configuration, address and certificate are those of $UMZUG."
}

# reboot_beside_docker NAME — Docker Desktop starts first after the reboot and must leave the ports free.
reboot_beside_docker() {
  restart_windows
  admit_laptop
  start_docker
  sleep 30
  require_docker_stopped "$1: after the reboot"
  double_click
  sleep 8
  keys 1 ret
  wait_healthy 120
  same_till "$1: after the reboot"
}

# require_docker_stopped WHEN
require_docker_stopped() {
  local list
  list="$(old_containers)"
  ! grep -qwE 'running|restarting|paused' <<<"$list" || fatal "$1 the Docker installation runs:"$'\n'"$list"
}

mode_umzug() {
  local zustand containers volumes after
  NESTED=Y
  ensure_docker_layer
  for zustand in laufend gestoppt; do
    new_work
    start_layer "$DOCKER" "$WORK"
    run_club
    containers="$(old_containers)"
    [[ "$containers" == *running* ]] || fatal "The Docker installation does not run before the move."
    if [[ "$zustand" == gestoppt ]]; then
      # PowerShell would take what docker writes to stderr as an error.
      in_vm <<<"cmd.exe /c \"echo.| \$HOME\\Downloads\\jotti-windows-$UMZUG\\jotti-stop.cmd >NUL 2>&1\""
      # jotti-stop.cmd removes the containers and keeps the volumes.
      containers="$(old_containers)"
      [[ -z "$containers" ]] || fatal "jotti-stop.cmd left containers:"$'\n'"$containers"
      volumes="$(old_volumes)"
      info "umzug-$zustand: jotti-stop.cmd removed the containers. The volumes:"$'\n'"$volumes"
    fi
    take_over "umzug-$zustand"
    require_docker_stopped "umzug-$zustand: after the move"
    after="$(old_containers)"
    [[ "$(cut -d' ' -f1,2 <<<"$after")" == "$(cut -d' ' -f1,2 <<<"$containers")" ]] || fatal "The move changed the old containers:"$'\n'"$after"
    # A running Postgres writes while it stops, so only the stopped stack has a checksum from before.
    if [[ "$zustand" == gestoppt ]]; then
      after="$(old_volumes)"
      [[ "$after" == "$volumes" ]] || fatal "The move changed the old volumes:"$'\n'"$after"
      info "umzug-$zustand: the old volumes are untouched."
    fi
    reboot_beside_docker "umzug-$zustand"
    smart_app_control
    docker rm -f "$CONTAINER" >/dev/null
  done
}

close_windows() {
  in_vm <<<'Get-Process msedge -ErrorAction SilentlyContinue | Stop-Process -Force'
  sleep 3
}

# dismiss_firewall_prompt — Windows asks when jotti.exe in the downloads folder listens for the network,
# and keeps the answer as rules for that file. The run goes on without the answer and fails at its end.
dismiss_firewall_prompt() {
  keys esc
  sleep 3
  if [[ "$(in_vm <<<'@(Get-NetFirewallApplicationFilter | Where-Object Program -like "*\Downloads\jotti.exe").Count' | tr -d '\r\n ')" != 0 ]]; then
    FAULTS+=("Windows asked the user to let jotti.exe through the firewall.")
    error "${FAULTS[-1]}"
  fi
}

# close_console — Enter alone closes the console; the service keeps running.
close_console() {
  keys ret
  wait_vm 30 "the end of the console" <<<'-not (Get-Process jotti -ErrorAction SilentlyContinue | Where-Object SessionId -ne 0)'
}

sleep_and_wake() {
  local deadline=$((SECONDS + 60))
  in_vm <<'PS'
Start-Process rundll32.exe -ArgumentList 'powrprof.dll,SetSuspendState', '0,1,0' -WindowStyle Hidden
PS
  until docker exec -i "$CONTAINER" nc -q 1 -w 1 -U /run/shm/monitor.sock <<<'info status' | grep -q suspended; do
    ((SECONDS < deadline)) || fatal "Windows did not fall asleep within 60s."
    sleep 2
  done
  sleep 20
  monitor system_wakeup
  require_healthy "After sleep"
}

sign_out() {
  in_vm <<<'logoff.exe (Get-Process explorer | Select-Object -First 1).SessionId'
  wait_vm 60 "the sign-out" <<<'-not (Get-Process explorer -ErrorAction SilentlyContinue)'
  sleep 10
  require_healthy "Signed out"
}

# shut_down_and_start — Windows ends the running service, which must stop Postgres cleanly. After the
# start a double-click and menu item 1 bring the same data back.
shut_down_and_start() {
  restart_windows
  admit_laptop
  in_vm <<'PS' || fatal "jotti starts with Windows; the club starts it by hand."
if ((Get-Service jotti).Status -ne 'Stopped') { throw 'running' }
PS
  double_click
  sleep 8
  dismiss_firewall_prompt
  shot 5-konsole-gestoppt
  keys 1 ret
  require_healthy "After the start of Windows"
  in_vm <<'PS' || fatal "Windows killed Postgres instead of letting it stop."
$log = Get-ChildItem "$env:ProgramData\jotti\logs\postgres*.log" | Get-Content | Select-String 'database system was (shut down|interrupted)'
if (-not $log -or $log[-1] -notmatch 'shut down at') { throw 'interrupted' }
PS
  in_vm <<'PS' || fatal "The admin has a one-time code again, so this is not the old database."
if ((Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8484/).Content -match 'class="code"') { throw 'code' }
PS
}

# smart_app_control — reports its state (0 off, 1 on, 2 evaluation) and every file it blocked or would block.
smart_app_control() {
  local report
  report="$(in_vm <<'PS'
$state = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy').VerifiedAndReputablePolicyState
if ($null -eq $state) { throw 'Smart App Control has no state.' }
"state $state"
try {
  $events = Get-WinEvent -FilterHashtable @{ LogName = 'Microsoft-Windows-CodeIntegrity/Operational'; Id = 3076, 3077 } -ErrorAction Stop
} catch {
  if ($_.FullyQualifiedErrorId -notlike 'NoMatchingEventsFound*') { throw }
  $events = @()
}
"$(@($events).Count) events"
$events | ForEach-Object { "$($_.Id) $($_.TimeCreated.ToString('s')) $($_.Properties[1].Value)" }
PS
  )" || { error "Smart App Control is not readable."; return 1; }
  if [[ "$report" == "state 0"* ]]; then
    warn "Smart App Control is off and evaluated nothing."
  elif [[ "$report" == *$'\n0 events' ]]; then
    info "Smart App Control: ${report//$'\n'/, }."
  else
    warn "Smart App Control: $report"
  fi
}

mode_frisch() {
  new_work
  start_layer "$BASE" "$WORK"
  require_club_pc
  copy_exe

  info "Setting jotti up ..."
  double_click 1
  wait_vm 180 "the console asks for Microsoft's licence" <<<'Test-Path "$env:ProgramFiles\jotti\*\jotti.exe"'
  sleep 5
  shot 2-konsole-laufzeit
  CODE_ON_SCREEN=1 # from the start on, the status page is open in the browser
  keys ret
  wait_healthy 600

  require_refusal
  admit_laptop
  wait_reachable "A caller of the local subnet: jotti"
  docker exec "$CONTAINER" iptables -t nat -D POSTROUTING -o docker -p tcp --dport 443 -j MASQUERADE
  require_refusal
  admit_laptop
  info "The firewall admits the local subnet only."

  link="$(in_vm <<'PS'
$page = (Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8484/).Content
if ($page -notmatch 'href="(https:[^"]*/set-password#[^"]*)"') { throw 'The status page shows no setup link.' }
$Matches[1].Replace('&amp;', '&')
PS
  )"
  E2E_EINRICHTUNGSLINK="$link" E2E_BASE_URL="https://127.0.0.1:$HTTPS_PORT" pnpm --dir e2e test:einzeldatei
  sleep 10 # the status page reloads every 5 seconds while it shows a code
  CODE_ON_SCREEN=
  shot 3-status-seite
  close_windows
  dismiss_firewall_prompt
  shot 4-konsole-menue
  close_console

  sleep_and_wake
  sign_out
  shut_down_and_start
  smart_app_control
}

(( $# == 1 || $# == 2 )) || usage
EXE="$1"
UMZUG="${2:-}"
[[ -z "$UMZUG" || "$UMZUG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage
[[ -f "$EXE" ]] || fatal "$EXE not found. Build it: make build-einzeldatei-windows"
for cmd in docker ssh scp ssh-keygen openssl iconv curl jq go pnpm; do
  command -v "$cmd" >/dev/null || fatal "$cmd is not installed."
done
[[ -r /dev/kvm && -w /dev/kvm ]] || fatal "No access to /dev/kvm; the VM needs KVM."
[[ -z "$(docker ps -aq --filter "name=^$CONTAINER$")" ]] || fatal "The container $CONTAINER exists; another run uses it."

umask 077
mkdir -p "$CACHE_DIR"
FAULTS=()
trap cleanup EXIT
rm -rf "$SHOTS"
ensure_base
if [[ -n "$UMZUG" ]]; then mode_umzug; else mode_frisch; fi
((${#FAULTS[@]} == 0)) || fatal "$(printf '%s\n' "${FAULTS[@]}" | sort -u)"
