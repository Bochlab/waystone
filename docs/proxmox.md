# Run Waystone in a Proxmox LXC

Use a fresh **unprivileged Debian 13** container with systemd, 1 vCPU, 512 MiB RAM, 2 GiB disk and an address reachable from your browser. Leave nesting off. All installation commands below run inside the guest unless explicitly labeled otherwise.

Waystone runs as its own user. The guest needs neither Docker nor a compiler. Keep access private during setup and serve credentials over HTTPS or a trusted tunnel.

## Install from source today

On a build machine with Docker and a Waystone checkout, build for the guest's architecture. Most Proxmox hosts use `linux/amd64`. Use `linux/arm64` for a compatible ARM guest.

```sh
docker build --platform linux/amd64 -t waystone:lxc .
container=$(docker create --platform linux/amd64 waystone:lxc)
docker cp "${container}:/waystone" ./waystone
docker rm "$container"
tar -czf waystone-install.tar.gz waystone deploy/install.sh deploy/update.sh deploy/systemd/waystone.service
```

If you already [built the binary](deployment.md#standalone) for Linux, just run the last command. Transfer the archive to `/root/waystone-install.tar.gz` in the guest. For example, from the Proxmox host with the archive in your current directory, replace `123` with the intended container ID.

```sh
pct push 123 waystone-install.tar.gz /root/waystone-install.tar.gz
```

Open the **guest console** as root. Use a private directory for the extracted files. Review [the installer](../deploy/install.sh) and [service unit](../deploy/systemd/waystone.service) before running them.

```sh
apt-get update
apt-get install -y ca-certificates curl
mkdir -p /root/waystone-install
cd /root/waystone-install
tar --no-same-owner -xzf /root/waystone-install.tar.gz
bash deploy/install.sh
systemctl status waystone --no-pager
/usr/local/bin/waystone healthcheck
grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env
```

Use the key to create an administrator. The default listener is port 8080. For a local-only setup through the Proxmox host, run `ssh -N -L 8080:GUEST_IP:8080 USER@PROXMOX_HOST` on your workstation and visit <http://127.0.0.1:8080>. Restrict direct guest access with your firewall. For shared use, place an HTTPS proxy in front of the guest and set `WAYSTONE_BASE_URL` in `/etc/waystone/waystone.env`.

## Updates and data

The service uses `/usr/local/bin/waystone` and stores its SQLite database in `/var/lib/waystone`. The root-only environment file is `/etc/waystone/waystone.env`. Restart with `systemctl restart waystone` after editing it. Check errors with `journalctl -u waystone -n 50 --no-pager`. Use a systemd drop-in for service overrides. Installation replaces the supplied unit.

Before an upgrade, back up the database and environment file. Stop the service before copying SQLite files. For a source update, build and transfer a fresh archive, extract it in a clean directory and run `bash deploy/install.sh` again. This preserves the existing environment and state.

After official releases are available, `/usr/local/sbin/waystone-update` fetches the latest Linux archive and verifies it against the release's SHA-256 checksum before installation. A tag argument such as `v0.1.0` selects a specific published version. The updater needs outbound HTTPS and curl. A checksum checks file integrity. Trust in the release still depends on the publishing account. Avoid downgrading a migrated database without restoring the matching backup.

For removal, disable and stop `waystone.service` before removing its executable, updater and unit. Keep `/etc/waystone` and `/var/lib/waystone` until you have verified a restore.

## Community Scripts draft

The [container script](../deploy/proxmox/ct/waystone.sh), [in-guest installer](../deploy/proxmox/install/waystone-install.sh) and [metadata](../deploy/proxmox/json/waystone.json) target the [DevScripts](https://github.com/community-scripts/DevScripts) layout and [shared engine](https://github.com/community-scripts/core). These files are a **future submission draft**. Use the independent installer above for now.

The [ProxmoxVE contribution guide](https://github.com/community-scripts/ProxmoxVE/blob/main/CONTRIBUTING.md) directs new applications to DevScripts. Its [pull request template](https://github.com/community-scripts/DevScripts/blob/main/.github/pull_request_template.md) asks for six months of history, 1,000 stars, active maintenance, published release archives and testing on a real host. Check the requirements again before submitting.

When eligible, review the current engine and scripts, copy the three files to the corresponding directories in a DevScripts fork, update the metadata and verify the entire creation and update flow on a disposable host. The framework loads external shell code with host privileges. Review the exact revisions before running it. Disclose AI assistance per the current template.

The independent installer was exercised on Proxmox VE 9.2.26 in an unprivileged Debian 13 guest with nesting disabled, including a reinstall and a working redirect. The Community Scripts pair has only been checked with shell tooling and a local fixture for framework functions. End-to-end upstream testing requires published release archives.
