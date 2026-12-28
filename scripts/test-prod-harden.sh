#!/usr/bin/env bash
# test-prod-harden.sh — runs prod-harden.sh on a throwaway GitHub runner and checks the result
#
# Usage:
#   ./scripts/test-prod-harden.sh   # CI job prod-harden only
#
# It changes the machine it runs on (firewall, sshd, users), so it refuses every other host.
#
# What it does:
#   1. With no SSH key of a sudo user but a commented-out one, prod-harden.sh must abort and change nothing.
#   2. Creates such a user and an sshd drop-in, like a hoster's, that allows password and root
#      logins; all three logins must work.
#   3. An sshd_config without the Include line plus a broken drop-in: the script must abort and
#      leave the SSH configuration as it was.
#   4. Runs prod-harden.sh twice; the second run must change nothing.
#   5. A rerun that sshd rejects must keep the hardening; a symlinked sshd_config stays a symlink.
#   6. The key login must still work, root and password must be refused, and ufw must allow
#      only SSH, 80 and 443.
set -euo pipefail

if [[ "${CI:-}" != true || "${RUNNER_ENVIRONMENT:-}" != github-hosted ]]; then
  echo "Refused: this script hardens the machine it runs on and belongs on a GitHub-hosted runner (CI=true)." >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib.sh
. "$SCRIPT_DIR/lib.sh"
export LC_ALL=C

TEST_USER=haertung
COMMENTED_USER=auskommentiert
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SSHPASS="$(openssl rand -hex 16)"
export SSHPASS

harden() { echo yes | "$SCRIPT_DIR/prod-harden.sh"; }

# host_state — prints what prod-harden.sh may change: sshd files, firewall, update settings, packages.
host_state() {
  sudo find /etc/ssh /etc/apt/apt.conf.d -type f -exec sha256sum {} + | sort -k2
  sudo ufw status verbose 2>/dev/null || echo "no ufw"
  dpkg-query -W
}

ssh_login() {
  ssh -F /dev/null -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR \
    -o ConnectTimeout=10 "$@" true 2>&1
}
key_login() { ssh_login -i "$WORK/key" -o IdentitiesOnly=yes -o BatchMode=yes "$1@127.0.0.1"; }
password_login() {
  sshpass -e ssh -F /dev/null -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR \
    -o ConnectTimeout=10 -o PubkeyAuthentication=no -o PreferredAuthentications=password,keyboard-interactive \
    "$1@127.0.0.1" true 2>&1
}

# must_refuse WHAT CMD... — fails unless sshd answers CMD with "Permission denied"; a connection
# error proves nothing.
must_refuse() {
  local what="$1" out
  shift
  if out="$("$@")"; then fatal "$what still works after the hardening."; fi
  grep -q 'Permission denied' <<<"$out" || fatal "$what failed for another reason: $out"
  info "$what is refused."
}

sudo apt-get update -qq
sudo env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq openssh-server sshpass >/dev/null
sudo systemctl start ssh

ssh-keygen -q -t ed25519 -N '' -f "$WORK/key"

info "1. No sudo user with a key: the script must abort ..."
# The runner image may bring such a user of its own.
for user in $(getent group sudo | cut -d: -f4 | tr ',' ' '); do
  keys="$(getent passwd "$user" | cut -d: -f6)/.ssh/authorized_keys"
  if sudo test -e "$keys"; then
    info "Setting aside $keys."
    sudo mv "$keys" "$keys.aside"
  fi
done
# A commented-out key is no way back in.
sudo useradd --create-home --shell /bin/bash --groups sudo "$COMMENTED_USER"
sudo install -d -m 700 -o "$COMMENTED_USER" -g "$COMMENTED_USER" "/home/$COMMENTED_USER/.ssh"
sed 's/^/# /' "$WORK/key.pub" | sudo tee "/home/$COMMENTED_USER/.ssh/authorized_keys" >/dev/null
before="$(host_state)"
if out="$(harden 2>&1)"; then fatal "prod-harden.sh ran without a sudo user holding an SSH key: $out"; fi
grep -q 'Es wurde nichts geändert' <<<"$out" || fatal "prod-harden.sh failed for another reason: $out"
[[ "$(host_state)" == "$before" ]] || fatal "prod-harden.sh aborted but changed the host."

