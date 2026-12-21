# Run Waystone in a Proxmox LXC

Create a fresh **unprivileged Debian 13** container with 1 vCPU, 512 MiB RAM and 2 GiB disk. Leave nesting off. The native systemd service runs as a dedicated user. The same installer works on a Debian host.

## Install Waystone

Run these commands as root **inside the guest**. Keep access private until setup is complete. The example uses the Linux AMD64 archive. On a 64-bit ARM machine, change `amd64` to `arm64`.

```sh
set -e
apt-get update
apt-get install -y ca-certificates curl
cd "$(mktemp -d)"
base=https://github.com/Bochlab/waystone/releases/download/v0.1.0
archive=waystone_linux_amd64.tar.gz
curl -fSLO "$base/$archive"
curl -fSLO "$base/checksums.txt"
awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --check --strict -
tar --no-same-owner -xzf "$archive"
```

Review the [installer](../deploy/install.sh) and [service](../deploy/systemd/waystone.service), then run the following commands from the same directory.

```sh
bash deploy/install.sh
systemctl status waystone --no-pager
/usr/local/bin/waystone healthcheck
grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env
```

Use the key to create your administrator. To reach the setup page through the Proxmox host, run `ssh -N -L 8080:GUEST_IP:8080 USER@PROXMOX_HOST` on your workstation and open <http://127.0.0.1:8080>. Restrict direct access to port 8080 with your firewall.

For a shared service, configure [HTTPS and the public origin](deployment.md#network-access). Set `WAYSTONE_BASE_URL` in `/etc/waystone/waystone.env` and run `systemctl restart waystone`.

## Updates and data

[Back up](backup.md#standalone-systemd-and-kubernetes) the SQLite directory `/var/lib/waystone` and the root-only environment file `/etc/waystone/waystone.env` before updating.

Run `/usr/local/sbin/waystone-update` to fetch the latest release or pass a tag such as `v0.1.0`. The updater checks the archive against the release’s SHA-256 checksum, installs the executable and restarts the service. Use a systemd drop-in for custom settings. Each update replaces the unit file.

Run `journalctl -u waystone -n 50 --no-pager` to troubleshoot. Restore the matching backup when rolling back a database migration.

## Community Scripts

The [Community Scripts helper](../deploy/proxmox/) is a submission draft. Use the installer above until the helper is available upstream.
