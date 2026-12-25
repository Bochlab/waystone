#!/usr/bin/env bash
# Install or update the systemd service. Run as root by the installers.
set -euo pipefail

cd "$(dirname "$0")"
unit=/etc/systemd/system/waystone.service
lock=$unit.d/lock-disk.conf
install -m 0644 waystone.service "$unit"
systemctl daemon-reload

# With the disk locked, a database outside /var/lib/waystone could not be opened.
# So lock it only when nobody moved the database or changed the service.
own=$(systemctl show -P DropInPaths waystone.service | tr ' ' '\n' | grep -vxF "$lock" || true)
if [[ -z $own && ! -L /var/lib/waystone ]] &&
  ! grep -qs WAYSTONE_DATA= /etc/waystone/waystone.env &&
  [[ -z $(find /var/lib/waystone -maxdepth 1 -type l 2>/dev/null) ]]; then
  install -D -m 0644 lock-disk.conf "$lock"
else
  rm -f "$lock"
fi
systemctl daemon-reload
