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

Keep the first run private. Use HTTPS before sharing access. Before upgrading, back up your database and configuration. Waystone v0.4.1 uses the same database schema as v0.4.0 (schema 8). To roll back, restore the pre-upgrade database with the previous executable.

[Deployment guide](https://github.com/bochlab/waystone/blob/main/docs/deployment.md) · [Browser setup](https://github.com/bochlab/waystone/blob/main/docs/browser.md) · [Backups](https://github.com/bochlab/waystone/blob/main/docs/backup.md)
