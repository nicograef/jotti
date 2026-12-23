#!/usr/bin/env bash
# server-vm.sh — smoke test of the production stack on a fresh Ubuntu server in a local VM
#
# Usage:
#   make server-vm-test VERSION=v0.20.0   # a published release
#   make server-vm-test VERSION=lokal     # images and project files of the working tree
#
# What it does:
#   1. Boots the Ubuntu LTS cloud image in the qemux/qemu container; it needs KVM. The image is
#      cached in ~/.cache/jotti-server-vm and checked against Ubuntu's signed checksum list.
#   2. Installs Docker as docs/leitfaden/self-hosting.md says and starts Pebble, the ACME test CA.
#   3. Copies the project files, runs make init and points the proxy at Pebble.
#   4. Runs ops-smoke.sh release and ops, restores the newest dump, runs prod-harden.sh.
#   5. Checks from outside: key login works, root is refused, HTTPS still answers.
# The EXIT trap removes the container, its network, the disk copy and the local images. Every
# port listens on 127.0.0.1. prod-harden.sh runs only after the target shows the marker of this run's VM.
# Not covered: public DNS and the real Let's Encrypt.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
cd "$PROJECT_ROOT"

QEMU_IMAGE="qemux/qemu:7.50@sha256:e7f6fda52503a546fd649670ba46e4bc23dc6dcef275bc3fac48877fbbc430df"
PEBBLE_IMAGE="ghcr.io/letsencrypt/pebble@sha256:0c81f05db371f436c97fb894bd6d2ab8fc9c8e2ce40f8bef8a8e15941bcd75ef"
UBUNTU_URL="https://cloud-images.ubuntu.com/releases/resolute/release"
UBUNTU_IMAGE="ubuntu-26.04-server-cloudimg-amd64.img"
UBUNTU_KEYRING="/usr/share/keyrings/ubuntu-cloudimage-keyring.gpg"
CACHE_DIR="$HOME/.cache/jotti-server-vm"
MIN_VERSION="v0.20.0"
LOCAL_VERSION="v0.0.0-lokal"
SERVICES=(backend migrate reverse-proxy)
VM_USER="verein"
MARKER="/etc/jotti-server-vm"
# Outside Docker's default pools: Docker inside the VM claims 172.17.0.0/16 and would swallow
# the replies to a laptop that connects from its own 172.17.0.1.
SUBNET="10.213.77.0/24"

