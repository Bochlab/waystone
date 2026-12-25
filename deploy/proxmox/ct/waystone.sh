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
var_arm64="${var_arm64:-yes}"
var_unprivileged="${var_unprivileged:-1}"

header_info "$APP"
variables
color
catch_errors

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

function update_script() {
  header_info
  check_container_storage
  check_container_resources

  if [[ ! -d /opt/waystone || ! -x /usr/local/bin/waystone ]]; then
    msg_error "No Waystone installation found!"
    exit 1
  fi

  if check_for_gh_release "waystone" "bochlab/waystone"; then
    fetch_waystone

    msg_info "Updating Waystone"
    install -m 0755 /opt/waystone/waystone /usr/local/bin/waystone.new
    mv -f /usr/local/bin/waystone.new /usr/local/bin/waystone
    bash /opt/waystone/deploy/systemd/install-service.sh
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
echo -e "${INFO}${YW}Show the setup key with${CL} pct exec ${CTID} -- grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env"
