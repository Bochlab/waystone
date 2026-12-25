# Proxmox VE

## Quick install

Open **Node → Shell** in Proxmox VE. Run the command as root on the **host** to create a new container. For an existing Debian guest, use the [manual installer](#install-waystone).

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/Bochlab/waystone/v0.11.0/deploy/proxmox.sh)"
```

Bochlab maintains this helper independently of the Community Scripts catalog. The **Unofficial Source** prompt should name `Bochlab/waystone`. Review the [launcher](../deploy/proxmox.sh) and [installation scripts](../deploy/proxmox/) before choosing **Continue**. The command pins the helper scripts to a Waystone release and the Community Scripts engine to a commit. The installer downloads the latest stable Waystone binary.

![Community Scripts menu with Default Install selected and Advanced Install, User Defaults and Settings below it](assets/proxmox.webp)

- **Default Install** creates an unprivileged Debian 13 container with 1 vCPU, 512 MiB RAM and a 2 GiB disk. It uses DHCP on `vmbr0` and adds the `community-script`, `search` and `shortcuts` tags. Choose storage when prompted.
- **Advanced Install** lets you change the container ID, hostname, storage, resources, bridge, IP address, VLAN and tags. Choose this for a static IP or a network without DHCP. On an IPv4-only network, choose **None** for IPv6. Keep the container unprivileged.

### Finish setup

1. Wait for the wizard to print the Waystone URL and a command to read the setup key.
2. Run that command on the host. You can also open the **container console** and run `grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env`.
3. Open the displayed URL on a trusted network, enter the key and create an administrator. Follow [Browser setup](browser.md).

Use a DHCP reservation or a stable hostname so browser shortcuts survive address changes. To use a DNS name, set `WAYSTONE_BASE_URL` in `/etc/waystone/waystone.env`. For shared access, [configure HTTPS](deployment.md#network-access). Restart the service with `systemctl restart waystone`.

### Update a helper installation

If your helper was installed before v0.2.1, check `grep '^export COMMUNITY_SCRIPTS_URL=' /usr/bin/update` inside the guest. To pin an older Bochlab helper, change only `/Bochlab/waystone/main/deploy/proxmox` in that file to `/Bochlab/waystone/v0.11.0/deploy/proxmox`. Leave the Community Scripts engine URL intact.

[Back up the data](#updates-and-data), then run this inside the **container console** as root. Choose an update mode in the menu.

```sh
update
```

The command checks the latest Waystone release when you run it. It does not schedule unattended updates.

## Install Waystone

For a manual installation, use a fresh unprivileged Debian 13 container or a Debian host. The installer creates a dedicated systemd user. Allow 1 vCPU, 512 MiB RAM and 2 GiB disk space.

Run these commands as root **inside the guest**. Keep access private until setup is complete. The example uses the Linux AMD64 archive. On a 64-bit ARM machine, change `amd64` to `arm64`.

```sh
set -e
apt-get update
apt-get install -y ca-certificates curl
cd "$(mktemp -d)"
base=https://github.com/Bochlab/waystone/releases/download/v0.11.0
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

For a forgotten owner password use [local recovery in the guest](backup.md#recover-the-local-owner).

## Updates and data

[Back up](backup.md#standalone-systemd-and-kubernetes) the SQLite directory `/var/lib/waystone` and the root-only environment file `/etc/waystone/waystone.env` before updating.

For manual installations, run `/usr/local/sbin/waystone-update` to fetch the latest release or pass a release tag. The updater checks the archive against that release’s SHA-256 checksum before installation. With GitHub CLI (`gh`) available to root, the updated script also verifies the repository, release workflow and tag. A failed check stops the update. Without `gh`, it warns and continues with the checksum alone. For a first install or an older updater, [verify the archive manually](https://github.com/Bochlab/waystone/blob/main/SECURITY.md#verify-a-release) before extracting it.

The systemd service protects system files and kernel settings and uses private temporary and device directories. Keep persistent data under `/var/lib/waystone` or another writable data directory. Each update replaces the unit file. Use `systemctl edit waystone` for local changes.

If the service only needs to write to its default state directory, you can further restrict filesystem access with this drop-in. Check any custom data and certificate paths first.

```ini
[Service]
ProtectSystem=strict
ProtectHome=true
```

Restart with `systemctl restart waystone` and check `/usr/local/bin/waystone healthcheck`.

Run `journalctl -u waystone -n 50 --no-pager` to troubleshoot. Restore the matching backup when rolling back a database migration.
