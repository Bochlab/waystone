#!/usr/bin/env bash

# Copyright (c) 2021-2026 community-scripts ORG
# Author: Waystone contributors
# License: MIT | https://github.com/community-scripts/DevScripts/raw/main/LICENSE
# Source: https://github.com/bochlab/waystone

source /dev/stdin <<<"$FUNCTIONS_FILE_PATH"
color
verb_ip6
catch_errors
setting_up_container
network_check
update_os

# The engine's download helper does not check files, so compare the release with
# its checksums.txt here. Nothing is replaced if they differ.
function fetch_waystone() {
  local url=https://github.com/Bochlab/waystone/releases tag tmp archive
  archive="waystone_linux_$(arch_resolve).tar.gz"
  tag=$(curl --proto '=https' -fsSIL --retry 3 -o /dev/null -w '%{url_effective}' "$url/latest")
  tag=${tag##*/}
  tmp=$(mktemp -d)
  msg_info "Downloading Waystone $tag"
  curl --proto '=https' -fsSL --retry 3 -o "$tmp/$archive" "$url/download/$tag/$archive"
  curl --proto '=https' -fsSL --retry 3 -o "$tmp/checksums.txt" "$url/download/$tag/checksums.txt"
  if ! (cd "$tmp" && awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --check --strict --status -); then
    rm -rf "$tmp"
    msg_error "The download does not match its checksum. Nothing was changed. Try again later."
    exit 1
  fi
  rm -rf /opt/waystone
  mkdir -p /opt/waystone
  tar --no-same-owner -xzf "$tmp/$archive" -C /opt/waystone
  rm -rf "$tmp"
  echo "${tag#v}" >"$HOME/.waystone" # The engine compares this with the latest release.
  msg_ok "Downloaded Waystone $tag"
}
fetch_waystone

msg_info "Configuring Waystone"
$STD systemd-sysusers --inline 'u! waystone - "Waystone" /var/lib/waystone /usr/sbin/nologin'
install -m 0755 /opt/waystone/waystone /usr/local/bin/waystone
install -d -m 0700 /etc/waystone
if [[ ! -e /etc/waystone/waystone.env ]]; then
  setup_key=$(random_password 32)
  cat <<EOF_ENV >/etc/waystone/waystone.env
WAYSTONE_SETUP_KEY=${setup_key:?}
EOF_ENV
fi
chmod 0600 /etc/waystone/waystone.env
msg_ok "Configured Waystone"

msg_info "Starting Waystone"
bash /opt/waystone/deploy/systemd/install-service.sh
systemctl enable -q --now waystone
msg_ok "Started Waystone"

motd_ssh
customize
cleanup_lxc
