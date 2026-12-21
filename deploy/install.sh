#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID != 0 || ! -d /run/systemd/system ]]; then
  echo "Run this installer as root inside a systemd guest." >&2
  exit 1
fi
cd "$(dirname "$0")/.."
if [[ ! -x ./waystone ]]; then
  echo "Extract a Linux release or build ./waystone first." >&2
  exit 1
fi

if ! id waystone >/dev/null 2>&1; then
  useradd --system --user-group --home-dir /var/lib/waystone --no-create-home --shell /usr/sbin/nologin waystone
fi
install -d -m 0700 /etc/waystone
if [[ ! -e /etc/waystone/waystone.env ]]; then
  key=$(od -An -N32 -tx1 /dev/urandom | tr -d '[:space:]')
  (umask 077 && printf 'WAYSTONE_SETUP_KEY=%s\n' "$key" > /etc/waystone/waystone.env)
  echo "To see the first-run key, run grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env"
fi

mkdir -p /usr/local/bin /usr/local/sbin
install -m 0755 ./waystone /usr/local/bin/waystone.new
mv -f /usr/local/bin/waystone.new /usr/local/bin/waystone
install -m 0755 deploy/update.sh /usr/local/sbin/waystone-update
install -m 0644 deploy/systemd/waystone.service /etc/systemd/system/waystone.service
systemctl daemon-reload
systemctl enable waystone.service
systemctl restart waystone.service
