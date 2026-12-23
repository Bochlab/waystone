# Install and upgrade Waystone

Choose [Docker Compose](#docker-compose) for a service, the [single Docker command](../README.md#quick-start) for a quick start or a [standalone binary](#standalone) for a machine without Docker. See the separate [Proxmox](proxmox.md) and [Kubernetes](kubernetes.md) guides for those environments.

## Docker Compose

Download [compose.yaml](../compose.yaml) into a new directory. Compose pulls the pinned image for Linux AMD64 or ARM64 and creates a persistent volume.

```sh
mkdir waystone && cd waystone
curl -fSLO https://github.com/Bochlab/waystone/releases/latest/download/compose.yaml
docker compose up -d --wait
```

Open <http://127.0.0.1:8080>, create an administrator and follow [Browser setup](browser.md). Compose binds to loopback by default. To complete setup on a remote server, forward the port over SSH or configure a local HTTPS reverse proxy.

The image runs as UID/GID 65532. A new named volume inherits the image's directory ownership. For a bind mount, create a dedicated writable directory for that user with mode `0700`. Compose uses its own project-scoped volume. Switching between the examples without reusing your existing volume starts a separate installation.

## Build the Docker image

If a pull from `ghcr.io` fails, Docker can build the tagged source directly from GitHub. Go and Node.js run inside the build containers.

```sh
docker build --build-arg VERSION=0.10.0 -t waystone:0.10.0 https://github.com/Bochlab/waystone.git#v0.10.0
```

For a new installation, run the image locally and open [localhost:8080](http://localhost:8080).

```sh
docker run -d --name waystone --restart unless-stopped --read-only --cap-drop ALL --security-opt no-new-privileges -p 127.0.0.1:8080:8080 -v waystone-data:/data waystone:0.10.0
```

For Compose, skip `docker run`. Set `WAYSTONE_IMAGE=waystone:0.10.0` in the `.env` file beside `compose.yaml` and run `docker compose up -d --wait`.

## Configuration

For Compose, place settings supported by [compose.yaml](../compose.yaml) in a private `.env` beside it and run `docker compose up -d` to recreate the container. Standalone users can set environment variables in the service manager. Keep credentials out of Git and shell history.

The base Compose file leaves all discovery variables out of the container, even if you add them to `.env`. For Docker, use the [discovery override](discovery.md#docker-compose) to add the proxy and set `WAYSTONE_DOCKER_URL`. For Kubernetes, use the [Helm discovery values](discovery.md#kubernetes) to configure namespaces, route types and permissions.

| Variable | Default or purpose |
| --- | --- |
| `WAYSTONE_ADDR` | The standalone binary defaults to `127.0.0.1:8080`. Docker and the supplied systemd service set `:8080` inside the container or guest. |
| `WAYSTONE_DATA` | SQLite directory, default `data` under the working directory. Docker uses `/data`. |
| `WAYSTONE_SETUP_KEY` | Optional first-run key. Set a random value before allowing other people to reach the setup page. |
| `WAYSTONE_BASE_URL` | Public origin, e.g. `https://go.example.com`. Include the scheme and any nonstandard port. Use a dedicated hostname without a path prefix. |
| `WAYSTONE_ALLOWED_HOSTS` | Additional exact DNS names, e.g. `waystone,links.example.com`. Omit schemes, ports, paths and wildcards. |
| `WAYSTONE_TRUSTED_PROXIES` | Comma-separated proxy CIDRs for sign-in limits. Empty by default. |
| `WAYSTONE_DATABASE_URL` | Optional PostgreSQL URL. An empty value selects SQLite. |
| `WAYSTONE_OIDC_ISSUER`, `WAYSTONE_OIDC_CLIENT_ID`, `WAYSTONE_OIDC_CLIENT_SECRET` | Set all three and the public origin for [OIDC sign-in](sso.md). |
| `WAYSTONE_METRICS` | Set to `true` for administrator-only [operational metrics](https://waystone.bochlab.dev/api/get-metrics/). Disabled by default. |
| `WAYSTONE_MCP` | Set to `true` to expose the authenticated MCP endpoint. Disabled by default. |
| `WAYSTONE_KUBERNETES_NAMESPACES` | Comma-separated namespace names to enable [in-cluster discovery](discovery.md#kubernetes). |
| `WAYSTONE_KUBERNETES_RESOURCES` | Comma-separated route types in the selected namespaces. Defaults to `ingresses`. Also accepts `httproutes` and `ingressroutes`. |
| `WAYSTONE_DOCKER_URL` | Origin of a restricted [Docker proxy](discovery.md#docker-compose). Unset by default. |
| `WAYSTONE_BIND` | Compose only. Host IP for publishing port 8080, default `127.0.0.1`. |
| `WAYSTONE_IMAGE` | Compose only. Override the pinned image, for example `ghcr.io/bochlab/waystone:0.10.0`. |

Use a dedicated PostgreSQL database and an owner allowed to create tables and indexes. Allow up to eight connections per server. Waystone opens one read connection and one write connection at startup. For example, configure `postgresql://waystone:PASSWORD@db.example.com:5432/waystone?sslmode=verify-full` with a URL-encoded password and trusted server certificate. From Docker use a reachable database hostname. The container's `localhost` points to itself. Changing the URL selects a database and does not transfer records. Back up before switching.

## Network access

The first visitor can claim a fresh instance unless you limit network access or supply a random `WAYSTONE_SETUP_KEY`. Use password protection for shared installations. Open editing gives anyone with access the owner's permissions. Loopback limits network exposure but local programs and browsers can still reach the service.

Waystone accepts `localhost`, IP addresses, the host in `WAYSTONE_BASE_URL` and any additional names in `WAYSTONE_ALLOWED_HOSTS`. An unknown host returns HTTP 421, including before setup. Set the public origin **before upgrading** if you use a DNS name. Standalone installations that need a remote listener must set `WAYSTONE_ADDR` explicitly. Restrict access with a firewall or proxy.

Configure HTTPS before sharing Waystone. Preserve the browser's public `Host` header, including any nonstandard port. Forward all paths and query strings unchanged, including `/s/`, `/api/`, `/auth/` and optional `/mcp`. Avoid logging search terms, tokens and callback parameters on the proxy. Keep redirect responses uncached. Set `WAYSTONE_BASE_URL` to match the public origin for secure session cookies. If your proxy runs in a second container, use a shared Docker network and the internal service address `http://waystone:8080`.

### Sign-in limits behind a proxy

Waystone limits local sign-ins by client network, by username and by the combination of both. Setup and single sign-on have separate network limits. Each IPv4 address or IPv6 /64 shares a network allowance.

By default Waystone uses the direct connection address, so people behind a proxy share a limit. If the proxy appends the connecting client's IP to `X-Forwarded-For` or overwrites it with that IP, list **only the actual proxy addresses**. For a single proxy, an example is `WAYSTONE_TRUSTED_PROXIES=192.0.2.5/32`.

Waystone walks the chain from the right until it reaches an untrusted address. Forwarded headers never change which hostnames Waystone accepts. Leave the setting empty if you cannot verify who writes the header.

## Standalone

Download an archive and `checksums.txt` from the [same release](https://github.com/Bochlab/waystone/releases/latest). Choose `amd64` for Intel and AMD processors or `arm64` for Apple silicon and 64-bit ARM. Linux and macOS (`darwin`) use `.tar.gz`. Windows uses `.zip`.

Verify the archive before extracting it. For example, in a fresh Linux directory with just the archive and checksums, run `sha256sum --check --ignore-missing checksums.txt` and confirm that your filename reports `OK`. On macOS compare `shasum -a 256 ARCHIVE` with the matching line. On Windows use `Get-FileHash ARCHIVE -Algorithm SHA256`.

Run from the extracted directory. The executable includes the web interface and serves license notices at `/licenses.txt`.

**Linux and macOS**

```sh
WAYSTONE_ADDR=127.0.0.1:8080 WAYSTONE_DATA="$HOME/.waystone" ./waystone
```

**Windows PowerShell**

```powershell
$env:WAYSTONE_ADDR = '127.0.0.1:8080'
$env:WAYSTONE_DATA = Join-Path $env:LOCALAPPDATA 'Waystone'
.\waystone.exe
```

For a non-root systemd service on Debian, use the [Debian installer](proxmox.md#install-waystone).

Lost the only administrator password? Follow [local owner recovery](backup.md#recover-the-local-owner).

## Health and upgrades

Read the [release notes](https://github.com/Bochlab/waystone/releases/latest) and [verify the release](https://github.com/Bochlab/waystone/blob/main/SECURITY.md#verify-a-release) before upgrading.

- `GET /healthz` checks the HTTP server. `GET /readyz` also checks the database. Run `docker compose exec waystone /waystone healthcheck` or `./waystone healthcheck` with the server’s listener settings.
- Check logs with `docker compose logs --tail=50 waystone` or `journalctl -u waystone`. Waystone records failed sign-ins and summarizes throttled local sign-ins at most once a minute. These events omit client addresses and submitted usernames. Changes to accounts, tokens and administrator-managed catalog entries use internal IDs and omit credentials and shortcut destinations.
- [Back up](backup.md) the database and configuration before upgrading. Run one instance per database. Schema migrations run automatically at startup. Keep the [matching backup and binary](backup.md#upgrades-and-changing-engines) for rollback. On PostgreSQL with a Turkish or Azerbaijani locale, [check for conflicting usernames](backup.md#local-username-conflicts) first.
- With Compose, set `WAYSTONE_IMAGE` in `.env` to the full new image reference, then run `docker compose pull && docker compose up -d --wait`. If you enabled [Docker discovery](discovery.md#docker-compose), include both `-f` options in each command and keep `DOCKER_GID` set.
- For plain Docker, recreate the container with the original data volume and settings. Never run `docker compose down -v` during an upgrade. It removes the data volume.
- For standalone installations, stop the old process, replace the executable and restart with the same settings.

## Build from source

From a checkout, run `docker build -t waystone:local .` and then `WAYSTONE_IMAGE=waystone:local docker compose up -d --wait`. Rebuild the image after source changes.

To compile without Docker, install Node.js 26 LTS, npm and the Go toolchain from [go.mod](../go.mod). Build the web assets and collect third-party notices before compiling the executable.

```sh
(cd web && npm ci --ignore-scripts && npm run build)
scripts/notices.sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o waystone .
```
