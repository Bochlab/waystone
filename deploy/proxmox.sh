#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID != 0 ]] || ! command -v pveversion >/dev/null; then
  echo "Run this helper as root on a Proxmox VE host." >&2
  exit 1
fi

# Use the standard wizard with Bochlab's scripts and the tested engine revision.
export COMMUNITY_SCRIPTS_URL="https://raw.githubusercontent.com/Bochlab/waystone/v0.12.0/deploy/proxmox"
export COMMUNITY_SCRIPTS_CORE_URL="https://raw.githubusercontent.com/community-scripts/core/1f3cda418c0db6e48905da7db0d7601e1f1f8d27"
# The engine reads /etc/timezone for Etc/UTC hosts, which Debian 13 can omit.
if [[ ! -e /etc/timezone && /etc/localtime -ef /usr/share/zoneinfo/Etc/UTC ]]; then
  export var_timezone="${var_timezone:-UTC}"
fi
cd /
script=$(curl -fsSL --retry 3 "$COMMUNITY_SCRIPTS_URL/ct/waystone.sh")
exec bash -c "$script"
