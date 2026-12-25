# Install and upgrade

For one container on your own computer, use the [Quick start](../README.md#quick-start). There are separate guides for [Proxmox](proxmox.md) and [Kubernetes](kubernetes.md).

## Docker Compose

```sh
mkdir waystone && cd waystone
curl -fSLO https://github.com/Bochlab/waystone/releases/latest/download/compose.yaml
docker compose up -d --wait
```

Open <http://localhost:8080>, create an administrator and [connect your browser](browser.md). At this point only the computer that runs Docker can open Waystone. See [Use it from other computers](#use-it-from-other-computers).

Put your settings in a file called `.env` beside `compose.yaml` and run `docker compose up -d --wait` again. The files work on 64-bit Intel, AMD and ARM machines.

## Upgrade

[Back up first](backup.md) and read the [release notes](https://github.com/Bochlab/waystone/releases/latest). Your browsers need no changes.

**Docker Compose.** Download the new `compose.yaml` over the old one and start it. If you changed that file yourself, only update the version in its `image` line.

```sh
curl -fSLO https://github.com/Bochlab/waystone/releases/latest/download/compose.yaml
docker compose up -d --wait
```

**Docker.** Remove the container and create it again. Your data stays in the `waystone-data` volume. If you added your own options to `docker run`, add them again.

```sh
docker pull ghcr.io/bochlab/waystone:0.13.0
docker rm -f waystone
docker run -d --name waystone --restart unless-stopped --read-only --cap-drop ALL --security-opt no-new-privileges -p 127.0.0.1:8080:8080 -v waystone-data:/data ghcr.io/bochlab/waystone:0.13.0
```

**Never run `docker compose down -v`.** It deletes your data.

**Other installs.** See [Proxmox and Debian](proxmox.md#update) or [Kubernetes](kubernetes.md#upgrade). For a [standalone](#standalone) program, stop it, replace the file and start it again.

### Go back to an older version

You need the backup you made with that version.

1. Install the old version. With Compose, set `WAYSTONE_IMAGE=ghcr.io/bochlab/waystone:X.Y.Z` in `.env` and run `docker compose up -d`. On Debian, run `waystone-update vX.Y.Z`. In a container made by the Proxmox command, use the commands under [Install on Debian](proxmox.md#install-on-debian) with the old version number. Waystone may stop with an error now, because your data is newer.
2. [Restore the backup](backup.md#restore).

## Use it from other computers

The first person to open a new Waystone becomes its owner. So choose a setup key before you let other computers in.

This example uses [Caddy](https://caddyserver.com/docs/automatic-https) for HTTPS. It needs a domain name that points to your server, with ports 80 and 443 reachable from the internet. If you already run a reverse proxy, forward everything to port 8080 and pass on the original `Host` header.

1. Save this as `caddy.yaml` beside `compose.yaml`.

   ```yaml
   services:
     caddy:
       image: caddy:2
       restart: unless-stopped
       command: caddy reverse-proxy --from go.example.com --to waystone:8080
       ports: ["80:80", "443:443"]
       volumes: ["caddy-data:/data"]
   volumes:
     caddy-data:
   ```

2. Add this to `.env`. Use your own domain and a long random key.

   ```dotenv
   COMPOSE_FILE=compose.yaml:caddy.yaml
   WAYSTONE_BASE_URL=https://go.example.com
   WAYSTONE_SETUP_KEY=replace-with-a-long-random-key
   ```

3. Run `docker compose up -d --wait`, open your domain and enter the key.

**At home without a domain name?** Set `WAYSTONE_BIND` to your server’s own address, such as `192.168.1.20`, and set a setup key. Then open `http://192.168.1.20:8080`. Passwords travel unencrypted this way, so only do this on a network you trust.

If Waystone answers with error 421, it does not know the name you typed. Set `WAYSTONE_BASE_URL` or add the name to `WAYSTONE_ALLOWED_HOSTS`.

## Settings

With Compose these go in `.env`. On Proxmox and Debian they go in `/etc/waystone/waystone.env`. Restart Waystone after a change.

| Setting | What it does |
| --- | --- |
| `WAYSTONE_BASE_URL` | The address people use, such as `https://go.example.com`. Set it whenever you use a name instead of an IP address. |
| `WAYSTONE_SETUP_KEY` | A key that the first visitor must enter to create the owner account. |
| `WAYSTONE_BIND` | Compose only. The address on your server that accepts connections. The default, `127.0.0.1`, allows only the server itself. |
| `WAYSTONE_MCP` | Set to `true` to [connect AI clients](api.md#optional-mcp-server). |
| `WAYSTONE_OIDC_ISSUER`, `WAYSTONE_OIDC_CLIENT_ID`, `WAYSTONE_OIDC_CLIENT_SECRET` | [Single sign-on](sso.md). |
| `WAYSTONE_OIDC_ADMIN_GROUP` | People in this group are [administrators](sso.md#choose-who-is-an-administrator). |

### Other settings

| Setting | What it does |
| --- | --- |
| `WAYSTONE_ADDR` | Where the program listens. The default is `127.0.0.1:8080`, or port 8080 on every address in the image and the Debian service. |
| `WAYSTONE_DATA` | Folder for the SQLite database. The default is `data` in the current folder, or `/data` in the image. |
| `WAYSTONE_DATABASE_URL` | Use [PostgreSQL](#postgresql) instead of SQLite. |
| `WAYSTONE_ALLOWED_HOSTS` | More names people may use, separated by commas. Leave out `https://` and the port. |
| `WAYSTONE_TRUSTED_PROXIES` | [Address of your reverse proxy](#sign-in-limits-behind-a-proxy). |
| `WAYSTONE_METRICS` | Set to `true` for [usage and timing numbers](https://waystone.bochlab.dev/api/get-metrics/). |
| `WAYSTONE_IMAGE` | Compose only. Use a different image or version. |
| `WAYSTONE_DOCKER_URL` | [Docker discovery](discovery.md#docker-compose). Its extra Compose file sets this for you. |
| `WAYSTONE_KUBERNETES_NAMESPACES`, `WAYSTONE_KUBERNETES_RESOURCES` | [Kubernetes discovery](discovery.md#kubernetes). The Helm chart sets these for you. |

### Sign-in limits behind a proxy

Waystone slows down repeated wrong passwords from the same address and for the same username. A browser where you signed in with your password before keeps its own attempts, so other people’s mistakes do not lock you out there. Behind a reverse proxy, everyone seems to come from the proxy and shares one limit. To fix that, set `WAYSTONE_TRUSTED_PROXIES` to the proxy’s own address, such as `172.18.0.5/32`. Use this only if the proxy adds the visitor’s address to `X-Forwarded-For`. List only your proxy, or visitors can get around the limit.

## PostgreSQL

SQLite is built in and is enough for most homes. To use PostgreSQL, create an empty database and a user that owns it, then set the address.

```dotenv
WAYSTONE_DATABASE_URL=postgresql://waystone:PASSWORD@db.example.com:5432/waystone?sslmode=verify-full
```

In Docker, `localhost` means the Waystone container, so use the database server’s name. If you already have shortcuts, [move them over](backup.md#switch-between-sqlite-and-postgresql) with an export. Run only one Waystone per database.

## Standalone

Waystone is a single program for Linux, macOS and Windows. Download it from the [latest release](https://github.com/Bochlab/waystone/releases/latest). Choose `amd64` for Intel and AMD or `arm64` for Apple silicon and other ARM machines. macOS files are called `darwin`. You can [check the download](https://github.com/Bochlab/waystone/blob/main/SECURITY.md#verify-a-release) before you unpack it.

**Linux and macOS**

```sh
WAYSTONE_DATA="$HOME/.waystone" ./waystone
```

**Windows PowerShell**

```powershell
$env:WAYSTONE_DATA = Join-Path $env:LOCALAPPDATA 'Waystone'
.\waystone.exe
```

Open <http://localhost:8080>. To run it as a service on Debian, use the [Debian installer](proxmox.md#install-on-debian).

## If something goes wrong

**Look at the log**

```sh
docker compose logs --tail=50 waystone
```

Use `docker logs --tail=50 waystone` without Compose, or `journalctl -u waystone -n 50` on Proxmox and Debian.

**Check that it runs.** `/healthz` answers when Waystone is up. `/readyz` also checks the database. You can use either for monitoring.

**Asking for help?** Open **Settings → Diagnostics** and copy the summary. It contains no shortcuts, names or addresses.
