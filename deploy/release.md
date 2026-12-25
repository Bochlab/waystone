# Waystone

Turn browser address-bar keywords into shortcuts and searches.

Extract this archive in a writable directory. For a private first start, run the command for your platform.

**Linux or macOS**

```sh
WAYSTONE_ADDR=127.0.0.1:8080 WAYSTONE_DATA="$HOME/.waystone" ./waystone
```

**Windows PowerShell**

```powershell
$env:WAYSTONE_ADDR = '127.0.0.1:8080'
$env:WAYSTONE_DATA = Join-Path $env:LOCALAPPDATA 'Waystone'
.\waystone.exe
```

Open <http://127.0.0.1:8080>, create an administrator and add a shortcut. Under **Browser setup**, copy the `go` provider into your browser's site search settings. Enter `go`, press Space, enter the shortcut keyword and press Enter. Chrome, Edge and Brave also support Tab.

For a Debian systemd installation, review and run `bash deploy/install.sh` as root. Read the setup key in `/etc/waystone/waystone.env`. The service uses a separate data directory at `/var/lib/waystone`.

Keep the first run private. Use HTTPS before sharing access.

**Upgrading to v0.11.0?** Back up your database and configuration first. On startup it upgrades the database to schema 11, directly from v0.4.1 or newer. Everyone stays signed in, but each browser needs one more sign-in within a week. Keep the same public origin and provider keys to reuse your browser shortcuts. Existing API tokens keep their access. To roll back, restore the matching pre-upgrade database, configuration and executable together.

[Deployment guide](https://github.com/bochlab/waystone/blob/main/docs/deployment.md) · [Browser setup](https://github.com/bochlab/waystone/blob/main/docs/browser.md) · [Backups](https://github.com/bochlab/waystone/blob/main/docs/backup.md)
