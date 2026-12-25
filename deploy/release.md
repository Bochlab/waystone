# Waystone

Turn browser address-bar keywords into shortcuts and searches.

Extract this archive and start Waystone from its folder.

**Linux or macOS**

```sh
WAYSTONE_DATA="$HOME/.waystone" ./waystone
```

**Windows PowerShell**

```powershell
$env:WAYSTONE_DATA = Join-Path $env:LOCALAPPDATA 'Waystone'
.\waystone.exe
```

Open <http://localhost:8080>, create an administrator and follow **Browser setup**.

To run Waystone as a service on Debian, run `bash deploy/install.sh` as root. It shows how to read your setup key.

**Upgrading?** Back up first with `waystone backup waystone-backup.db`. To go back to an older version, you need the backup you made with it.

[Install and upgrade](https://waystone.bochlab.dev/docs/deployment/) · [Connect your browser](https://waystone.bochlab.dev/docs/browser/) · [Backup and restore](https://waystone.bochlab.dev/docs/backup/)