info "2. Sudo user with a key, and an sshd that allows password and root logins ..."
sudo useradd --create-home --shell /bin/bash --groups sudo "$TEST_USER"
printf '%s:%s\n' "$TEST_USER" "$SSHPASS" | sudo chpasswd
sudo install -d -m 700 -o "$TEST_USER" -g "$TEST_USER" "/home/$TEST_USER/.ssh"
sudo install -m 600 -o "$TEST_USER" -g "$TEST_USER" "$WORK/key.pub" "/home/$TEST_USER/.ssh/authorized_keys"
sudo install -d -m 700 /root/.ssh
sudo install -m 600 "$WORK/key.pub" /root/.ssh/authorized_keys
printf 'PasswordAuthentication yes\nPermitRootLogin yes\n' | sudo tee /etc/ssh/sshd_config.d/10-hoster.conf >/dev/null
sudo systemctl restart ssh
key_login "$TEST_USER" || fatal "The key login fails before the hardening."
key_login root || fatal "The root login fails before the hardening."
password_login "$TEST_USER" || fatal "The password login fails before the hardening."

info "3. sshd rejects the configuration: the script must restore it ..."
# must_reject — prod-harden.sh must fail on a broken file and leave every file, mode and link in /etc/ssh.
must_reject() {
  local before out
  ssh_files() {
    sudo find /etc/ssh -type f -exec sha256sum {} + | sort -k2
    sudo find /etc/ssh ! -type d -printf '%p %y %m %u:%g %T@ %l\n' | sort
  }
  echo "NoSuchOption yes" | sudo tee /etc/ssh/sshd_config.d/90-broken.conf >/dev/null
  before="$(ssh_files)"
  if out="$(harden 2>&1)"; then fatal "prod-harden.sh accepted a broken sshd configuration: $out"; fi
  grep -q "sshd rejected the drop-in" <<<"$out" || fatal "prod-harden.sh failed for another reason: $out"
  diff <(printf "%s\n" "$before") <(ssh_files) || fatal "prod-harden.sh left a changed SSH configuration behind."
  sudo rm /etc/ssh/sshd_config.d/90-broken.conf
}
sudo cp -a /etc/ssh/sshd_config "$WORK/sshd_config"
sudo sed -i "\|^Include /etc/ssh/sshd_config.d/|d" /etc/ssh/sshd_config
must_reject
sudo cp -a "$WORK/sshd_config" /etc/ssh/sshd_config

info "4. Hardening, twice ..."
harden
after_first="$(host_state)"
harden
diff <(printf '%s\n' "$after_first") <(host_state) || fatal "The second run changed the host."

info "5. Rerun: a rejected one keeps the hardening, a good one keeps a symlinked sshd_config ..."
must_reject
sudo mv /etc/ssh/sshd_config /etc/ssh/sshd_config.hoster
sudo ln -s sshd_config.hoster /etc/ssh/sshd_config
sudo sed -i "\|^Include /etc/ssh/sshd_config.d/|d" /etc/ssh/sshd_config.hoster
must_reject
harden
sudo test -L /etc/ssh/sshd_config || fatal "prod-harden.sh replaced the symlink sshd_config."

info "6. Logins and firewall ..."
key_login "$TEST_USER" || fatal "The key login fails after the hardening: the operator would be locked out."
must_refuse "The root login" key_login root
must_refuse "The password login" password_login "$TEST_USER"

sudo ufw status verbose | grep -q '^Default: deny (incoming)' || fatal "ufw does not deny incoming traffic by default."
rules="$(sudo ufw status | awk '/^--/ { on = 1; next } on && NF { sub(/ \(v6\)/, ""); print $1, $2 }' | sort -u)"
expected=$'22/tcp LIMIT\n443/tcp ALLOW\n443/udp ALLOW\n80/tcp ALLOW'
[[ "$rules" == "$expected" ]] || fatal "Unexpected ufw rules: $rules"

info "prod-harden.sh holds: key logins only, no root, ufw allows SSH, 80 and 443."