(( $# == 1 )) && [[ -n "$1" ]] || fatal "Usage: $0 <vX.Y.Z|lokal>"
VERSION="$1"
if [[ "$VERSION" == lokal ]]; then
  TAG="$LOCAL_VERSION"
else
  [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || fatal "Version must be vX.Y.Z or lokal (got: $VERSION)."
  ! is_older "$VERSION" "$MIN_VERSION" ||
    fatal "$VERSION does not know PROXY_ACME_CA; the VM test works from $MIN_VERSION on."
  git rev-parse -q --verify "refs/tags/$VERSION" >/dev/null || fatal "Tag $VERSION is missing here. Fetch it: git fetch --tags"
  TAG="$VERSION"
fi

for cmd in docker ssh ssh-keygen openssl curl gpgv; do
  command -v "$cmd" >/dev/null || fatal "$cmd is not installed."
done
[[ -r /dev/kvm && -w /dev/kvm ]] || fatal "No access to /dev/kvm; the VM needs KVM."
[[ -r "$UBUNTU_KEYRING" ]] || fatal "$UBUNTU_KEYRING is missing (package ubuntu-keyring)."

RUN_ID="$(openssl rand -hex 8)"
CONTAINER="jotti-server-vm-$RUN_ID"
umask 077
mkdir -p "$CACHE_DIR"
WORK="$(mktemp -d "$CACHE_DIR/run.XXXXXX")"
# ssh limits the socket path to about 100 characters.
SOCKET_DIR="$(mktemp -d /tmp/jotti-vm.XXXXXX)"

cleanup() {
  local status=$?
  ssh -F /dev/null -o ControlPath="$SOCKET_DIR/s" -O exit vm >/dev/null 2>&1 || true
  docker rm -fv "$CONTAINER" >/dev/null 2>&1 || true
  docker network rm "$CONTAINER" >/dev/null 2>&1 || true
  rm -rf "$WORK" "$SOCKET_DIR"
  if [[ "$VERSION" == lokal ]]; then
    for service in "${SERVICES[@]}"; do
      docker image rm "ghcr.io/nicograef/jotti-$service:$TAG" >/dev/null 2>&1 || true
    done
  fi
  (( status == 0 )) || error "server-vm: failed ($VERSION)"
}
trap cleanup EXIT

fetch_ubuntu_image() {
  curl -fsS --retry 3 -o "$WORK/SHA256SUMS" "$UBUNTU_URL/SHA256SUMS"
  curl -fsS --retry 3 -o "$WORK/SHA256SUMS.gpg" "$UBUNTU_URL/SHA256SUMS.gpg"
  gpgv --quiet --keyring "$UBUNTU_KEYRING" "$WORK/SHA256SUMS.gpg" "$WORK/SHA256SUMS" 2>/dev/null ||
    fatal "The signature of Ubuntu's checksum list does not verify."
  local want
  want="$(awk -v name="*$UBUNTU_IMAGE" '$2 == name { print $1 }' "$WORK/SHA256SUMS")"
  [[ -n "$want" ]] || fatal "$UBUNTU_IMAGE is not in Ubuntu's checksum list."

  if [[ ! -f "$CACHE_DIR/$UBUNTU_IMAGE" ]] || ! sha256sum --status -c - <<<"$want  $CACHE_DIR/$UBUNTU_IMAGE"; then
    info "Downloading $UBUNTU_IMAGE ..."
    curl -fsS --retry 3 -o "$WORK/download" "$UBUNTU_URL/$UBUNTU_IMAGE"
    sha256sum --status -c - <<<"$want  $WORK/download" || fatal "SHA-256 of $UBUNTU_IMAGE does not match."
    mv "$WORK/download" "$CACHE_DIR/$UBUNTU_IMAGE"
  fi
  cp --reflink=auto "$CACHE_DIR/$UBUNTU_IMAGE" "$WORK/boot.qcow2"
  # The cloud image holds 3.5 GB; cloud-init grows the file system to the disk on the first boot.
  docker run --rm --network none --entrypoint qemu-img -v "$WORK/boot.qcow2:/boot.qcow2" "$QEMU_IMAGE" \
    resize -q /boot.qcow2 24G
}

# write_seed — cloud-init data: users, the SSH host key ssh pins, and the marker of this run.
# Public resolvers, because many home routers drop answers that point to a private address.
write_seed() {
  ssh-keygen -q -t ed25519 -N '' -C jotti-server-vm -f "$WORK/key"
  ssh-keygen -q -t ed25519 -N '' -C jotti-server-vm-host -f "$WORK/hostkey"
  mkdir "$WORK/seed"
  printf 'instance-id: %s\nlocal-hostname: jotti-vm\n' "$RUN_ID" >"$WORK/seed/meta-data"
  cat >"$WORK/seed/network-config" <<SEED
version: 2
ethernets:
  lan:
    match: { name: 'e*' }
    dhcp4: true
    dhcp4-overrides: { use-dns: false }
    nameservers: { addresses: [1.1.1.1, 8.8.8.8] }
SEED
  cat >"$WORK/seed/user-data" <<SEED
#cloud-config
disable_root: false
groups: [docker]
users:
  - name: root
    ssh_authorized_keys: ['$(cat "$WORK/key.pub")']
  - name: $VM_USER
    groups: [sudo, docker]
    shell: /bin/bash
    sudo: 'ALL=(ALL) NOPASSWD:ALL'
    ssh_authorized_keys: ['$(cat "$WORK/key.pub")']
ssh_deletekeys: true
ssh_keys:
  ed25519_private: |
$(sed 's/^/    /' "$WORK/hostkey")
  ed25519_public: '$(cat "$WORK/hostkey.pub")'
write_files:
  - path: $MARKER
    content: '$RUN_ID'
SEED
  docker run --rm --network none --entrypoint genisoimage -v "$WORK/seed:/seed:ro" "$QEMU_IMAGE" \
    -quiet -volid cidata -joliet -rock /seed >"$WORK/seed.iso"
}

# ssh_vm [OPTION...] USER@vm [CMD...] — the port belongs to our container and the pinned host key
# exists only in this VM, so no other sshd can answer.
ssh_vm() {
  ssh -F /dev/null -i "$WORK/key" -p "$SSH_PORT" -o HostName=127.0.0.1 -o HostKeyAlias=jotti-vm \
    -o UserKnownHostsFile="$WORK/known_hosts" -o StrictHostKeyChecking=yes -o IdentitiesOnly=yes \
    -o BatchMode=yes -o ConnectTimeout=10 -o LogLevel=ERROR "$@"
}

vm() {
  ssh_vm -o ControlMaster=auto -o ControlPath="$SOCKET_DIR/s" -o ControlPersist=yes "$VM_USER@vm" "$@"
}

boot_vm() {
  info "Booting $CONTAINER (3 cores, 4 GB) ..."
  docker network create --subnet "$SUBNET" "$CONTAINER" >/dev/null
  docker run -d --name "$CONTAINER" --network "$CONTAINER" --device /dev/kvm --device /dev/net/tun --cap-add NET_ADMIN \
    --stop-timeout 5 -e CPU_CORES=3 -e RAM_SIZE=4G \
    -e ARGUMENTS="-drive file=/seed.iso,format=raw,media=cdrom,readonly=on" \
    -p 127.0.0.1::22 -p 127.0.0.1::443 \
    -v "$WORK/boot.qcow2:/boot.qcow2" -v "$WORK/seed.iso:/seed.iso:ro" "$QEMU_IMAGE" >/dev/null
  SSH_PORT="$(docker port "$CONTAINER" 22/tcp | sed -n 's/^127\.0\.0\.1://p')"
  HTTPS_PORT="$(docker port "$CONTAINER" 443/tcp | sed -n 's/^127\.0\.0\.1://p')"
  [[ -n "$SSH_PORT" && -n "$HTTPS_PORT" ]] || fatal "The container publishes no ports."
  printf 'jotti-vm %s\n' "$(cut -d' ' -f1,2 "$WORK/hostkey.pub")" >"$WORK/known_hosts"

  for _ in $(seq 1 60); do
    if vm true 2>/dev/null; then
      vm cloud-init status --wait >/dev/null || fatal "cloud-init reports an error."
      return 0
    fi
    sleep 5
  done
  docker logs --tail 40 "$CONTAINER" >&2
  fatal "The VM did not accept the SSH key within 5 minutes."
}

# project_files — writes a tar of the tag's or the working tree's project files; ignored files,
# such as .env, stay out.
project_files() {
  if [[ "$VERSION" == lokal ]]; then
    git ls-files -z --cached --others --exclude-standard --deduplicate |
      while IFS= read -r -d '' file; do [[ ! -e "$file" ]] || printf '%s\0' "$file"; done |
      tar -c --null -T -
  else
    git archive "$VERSION"
  fi
}

build_local_images() {
  info "Building the images of the working tree ..."
  docker build -q -t "ghcr.io/nicograef/jotti-backend:$TAG" --build-arg "VERSION=$TAG" backend >/dev/null
  docker build -q -t "ghcr.io/nicograef/jotti-migrate:$TAG" -f database/migrate/Dockerfile database >/dev/null
  docker build -q -t "ghcr.io/nicograef/jotti-reverse-proxy:$TAG" -f reverse-proxy/Dockerfile --build-arg "VERSION=$TAG" . >/dev/null
}

load_local_images() {
  local service images=()
  for service in "${SERVICES[@]}"; do images+=("ghcr.io/nicograef/jotti-$service:$TAG"); done
  docker save "${images[@]}" | vm docker load >/dev/null
  # The scripts pull before they start; these images exist only here.
  vm "sed -i -E 's#^( *)image: ghcr\.io/nicograef/jotti-.*#&\n\1pull_policy: missing#' /opt/jotti/docker-compose.prod.yml"
}

# must_refuse_root — a connection error proves nothing, only sshd's own refusal does.
must_refuse_root() {
  local out
  if out="$(ssh_vm root@vm true 2>&1)"; then fatal "root still logs in after the hardening."; fi
  grep -q 'Permission denied' <<<"$out" || fatal "The root login failed for another reason: $out"
}

https_from_outside() {
  curl -fsS --max-time 10 --retry 3 --retry-all-errors -o /dev/null --cacert "$WORK/roots.pem" \
    --resolve "$DOMAIN:$HTTPS_PORT:127.0.0.1" "https://$DOMAIN:$HTTPS_PORT/api/health"
}

fetch_ubuntu_image
[[ "$VERSION" != lokal ]] || build_local_images
write_seed
boot_vm

info "Installing Docker, make and the DNS tools ..."
vm bash -s <<'VM'
set -euo pipefail
install_quiet() { sudo env DEBIAN_FRONTEND=noninteractive NEEDRESTART_SUSPEND=1 apt-get install -y -qq "$@" >/dev/null; }
sudo apt-get update -qq
install_quiet ca-certificates curl make git openssl bind9-dnsutils
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
. /etc/os-release
echo "deb [arch=amd64 signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $VERSION_CODENAME stable" |
  sudo tee /etc/apt/sources.list.d/docker.list >/dev/null
sudo apt-get update -qq
install_quiet docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo install -d -o "$USER" -g "$USER" /opt/jotti
VM

VM_IP="$(vm "ip -4 route get 1.1.1.1" | sed -n 's/.* src \([0-9.]*\).*/\1/p')"
[[ "$VM_IP" =~ ^[0-9.]+$ ]] || fatal "Could not read the VM's IP."
DOMAIN="${VM_IP//./-}.sslip.io"
info "Domain: $DOMAIN"

info "Copying the project files ..."
project_files | vm tar -x -C /opt/jotti
[[ "$VERSION" != lokal ]] || load_local_images

# Pebble's own HTTPS certificate comes from a CA made here; the root it issues from is new per start.
info "Starting Pebble and preparing .env ..."
vm bash -s -- "$DOMAIN" "$TAG" "$PEBBLE_IMAGE" <<'VM'
set -euo pipefail
domain="$1" version="$2" image="$3"
mkdir ~/pebble && cd ~/pebble
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj '/CN=jotti VM test CA' -keyout ca.key -out ca.pem 2>/dev/null
openssl req -newkey rsa:2048 -nodes -subj "/CN=$domain" -keyout server.key -out server.csr 2>/dev/null
openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -CAcreateserial -days 2 \
  -extfile <(printf 'subjectAltName=DNS:%s' "$domain") -out server.pem 2>/dev/null
chmod 644 server.key
cat >config.json <<'JSON'
{ "pebble": {
  "listenAddress": "0.0.0.0:14000", "managementListenAddress": "0.0.0.0:15000",
  "certificate": "/pebble/server.pem", "privateKey": "/pebble/server.key",
  "httpPort": 80, "tlsPort": 443
} }
JSON
docker run -d --name pebble --network host -e PEBBLE_VA_NOSLEEP=1 -v ~/pebble:/pebble:ro "$image" -config /pebble/config.json >/dev/null
curl -fsS --retry 20 --retry-delay 1 --retry-all-errors --cacert ca.pem -o root.pem "https://$domain:15000/roots/0" 2>/dev/null
cat /etc/ssl/certs/ca-certificates.crt root.pem >bundle.pem

# The proxy has no mount for a CA file, so its root goes into the data volume before the first start.
docker volume create --label com.docker.compose.project=jotti --label com.docker.compose.volume=caddy-data jotti_caddy-data >/dev/null
docker run --rm -i --user 0 --entrypoint sh -v jotti_caddy-data:/data "ghcr.io/nicograef/jotti-reverse-proxy:$version" \
  -c 'cat > /data/test-ca.pem && chmod 644 /data/test-ca.pem' <ca.pem

cd /opt/jotti
make -s init
sed -i -e "s|^JOTTI_DOMAIN=.*|JOTTI_DOMAIN=$domain|" -e 's|^LETSENCRYPT_EMAIL=.*|LETSENCRYPT_EMAIL=test@example.org|' \
  -e "s|^JOTTI_VERSION=.*|JOTTI_VERSION=$version|" .env
printf 'PROXY_ACME_CA=https://%s:14000/dir\nPROXY_ACME_CA_ROOT=/data/test-ca.pem\n' "$domain" >>.env
VM
vm cat pebble/root.pem >"$WORK/roots.pem"

info "Smoke test: release, ops, restore ..."
ADMIN_PASSWORD="$(openssl rand -hex 12)"
if ! vm bash -s -- "$TAG" "$ADMIN_PASSWORD" "$DOMAIN" <<'VM'; then
set -euo pipefail
cd /opt/jotti
export CURL_CA_BUNDLE="$HOME/pebble/bundle.pem" ADMIN_PASSWORD="$2"
./scripts/ops-smoke.sh release "$1" </dev/null
./scripts/ops-smoke.sh ops </dev/null
echo yes | ./scripts/prod-restore.sh
curl -fsS --max-time 10 --retry 10 --retry-delay 3 --retry-all-errors -o /dev/null "https://$3/api/health"
echo "restore: /api/health answers"
VM
  vm "docker logs --tail 30 jotti-reverse-proxy; docker logs --tail 30 pebble" >&2 || true
  fatal "The smoke test failed."
fi
https_from_outside || fatal "HTTPS does not answer from outside the VM."

info "Hardening the VM ..."
ssh_vm root@vm true || fatal "root cannot log in before the hardening, so its refusal would prove nothing."
vm bash -s -- "$MARKER" "$RUN_ID" <<'VM'
set -euo pipefail
# Checked on the target itself, right before the call: only this run's VM carries this marker.
[[ "$(cat "$1" 2>/dev/null)" == "$2" ]] || { echo "Refused: this host is not the test VM." >&2; exit 1; }
cd /opt/jotti
echo yes | ./scripts/prod-harden.sh
VM

# Fresh connections: the shared one was opened before the hardening. ufw limits SSH to 5 in 30 s.
ssh_vm "$VM_USER@vm" true || fatal "The key login fails after the hardening."
must_refuse_root
https_from_outside || fatal "HTTPS does not answer after the hardening."
info "Key login works, root is refused, HTTPS answers."

echo "server-vm: ok $VERSION"
