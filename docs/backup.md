# Backup and restore

## Back up

For SQLite, run the command for your installation on the computer where you want the backup. Waystone can keep running. For [PostgreSQL](#postgresql), use its own tools.

**Keep the file private.** It holds everyone’s links, password hashes and sign-in sessions. The container commands below create a new private folder each time. Never redirect a backup to an existing file. The shell empties it even if the backup fails.

**Docker**

```sh
dir=$(mktemp -d ./waystone-backup.XXXXXXXX) &&
  (umask 077 && docker exec waystone /waystone backup - > "$dir/backup.partial") &&
  mv "$dir/backup.partial" "$dir/waystone-backup.db" &&
  wc -c "$dir/waystone-backup.db"
```

**Docker Compose**, in the folder with `compose.yaml`

```sh
dir=$(mktemp -d ./waystone-backup.XXXXXXXX) &&
  (umask 077 && docker compose exec -T waystone /waystone backup - > "$dir/backup.partial") &&
  mv "$dir/backup.partial" "$dir/waystone-backup.db" &&
  wc -c "$dir/waystone-backup.db"
```

**Kubernetes**

```sh
dir=$(mktemp -d ./waystone-backup.XXXXXXXX) &&
  (umask 077 && kubectl -n waystone exec deployment/waystone -- /waystone backup - > "$dir/backup.partial") &&
  mv "$dir/backup.partial" "$dir/waystone-backup.db" &&
  wc -c "$dir/waystone-backup.db"
```

**Proxmox or Debian**, as root inside the container

```sh
WAYSTONE_DATA=/var/lib/waystone waystone backup /root/waystone-backup.db
```

Then copy the file to another machine. For example, on the Proxmox host, fetch it from container 105 into a fresh folder.

```sh
dir=$(mktemp -d ./waystone-backup.XXXXXXXX) &&
  pct pull 105 /root/waystone-backup.db "$dir/waystone-backup.db"
```

**Standalone**, with the same data folder as your server

```sh
WAYSTONE_DATA="$HOME/.waystone" ./waystone backup waystone-backup.db
```

For Docker, Compose and Kubernetes, compare the byte count printed by Waystone with the last line, which also gives the file path. If they differ, the command fails or only a `.partial` file exists, keep the previous backup and retry in a new folder. Test a restore on a separate installation before deleting older copies.

- **Choose a new filename** for every standalone or Debian backup. Waystone refuses to overwrite a file.
- **Save your settings too.** The backup does not include `.env`, `/etc/waystone/waystone.env`, Helm values or secrets.
- **Back up before you upgrade.** To go back to an older version, you need the backup you made with it.
- **On Windows**, run the Docker and Kubernetes commands in WSL. PowerShell before 7.4 damages a file saved with `>`.

## Restore

Replace `waystone-backup.db` in the commands below with the path to your verified backup.

A restore replaces everything, including passwords, sessions and API tokens. These steps keep your current data in a folder called `old-` and a number, so you can still go back.

To move to another server, install Waystone there first. Start it once, skip the setup page and restore into it.

### Docker

With Compose, use `container=$(docker compose ps -q waystone)` as the first line.

```sh
container=waystone
docker stop "$container"
docker run --rm -i --volumes-from "$container" alpine:3.25 sh -ec '
  old=/data/old-$(date +%s)
  mkdir "$old"
  mv /data/waystone.db* "$old"
  cat > /data/waystone.db
  chmod 600 /data/waystone.db
  chown 65532:65532 /data/waystone.db' < waystone-backup.db
docker start "$container"
```

### Proxmox or Debian

Run this as root inside the container.

```sh
systemctl stop waystone
old=/var/lib/waystone/old-$(date +%s)
mkdir -m 700 "$old"
mv /var/lib/waystone/waystone.db* "$old"
install -o waystone -g waystone -m 600 /root/waystone-backup.db /var/lib/waystone/waystone.db
systemctl start waystone
```

### Kubernetes

If Flux or Argo CD manages Waystone, pause it first. Otherwise it starts Waystone again during the restore.

1. Stop Waystone and start a small helper that can write to its volume. If you set `persistence.existingClaim`, use that name for `claimName`.

   ```sh
   kubectl -n waystone scale deployment/waystone --replicas=0
   kubectl -n waystone wait --for=delete pod -l app.kubernetes.io/name=waystone --timeout=120s
   kubectl -n waystone apply -f - <<'EOF'
   apiVersion: v1
   kind: Pod
   metadata:
     name: waystone-restore
   spec:
     securityContext:
       runAsNonRoot: true
       runAsUser: 65532
       runAsGroup: 65532
       fsGroup: 65532
       seccompProfile: {type: RuntimeDefault}
     containers:
       - name: files
         image: alpine:3.25
         command: [sleep, "3600"]
         securityContext:
           allowPrivilegeEscalation: false
           capabilities: {drop: [ALL]}
         volumeMounts: [{name: data, mountPath: /data}]
     volumes:
       - name: data
         persistentVolumeClaim: {claimName: waystone}
   EOF
   kubectl -n waystone wait --for=condition=Ready pod/waystone-restore --timeout=120s
   ```

2. Copy the backup into the volume.

   ```sh
   kubectl -n waystone exec -i waystone-restore -- sh -ec '
     old=/data/waystone/old-$(date +%s)
     mkdir "$old"
     mv /data/waystone/waystone.db* "$old"
     cat > /data/waystone/waystone.db
     chmod 600 /data/waystone/waystone.db' < waystone-backup.db
   ```

3. Remove the helper and start Waystone.

   ```sh
   kubectl -n waystone delete pod waystone-restore
   kubectl -n waystone scale deployment/waystone --replicas=1
   ```

### Standalone

Stop Waystone. Move `waystone.db` and any `waystone.db-wal` and `waystone.db-shm` files out of the data folder. Copy the backup into the folder as `waystone.db` and start Waystone.

### Check the result

Sign in and open one of your shortcuts. If you see the setup page, Waystone did not find the restored file. When everything works, you can delete the `old-` folder.

**Going back to an older version?** Restore the backup you made with that version, then [start that version](deployment.md#go-back-to-an-older-version). An older Waystone refuses to open a newer database.

## PostgreSQL

Back up with PostgreSQL’s own tools or your operator’s backups. These commands expect your connection settings in `PGHOST`, `PGUSER` and a [password file](https://www.postgresql.org/docs/current/libpq-pgpass.html).

```sh
pg_dump -Fc -f waystone.dump waystone
```

Restore into a new, empty database. Then point `WAYSTONE_DATABASE_URL` at it and restart Waystone.

```sh
createdb waystone_restored
pg_restore --exit-on-error --no-owner --no-acl -d waystone_restored waystone.dump
```

## Import and export

An export moves shortcuts between installations as a JSON or YAML file. It is not a backup. It leaves out accounts, passwords, visit counts and [discovered](discovery.md) shortcuts.

![Import and export page with buttons for JSON and YAML downloads and a file to import](assets/transfer.webp)

1. On the old server, open **Import & export** and choose **Export JSON** or **Export YAML**. A large directory downloads as several numbered files. Keep them all.
2. On the new server, choose the file and select **Preview file**. The preview changes nothing.
3. Select **Confirm import**. Import numbered files in order.

For compatibility, the `uses` fields in new files are always zero. Older exports can contain real visit counts. Import ignores them.

An administrator exports providers, shared shortcuts and their own personal ones. Everyone else exports only their own. If anything in a file conflicts with an existing shortcut, Waystone imports nothing from that file.

You can also write a file by hand.

```yaml
version: 2
providers:
  - key: git
    name: GitHub
    icon: github
    template: "https://github.com/search?q={q}"
    enabled: true
shortcuts:
  - provider: go
    keyword: docs
    name: Internal docs
    url: "https://docs.example.com/search?q={q}"
    aliases: [manual]
    category: Work
    tags: [reference]
    personal: false
```

Add an `icon` with an [icon ID](https://waystone.bochlab.dev/api/list-icons/), or leave it out and Waystone picks one.

### Switch between SQLite and PostgreSQL

Changing `WAYSTONE_DATABASE_URL` alone starts an empty Waystone. It does not move anything.

1. [Back up](#back-up) and ask everyone to stop making changes.
2. As the owner, export everything. Ask every other person to export their own shortcuts. Administrators choose **Only my personal shortcuts**.
3. Start Waystone with the new database, finish setup and import the owner’s file.
4. [Create the accounts](accounts.md#add-people) again. Each person signs in and imports their own file.
5. Create new API tokens. Keep the old database until everything works.
