#!/usr/bin/env bash
# Run the Proxmox helper on a real Proxmox VE in a throwaway virtual machine. See CONTRIBUTING.md.
#   scripts/test-proxmox.sh         the published version, exactly as the guide installs it
#   scripts/test-proxmox.sh local   this checkout. Build ./waystone first.
set -euo pipefail

cd "$(dirname "$0")/.."
mode=${1:-published} vm=
tmp=$(mktemp -d "${TMPDIR:-/var/tmp}/waystone-proxmox.XXXXXX")
trap '[[ -z $vm ]] || kill "$vm" 2>/dev/null || true; rm -rf -- "$tmp"' EXIT
port=$((20000 + RANDOM % 20000))

guest() {
  ssh -q -i "$tmp/key" -p "$port" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
    -o ConnectTimeout=5 root@127.0.0.1 "$@"
}
boot=
# Wait for a boot that we have not seen yet, so a machine that is still shutting down does not count.
wait_for_guest() {
  local now
  for _ in {1..90}; do
    now=$(guest cat /proc/sys/kernel/random/boot_id 2>/dev/null) || true
    if [[ -n $now && $now != "$boot" ]]; then boot=$now; return; fi
    sleep 2
  done
  echo "The virtual machine did not start." >&2
  return 1
}

echo "Starting a virtual machine"
curl -fsSL --retry 3 -o "$tmp/base.qcow2" https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-amd64.qcow2
qemu-img create -q -f qcow2 -F qcow2 -b base.qcow2 "$tmp/disk.qcow2" 30G
ssh-keygen -q -t ed25519 -N '' -f "$tmp/key"
cat >"$tmp/user-data" <<EOF
#cloud-config
hostname: pve-test
disable_root: false
users:
  - name: root
    ssh_authorized_keys: ["$(<"$tmp/key.pub")"]
EOF
echo 'instance-id: pve-test' >"$tmp/meta-data"
cloud-localds "$tmp/seed.iso" "$tmp/user-data" "$tmp/meta-data"
qemu-system-x86_64 -enable-kvm -cpu host -smp 4 -m 6144 -display none \
  -drive "file=$tmp/disk.qcow2,if=virtio,cache=unsafe" -drive "file=$tmp/seed.iso,if=virtio,format=raw" \
  -nic "user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:$port-:22" &
vm=$!
wait_for_guest

echo "Installing Proxmox VE. This takes a few minutes."
guest 'cat >setup.sh && bash setup.sh >setup.log 2>&1 || { tail -n 30 setup.log; exit 1; }' <<'EOF'
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
printf '127.0.0.1 localhost\n%s pve-test.example.com pve-test\n' "$(hostname -I | cut -d' ' -f1)" >/etc/hosts
key=/usr/share/keyrings/proxmox-archive-keyring.gpg
curl -fsSL --retry 3 -o "$key" https://enterprise.proxmox.com/debian/proxmox-archive-keyring-trixie.gpg
echo "deb [signed-by=$key] http://download.proxmox.com/debian/pve trixie pve-no-subscription" >/etc/apt/sources.list.d/pve.list
debconf-set-selections <<<'grub-pc grub-pc/install_devices multiselect /dev/vda'
apt-get update
apt-get install -y proxmox-ve postfix open-iscsi chrony dnsmasq </dev/null
rm -f /etc/apt/sources.list.d/pve-enterprise.sources
apt-get remove -y linux-image-cloud-amd64 'linux-image-6.12*'
EOF
guest 'systemd-run -q --on-active=1 reboot'
wait_for_guest
# Proxmox writes its own network file, so add a private bridge with DHCP after the restart.
guest 'bash -s' <<'EOF'
set -euo pipefail
systemctl start networking.service
cat >>/etc/network/interfaces <<'NET'

auto vmbr0
iface vmbr0 inet static
  address 10.77.0.1/24
  bridge-ports none
  bridge-stp off
  bridge-fd 0
  post-up echo 1 >/proc/sys/net/ipv4/ip_forward
  post-up iptables -t nat -A POSTROUTING -s 10.77.0.0/24 ! -o vmbr0 -j MASQUERADE
NET
ifreload -a
ip -4 addr show vmbr0 | grep -q 10.77.0.1
printf 'interface=vmbr0\nbind-dynamic\ndhcp-range=10.77.0.50,10.77.0.99,1h\n' >/etc/dnsmasq.d/vmbr0.conf
systemctl restart dnsmasq
EOF

