# Proxmox VE

## Quick install

In Proxmox, open **Node → Shell** and run this as root. It creates a new Debian container with Waystone in it.

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/Bochlab/waystone/v0.14.3/deploy/proxmox.sh)"
```

The command uses the Community Scripts wizard with scripts from Bochlab, so it shows an **Unofficial Source** notice. Check that it names `Bochlab/waystone`, then choose **Continue**. You can read the [launcher](../deploy/proxmox.sh) and the [scripts](../deploy/proxmox/) first.

The first time you use Community Scripts, the wizard also asks to send them data about the installation. **No** works just as well.

![Community Scripts menu with Default Install selected](assets/proxmox.webp)

- **Default Install** uses 1 CPU core, 512 MB of memory, a 2 GB disk and an automatic IP address on `vmbr0`.
- **Advanced Install** lets you choose these yourself, for example a fixed IP address or a VLAN.

### Finish setup

1. The wizard ends with the address of Waystone and a command that shows the setup key. Run that command.
2. Open the address, enter the key and create an administrator.
3. [Connect your browser](browser.md).

Give the container a fixed address in your router, so your browser shortcuts keep working. To use a name such as `go.example.com`, set `WAYSTONE_BASE_URL=https://go.example.com` in `/etc/waystone/waystone.env` and run `systemctl restart waystone`. Use HTTPS through a [reverse proxy](deployment.md#use-it-from-other-computers) if you share Waystone with others.

## Update

[Back up first](backup.md). Then run one of these as root in the container’s console.

**Installed with the command above**

```sh
update
```

Choose **YES (Silent Mode)**. If a download is damaged, the update stops and your current version keeps running.

**Installed on Debian by hand**

```sh
waystone-update
```

The Debian updater checks the checksum. If you have signed in to github.com with the GitHub CLI, it also checks the release tag and workflow. Use GitHub CLI 2.68.0 or newer. If verification fails, the updater stops before replacing Waystone.

## Install on Debian

Use this for a Debian 13 machine or container that you already have. Run it there as root. For a 64-bit ARM machine, change `amd64` to `arm64`.

```sh
set -e
apt-get update
apt-get install -y ca-certificates curl
cd "$(mktemp -d)"
base=https://github.com/Bochlab/waystone/releases/download/v0.14.3
archive=waystone_linux_amd64.tar.gz
curl -fSLO "$base/$archive"
curl -fSLO "$base/checksums.txt"
awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --check --strict -
tar --no-same-owner -xzf "$archive"
bash deploy/install.sh
grep '^WAYSTONE_SETUP_KEY=' /etc/waystone/waystone.env
```

The [installer](../deploy/install.sh) sets up a [service](../deploy/systemd/waystone.service) with its own user. The last line shows the setup key. Open port 8080 on this machine and enter it.

## Files and logs

| What | Where |
| --- | --- |
| Database | `/var/lib/waystone` |
| Settings | `/etc/waystone/waystone.env` |
| Log | `journalctl -u waystone -n 50` |

An update replaces the service file. Use `systemctl edit waystone` for your own changes to it.

The service can write only to `/var/lib/waystone`. To keep the database in another folder, such as `/mnt/waystone`, set `WAYSTONE_DATA=/mnt/waystone` in the settings file. Then run `systemctl edit waystone` and add:

```ini
[Service]
ReadWritePaths=/mnt/waystone
```
