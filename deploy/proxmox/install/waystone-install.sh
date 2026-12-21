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

fetch_and_deploy_gh_release "waystone" "bochlab/waystone" "prebuild" "latest" "/opt/waystone" "waystone_linux_$(arch_resolve "amd64" "arm64").tar.gz"

msg_info "Configuring Waystone"
systemd-sysusers --inline 'u! waystone - "Waystone" /var/lib/waystone /usr/sbin/nologin'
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
install -m 0644 /opt/waystone/deploy/systemd/waystone.service /etc/systemd/system/waystone.service
systemctl enable -q --now waystone
msg_ok "Started Waystone"

motd_ssh
customize
cleanup_lxc