launcher='curl -fsSL https://waystone.bochlab.dev/docs/proxmox/ | grep -o "https://raw.githubusercontent.com/Bochlab/waystone/[^)&]*/deploy/proxmox.sh" | head -n 1 | xargs curl -fsSL >proxmox.sh'
if [[ $mode == local ]]; then
  # Serve this checkout as if it were the latest release.
  files=$tmp/files/download/v99.0.0 archive=waystone_linux_amd64.tar.gz
  mkdir -p "$files"
  cp -r deploy/proxmox "$tmp/files/scripts"
  tar -czf "$files/$archive" waystone LICENSE deploy/install.sh deploy/update.sh deploy/systemd
  (cd "$files" && sha256sum "$archive" >checksums.txt)
  base=http://10.77.0.1:8000
  sed -i "s#https://github.com/Bochlab/waystone/releases#$base#; s#'=https'#'=http'#" \
    "$tmp/files/scripts/ct/waystone.sh" "$tmp/files/scripts/install/waystone-install.sh"
  sed "s#^export COMMUNITY_SCRIPTS_URL=.*#export COMMUNITY_SCRIPTS_URL=$base/scripts#" deploy/proxmox.sh >"$tmp/files/proxmox.sh"
  cat >"$tmp/files/server.py" <<'EOF'
import http.server

class Handler(http.server.SimpleHTTPRequestHandler):
    def do_HEAD(self):
        self.send_response(302 if self.path == '/latest' else 200)
        self.send_header('Location', '/tag/v99.0.0')
        self.end_headers()

http.server.ThreadingHTTPServer(('10.77.0.1', 8000), Handler).serve_forever()
EOF
  tar -C "$tmp" -cz files | guest tar -xz
  guest 'systemd-run -q --working-directory=/root/files python3 server.py'
  guest 'curl -fsS --retry 5 --retry-connrefused -o /dev/null http://10.77.0.1:8000/proxmox.sh'
  launcher='cp files/proxmox.sh .'
fi

echo "Installing Waystone with the $mode helper"
guest "$launcher; cat >check.sh; bash check.sh $mode" <<'EOF'
set -euo pipefail
export TERM=xterm COMMUNITY_SCRIPTS_ALLOW_UNOFFICIAL=1
grep '^export COMMUNITY_SCRIPTS_URL=' proxmox.sh
pveversion
for _ in {1..60}; do pvesm set local --content rootdir,vztmpl,iso,backup >/dev/null 2>&1 && break; sleep 1; done
# Answer the wizard's question about sending data to Community Scripts.
mkdir -p /usr/local/community-scripts
echo DIAGNOSTICS=no >/usr/local/community-scripts/diagnostics
mode=default timeout 600 script -qec 'bash proxmox.sh' install.log >/dev/null || { tail -n 30 install.log; exit 1; }
id=$(pct list | awk '$3 == "waystone" { print $1 }')
in_guest() { pct exec "$id" -- env PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin HOME=/root TERM=xterm "$@"; }

cat >app.sh <<'APP'
set -euo pipefail
cd /root
call() { curl -fsS -b jar -c jar -H 'Content-Type: application/json' "$@"; }
if [[ $1 == setup ]]; then
  key=$(sed -n 's/^WAYSTONE_SETUP_KEY=//p' /etc/waystone/waystone.env)
  call -d '{"username":"owner","password":"example password","setupKey":"'"$key"'"}' localhost:8080/api/setup
  call -o /dev/null -d '{"keyword":"photos","name":"Photos","url":"https://photos.example.com/"}' localhost:8080/api/shortcuts
fi
for _ in {1..20}; do curl -fsS -o /dev/null localhost:8080/readyz 2>/dev/null && break; sleep 0.5; done
[[ $(call -o /dev/null -w '%{redirect_url}' 'localhost:8080/s/go?q=photos') == https://photos.example.com/ ]]
echo "$1: Waystone $(waystone version) opens the shortcut"
APP
pct push "$id" app.sh /root/app.sh
in_guest bash app.sh setup
in_guest env WAYSTONE_DATA=/var/lib/waystone waystone backup /root/waystone-backup.db
pct pull "$id" /root/waystone-backup.db waystone-backup.db

update() {
  in_guest bash -c 'echo 0.0.1 >/root/.waystone' # Pretend that an older version is installed.
  timeout 300 pct exec "$id" -- env HOME=/root TERM=xterm PHS_SILENT=1 update >update.log 2>&1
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
  in_guest bash app.sh refused
fi
update || { tail -n 30 update.log; exit 1; }
in_guest bash app.sh updated
pct reboot "$id"
sleep 3
in_guest bash app.sh restarted
EOF
echo "The Proxmox helper works."
