#!/usr/bin/env bash
_CS_DEFAULT_URL="https://raw.githubusercontent.com/community-scripts/DevScripts/main"
_cs_boot="${COMMUNITY_SCRIPTS_CORE_DIR:-$(dirname "${BASH_SOURCE[0]}")/../../core}/core/build.func"
source "$_cs_boot" 2>/dev/null || source <(curl -fsSL "${COMMUNITY_SCRIPTS_CORE_URL:-https://raw.githubusercontent.com/community-scripts/core/main}/core/build.func")
# Copyright (c) 2021-2026 community-scripts ORG
# Author: Waystone contributors
# License: MIT | https://github.com/community-scripts/DevScripts/raw/main/LICENSE
# Source: https://github.com/bochlab/waystone

APP="Waystone"
var_tags="${var_tags:-shortcuts;search}"
var_cpu="${var_cpu:-1}"
var_ram="${var_ram:-512}"
var_disk="${var_disk:-2}"
var_os="${var_os:-debian}"
var_version="${var_version:-13}"
#var_arm64="${var_arm64:-no}" # Leave unset until the helper runs on an ARM64 host.
var_unprivileged="${var_unprivileged:-1}"

header_info "$APP"
variables
color
catch_errors

function update_script() {
  header_info
  check_container_storage
  check_container_resources

  if [[ ! -d /opt/waystone || ! -x /usr/local/bin/waystone ]]; then
    msg_error "No Waystone installation found!"
    exit 1
  fi

  if check_for_gh_release "waystone" "bochlab/waystone"; then
    CLEAN_INSTALL=1 fetch_and_deploy_gh_release "waystone" "bochlab/waystone" "prebuild" "latest" "/opt/waystone" "waystone_linux_$(arch_resolve "amd64" "arm64").tar.gz"

    msg_info "Updating Waystone"
    install -m 0755 /opt/waystone/waystone /usr/local/bin/waystone.new
    mv -f /usr/local/bin/waystone.new /usr/local/bin/waystone
    install -m 0644 /opt/waystone/deploy/systemd/waystone.service /etc/systemd/system/waystone.service
    systemctl daemon-reload
    safe_service_restart "waystone"
    msg_ok "Updated Waystone"
  fi
  exit
}

start
build_container
description

msg_ok "Completed Successfully!\n"
echo -e "${CREATING}${GN}${APP} setup has been successfully initialized!${CL}"
echo -e "${INFO}${YW}Access it using the following URL:${CL}"
echo -e "${GATEWAY}${BGN}http://${IP}:8080${CL}"
echo -e "${INFO}${YW}Find the setup key in /etc/waystone/waystone.env inside the container.${CL}"
