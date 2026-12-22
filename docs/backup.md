# Backup, restore and migration

A **database backup** preserves users, password hashes, token digests, sessions, settings, favorites and usage counts. A **JSON or YAML export** moves directory entries between installations. Keep backups private and encrypted. Store a copy of the running version or commit, environment configuration and OIDC secrets separately. Theme and sound settings live in the browser.

## SQLite

Stop Waystone before taking a file copy. Save the entire data directory, including any write-ahead log and shared-memory files. Keep SQLite on storage with local filesystem locking. See [SQLite’s guidance on safe copies](https://www.sqlite.org/howtocorrupt.html).

### Docker

The README’s plain Docker command uses container `waystone` and volume `waystone-data`. With Compose, obtain the actual names first from the project directory.

```sh
container=$(docker compose ps -q waystone)
volume=$(docker inspect "$container" --format '{{range .Mounts}}{{if eq .Destination "/data"}}{{.Name}}{{end}}{{end}}')
```

For the plain Docker command set `container=waystone` and `volume=waystone-data`. Confirm the names with `docker volume inspect "$volume"` before proceeding. Run from a private backup directory outside the checkout.

```sh
umask 077
archive="waystone-$(date +%Y%m%d-%H%M%S).tgz"
helper=alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
docker pull "$helper"
docker stop "$container"
docker run --rm --network none -v "$volume:/data:ro" "$helper" tar -C /data -czf - . > "$archive"
docker start "$container"
tar -tzf "$archive"
```

Verify the archive contains `waystone.db`. If the backup fails, restart the original container and troubleshoot before upgrading. Use a **new** volume for a restore test. Use the original container’s exact image for this test.

```sh
image=$(docker inspect "$container" --format '{{.Image}}')
restored=$(docker volume create)
docker run --rm --network none -i -v "$restored:/data" "$helper" tar -C /data -xzf - < "$archive"
docker run -d --name waystone-restore -p 127.0.0.1:8081:8080 -v "$restored:/data" "$image"
```

Open <http://127.0.0.1:8081>, sign in with a local account and check a known redirect. A setup wizard means the expected data did not load. Stop the test and check volume selection and ownership. For cutover, stop the original instance, restore the environment and select the verified volume. Compose can use an [external named volume](https://docs.docker.com/engine/storage/volumes/). Retain the old volume until you have verified the new instance.

### Standalone, systemd and Kubernetes

Stop the process or service. Copy `WAYSTONE_DATA` (default `./data`, or `/var/lib/waystone` for the installer) with permissions preserved. Restore into an empty directory owned by the service user. The installer’s configuration lives in `/etc/waystone/waystone.env`. Restart the service and run the health check.

On Kubernetes, pause any GitOps reconciliation, scale the Deployment to zero and wait for its pod to terminate before a volume snapshot or file copy. Restore to a new PVC and set `persistence.existingClaim`. The chart uses the `waystone` subdirectory on the claim. Keep one replica.

## PostgreSQL

Use [PostgreSQL’s dump and restore tools](https://www.postgresql.org/docs/current/backup-dump.html) or your operator’s managed backups. Configure libpq connection settings and a private password file. The example assumes the database is called `waystone`, the connecting role owns its schema and it can create a new database. Use a client compatible with your server version.

```sh
umask 077
pg_dump -Fc -f waystone.dump waystone
createdb waystone_restored
pg_restore --exit-on-error --no-owner --no-acl -d waystone_restored waystone.dump
```

Test a separate process with `WAYSTONE_DATABASE_URL` pointing at the restored database. Stop writes before the final dump and cutover. For CloudNativePG, create a separate recovered cluster, wait for readiness, then change the Secret reference in Helm. Restoring an old backup may make old sessions and tokens valid again. Revoke credentials as needed.

## Upgrades and changing engines

Check [release support](support.md) and the [upgrade guide](deployment.md#health-and-upgrades).

At startup Waystone checks `schema_versions` and runs pending schema changes in a transaction. A newer schema stops an older executable from starting. Back up before upgrades. To roll back, restore the matching database and previous executable together.

Schema version 5 adds account suspension. Existing users start active. Version 6 replaces the provider-only shortcut index with one that also orders directory pages. Allow space and startup time for an index build on large installations. Restoring an older backup also restores its previous access state. Review suspended accounts and revoke obsolete credentials before reconnecting users.

Schema version 7 records when the default `go` provider has been used so a later [directory import](#portable-directory-files) cannot silently change its search destination. The migration marks an existing `go` provider as used if it already has a positive visit count.

Waystone v0.4.0 adds an `icon` text column to shortcuts and providers in schema version 8 on SQLite and PostgreSQL. Existing rows get an empty identifier for automatic matching. Only manual selections store an icon ID. Ownership, favorites and counters stay intact. Keep the pre-upgrade backup for rollback, since an older executable will refuse schema 8.

Rehearse on a separate copy. Sign in as an administrator and a regular user, compare shortcut IDs, aliases, favorites and counts, and check that a personal override still takes priority only for its owner. Test rollback independently with the original version and another restore of the pre-upgrade backup. The release workflow rehearses this with synthetic data on both engines. Keep your own tested backup.

To switch between SQLite and PostgreSQL, use directory exports. A connection URL alone does not migrate data.

1. Pause edits on the old instance, including automated writes. Back up its database and configuration.
2. Before switching, have the owner and each user with personal links export their directories. Verify that the files contain the expected entries.
3. Configure a separate empty database and complete setup. As the new owner, import the old owner’s file once to restore providers, shared links and the owner’s personal links.
4. Recreate accounts and let each user import their own file. Each additional administrator’s export also includes the shared directory. In a copy, set `providers` to `[]` and keep only shortcuts with `personal: true` so shared entries do not conflict.
5. Reissue tokens, review access settings and verify redirects before resuming writes. Keep the old database for rollback. Reapply per-user favorites on shared entries as needed.

### Local username conflicts

Starting with v0.2.2, local usernames match the same way on SQLite and PostgreSQL. Earlier PostgreSQL installations using a Turkish or Azerbaijani locale could accept both `INDIGO` and `indigo`. If two local names would now match, Waystone stops the upgrade and rolls back the migration. SSO accounts are unaffected.

To check for conflicts in PostgreSQL, run this read-only query before upgrading.

```sql
SELECT lower(replace(username, 'I', 'i')) AS login,
       array_agg(username ORDER BY username) AS accounts
FROM users
WHERE password_hash IS NOT NULL
GROUP BY 1 HAVING count(*) > 1;
```

If it returns rows, stop Waystone and back up the database. Have the database administrator rename the conflicting local accounts to distinct usernames in `users`. Keep their IDs and password hashes intact so each person retains their shortcuts and access. Repeat the check before restarting.

## Portable directory files

Exports omit [discovered entries](discovery.md), including unavailable ones. Restore manual links first, then re-enable discovery with the same annotations or labels. Keep a database backup to preserve favorites and usage counts for discovered links.

Open **Import & export → Example import files** to copy a working YAML or JSON file for one personal shortcut.

An administrator exports providers, shared shortcuts and their own personal shortcuts. A regular user exports personal entries only. Favorite flags reflect the exporting account. Personal entries belong to the importing account. IDs are regenerated and counters start at zero for new entries. File contents may expose internal URLs, so review them before sharing.

The dashboard exports version 2 to keep [manual icon selections](shortcuts.md#choose-an-icon). The optional `icon` field takes a [bundled ID](api.md#icons) on providers and shortcuts. Omit it or leave it empty for automatic matching. To move to an older installation, check **Legacy version 1 (omit icon selections)**. Both versions work with JSON, YAML and import previews. The [REST endpoint](api.md#endpoints) still defaults to version 1.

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
    icon: generic-books
    url: "https://docs.example.com/search?q={q}"
    aliases: [manual]
    category: Work
    tags: [reference]
    personal: false
    favorite: true
```

A single JSON object with the same fields also works. Use one document and only recognized fields. Providers must already exist or be included in the same administrator import. Each provider key can appear only once, even with different capitalization. Conflicting keys, keywords or aliases roll back the entire file. The seeded `go` provider can be configured during import only while unused and unchanged. The first successful navigation protects it immediately, even while the visit count is zero. Previews and misses leave it available. A matching configured default is reused. For an intentional change, review the search destination in **Providers** first.

For a configured `go` provider, version 1 preserves its current icon when the other settings match. Version 2 also checks the icon. A different selection causes a conflict, including during preview.

Each import accepts up to 10,000 combined entries and **1 MiB after JSON encoding**, including the `data` wrapper. Each account can have 1,000 personal shortcuts. One export and one import or preview can run at the same time. If a transfer is busy, wait for it to finish and try again.

For a large transfer, back up the target first. **Export JSON** or **Export YAML** downloads one file when it fits. Otherwise Waystone warns before download and offers numbered files in the selected version from a single snapshot. Save every part from that set. Leaving the page or changing the export version clears the prepared downloads. Export again to prepare a new set. Providers precede the shortcuts that need them. A regular user’s target providers must already exist.

On the target, sign in as the intended owner. Select each file in order and choose **Preview file**. Review the counts and fix any reported conflict. Preview makes no changes. **Confirm import** checks again and commits that file. If a later part fails, earlier files remain imported. Resume at the failed file after correcting the problem, or restore your backup to undo the whole transfer. Splitting does not bypass account quotas. For a complete restore, including accounts above the personal limit, use a database backup.

## Recover the local owner

Anyone with direct database access can reset the installation owner’s password. Restrict access to the host, volume, database credentials and container consoles. [Back up first](#sqlite) and verify which installation you are targeting. Use a private interactive terminal without session recording. Pause other administrative changes.

**Confirming the reset signs the owner out everywhere and revokes all owner API tokens, including MCP tokens.** Other users, roles, shortcuts, favorites and counts remain intact. Only the original local owner on a password-protected instance can be recovered. For open mode use **Authentication → Require sign-in**. For SSO problems check the identity provider.

Use the same version and database settings as the server. The command refuses missing databases and incompatible schema versions. Enter a new password twice when prompted, at least 12 characters and at most 1,024 bytes. Input is hidden. Never pass a password as an argument, environment variable or HTTP request.

| Install | Command |
| --- | --- |
| Standalone SQLite | `WAYSTONE_DATA=/path/to/data ./waystone recover-owner` as the service user |
| Docker | `docker exec -it waystone /waystone recover-owner` |
| Compose | `docker compose exec waystone /waystone recover-owner` |
| Proxmox or Debian installer with default SQLite | In the guest as root, run `runuser -u waystone -- env WAYSTONE_DATA=/var/lib/waystone /usr/local/bin/waystone recover-owner` |
| Kubernetes | `kubectl -n waystone exec -it deployment/waystone -- /waystone recover-owner` using the actual namespace and Deployment |

For PostgreSQL, the container commands inherit the configured connection. For standalone or systemd, supply the existing `WAYSTONE_DATABASE_URL` through your service’s private environment or secret manager. Do not copy connection strings into history. The command uses no HTTP or MCP endpoint and requires no restart.

Sign in with the original username. Check a personal favorite and a known redirect, then issue replacement tokens and update affected integrations. Restoring an older backup can undo the reset and revocations.
