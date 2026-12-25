#!/usr/bin/env bash
# Try the Proxmox helper in a temporary container on a Proxmox server. See CONTRIBUTING.md.
#   scripts/test-proxmox.sh root@pve.example.com         the published version, as the guide installs it
#   scripts/test-proxmox.sh root@pve.example.com local   this checkout. Build ./waystone first.
# shellcheck disable=SC2029 # The paths and the mode are meant to expand here.
set -euo pipefail

cd "$(dirname "$0")/.."
host=${1:?Name a Proxmox server, such as root@pve.example.com} mode=${2:-published}
work=$(ssh "$host" mktemp -d /tmp/waystone-check.XXXXXX)
trap 'ssh "$host" rm -rf -- "$work"' EXIT

if [[ $mode == local ]]; then
  # The server offers this checkout to its container as if it were the latest release.
  tmp=$(mktemp -d)
  trap 'rm -rf -- "$tmp"; ssh "$host" rm -rf -- "$work"' EXIT
  files=$tmp/files/download/v99.0.0 archive=waystone_linux_amd64.tar.gz
  mkdir -p "$files"
  cp -r deploy/proxmox "$tmp/files/scripts"
  cp deploy/proxmox.sh "$tmp/files/"
  tar -czf "$files/$archive" waystone LICENSE deploy/install.sh deploy/update.sh deploy/systemd
  (cd "$files" && sha256sum "$archive" >checksums.txt)
  cat >"$tmp/files/server.py" <<'EOF'
import http.server, sys

class Handler(http.server.SimpleHTTPRequestHandler):
    def do_HEAD(self):
        self.send_response(302 if self.path == '/latest' else 200)
        self.send_header('Location', '/tag/v99.0.0')
        self.end_headers()

server = http.server.ThreadingHTTPServer((sys.argv[1], 0), Handler)
with open('port', 'w') as port:
    port.write(str(server.server_port))
server.serve_forever()
EOF
  tar -C "$tmp" -cz files | ssh "$host" tar -xz --no-same-owner -C "$work"
fi

# Keep the script in a file: commands such as pct exec would read it from standard input.
ssh "$host" "cat >$work/check.sh" <<'EOF'
set -euo pipefail
cd "$(dirname "$0")"
export TERM=xterm COMMUNITY_SCRIPTS_ALLOW_UNOFFICIAL=1 mode=default
name=waystone-check-$RANDOM
# A high number, so that nobody who creates a container meanwhile gets the same one.
id=$((90000 + RANDOM % 9000))
server=
container() { pct list | awk -v name="$name" '$NF == name { print $1 }'; }
clean_up() {
  [[ -z $server ]] || kill "$server" 2>/dev/null || true
  # Only ever remove the container that this run created.
  id=$(container)
  if [[ -n $id ]]; then
    pct stop "$id" 2>/dev/null || true
    pct destroy "$id" --purge
  fi
  # The wizard caches its title here.
  find /usr/local/community-scripts/headers -type f -newer check.sh -delete 2>/dev/null || true
}
trap clean_up EXIT
trap 'exit 1' HUP INT TERM

if [[ $1 == local ]]; then
  address=$(ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p')
  (cd files && exec python3 server.py "$address" >/dev/null 2>&1) &
  server=$!
  for _ in {1..20}; do [[ -s files/port ]] && break; sleep 0.2; done
  base=http://$address:$(<files/port)
  sed -i "s#https://github.com/Bochlab/waystone/releases#$base#; s#'=https'#'=http'#" \
    files/scripts/ct/waystone.sh files/scripts/install/waystone-install.sh
  sed "s#^export COMMUNITY_SCRIPTS_URL=.*#export COMMUNITY_SCRIPTS_URL=$base/scripts#" files/proxmox.sh >proxmox.sh
else
  # Use the command that people copy from the website.
  url=$(curl -fsSL https://waystone.bochlab.dev/docs/proxmox/ |
    grep -o 'https://raw.githubusercontent.com/Bochlab/waystone/[^)&]*/deploy/proxmox.sh' | sort -u)
  echo "$url"
  curl -fsSL -o proxmox.sh "$url"
fi

# Use the storage saved for Community Scripts, or the first one that fits. Otherwise the wizard asks.
storage() {
  local saved
  saved=$(sed -n "s/^var_$2_storage=//p" /usr/local/community-scripts/default.vars 2>/dev/null || true)
  echo "${saved:-$(pvesm status --content "$1" --enabled | awk 'NR == 2 { print $1 }')}"
}

echo "Creating container $id ($name) with $(pveversion | cut -d/ -f1,2)"
var_container_storage=$(storage rootdir container) var_template_storage=$(storage vztmpl template) \
  var_ctid=$id var_hostname=$name timeout 600 script -qec 'bash proxmox.sh' install.log >/dev/null </dev/null ||
  { tail -n 30 install.log; exit 1; }
id=$(container)
in_guest() {
  timeout 300 pct exec "$id" -- env PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin HOME=/root TERM=xterm "$@" </dev/null
}

cat >app.sh <<'APP'
set -euo pipefail
cd /root
call() { curl -fsS -b jar -c jar -H 'Content-Type: application/json' "$@"; }
for _ in {1..20}; do curl -fsS -o /dev/null localhost:8080/readyz 2>/dev/null && break; sleep 0.5; done
if [[ $1 == setup ]]; then
  key=$(sed -n 's/^WAYSTONE_SETUP_KEY=//p' /etc/waystone/waystone.env)
  call -d '{"username":"owner","password":"example password","setupKey":"'"$key"'"}' localhost:8080/api/setup
  call -o /dev/null -d '{"keyword":"photos","name":"Photos","url":"https://photos.example.com/"}' localhost:8080/api/shortcuts
fi
[[ $(call -o /dev/null -w '%{redirect_url}' 'localhost:8080/s/go?q=photos') == https://photos.example.com/ ]]
echo "$1: Waystone $(waystone version) opens the shortcut"
APP
pct push "$id" app.sh /root/app.sh
in_guest bash /root/app.sh setup
in_guest env WAYSTONE_DATA=/var/lib/waystone waystone backup /root/waystone-backup.db
pct pull "$id" /root/waystone-backup.db waystone-backup.db

update() {
  in_guest bash -c 'echo 0.0.1 >/root/.waystone' # Pretend that an older version is installed.
  in_guest env PHS_SILENT=1 update >update.log 2>&1
}
if [[ $1 == local ]]; then
  archive=files/download/v99.0.0/waystone_linux_amd64.tar.gz
  cp "$archive" good.tar.gz
  echo damaged >>"$archive"
  if update || ! grep -q 'does not match its checksum' update.log; then
    tail -n 30 update.log
    echo "A damaged download was not refused." >&2
    exit 1
  fi
  mv good.tar.gz "$archive"
  in_guest bash /root/app.sh refused
fi
update || { tail -n 30 update.log; exit 1; }
in_guest bash /root/app.sh updated
pct reboot "$id"
sleep 3
in_guest bash /root/app.sh restarted
echo "The Proxmox helper works."
EOF
ssh "$host" bash "$work/check.sh" "$mode"
