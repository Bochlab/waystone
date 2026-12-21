# Install and upgrade Waystone

## Docker from source

From a checkout, run the [Compose example](../compose.yaml). It builds the UI and server inside Docker. The final image contains the Waystone executable, a CA certificate bundle and notices.

```sh
docker compose up -d --build --wait
```

Visit <http://127.0.0.1:8080>. Complete setup and add the **go** provider from Browser setup. To deploy on a remote machine, use an SSH tunnel or a local HTTPS reverse proxy. Compose binds to loopback by default.

Prefer a plain Docker command? Build once, then run the image.

```sh
docker build -t waystone:local .
docker run -d --name waystone --restart unless-stopped \
  -p 127.0.0.1:8080:8080 -v waystone-data:/data waystone:local
```

The image runs as UID/GID 65532. A new named volume inherits the image's directory ownership. For a bind mount, create a dedicated writable directory for that user with mode `0700`. Compose uses its own project-scoped volume. Switching between the examples without reusing your existing volume starts a separate installation.

### Configuration

Defaults work for a private installation. For Compose, place selected settings in a private `.env` beside `compose.yaml` and run `docker compose up -d` to recreate the container. Standalone users can set environment variables in the service manager. Keep credentials out of Git and shell history.

| Variable | Default or purpose |
| --- | --- |
| `WAYSTONE_ADDR` | Standalone listener, default `:8080`. For local-only use choose `127.0.0.1:8080`. |
| `WAYSTONE_DATA` | SQLite directory, default `data` under the working directory. Docker uses `/data`. |
| `WAYSTONE_SETUP_KEY` | Optional first-run key. Set a random value before allowing other people to reach the setup page. |
| `WAYSTONE_BASE_URL` | Public origin, e.g. `https://go.example.com`. Include the scheme and any nonstandard port. Use a dedicated hostname without a path prefix. |
| `WAYSTONE_DATABASE_URL` | Optional PostgreSQL URL. An empty value selects SQLite. |
| `WAYSTONE_OIDC_ISSUER`, `WAYSTONE_OIDC_CLIENT_ID`, `WAYSTONE_OIDC_CLIENT_SECRET` | Set all three and the public origin for [OIDC sign-in](authentik.md). |
| `WAYSTONE_MCP` | Set to `true` to expose the authenticated MCP endpoint. Disabled by default. |
| `WAYSTONE_BIND` | Compose only. Host IP for publishing port 8080, default `127.0.0.1`. |
| `WAYSTONE_IMAGE` | Compose only. Local build tag, default `waystone:local`. |

Use a dedicated PostgreSQL database and an owner allowed to create tables and indexes. For example, configure `postgresql://waystone:PASSWORD@db.example.com:5432/waystone?sslmode=verify-full` with a URL-encoded password and trusted server certificate. From Docker use a reachable database hostname. The container's `localhost` points to itself. Changing the URL selects a database and does not transfer records. Back up before switching.

### Network access

The first visitor can claim a fresh instance unless you limit network access or supply a setup key. Use local password protection for shared installations. Anyone who can reach an installation with open editing can manage its data.

Configure HTTPS before sharing Waystone. Preserve the browser's public `Host` header, including any nonstandard port. Forward all paths and query strings unchanged, including `/s/`, `/api/`, `/auth/` and optional `/mcp`. Avoid logging search terms, tokens and callback parameters on the proxy. Keep redirect responses uncached. Set `WAYSTONE_BASE_URL` to match the public origin for secure session cookies. If your proxy runs in a second container, use a shared Docker network and the internal service address `http://waystone:8080`.

## Standalone

Build from source with Node.js 24, npm and the Go toolchain declared in [go.mod](../go.mod). The server embeds the production UI. The notice script collects the linked Go modules’ licenses alongside the UI credits. The binary serves them at `/licenses.txt`. You can copy the resulting executable alone to the target machine.

```sh
(cd web && npm ci && npm run build)
deploy/notices.sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o waystone .
WAYSTONE_ADDR=127.0.0.1:8080 WAYSTONE_DATA="$HOME/.waystone" ./waystone
```

On Linux with systemd, follow the [Debian installation guide](proxmox.md) for the non-root service. On macOS run the binary from Terminal. On Windows, run `waystone.exe` from PowerShell with a writable data directory.

```powershell
$env:WAYSTONE_ADDR = '127.0.0.1:8080'
$env:WAYSTONE_DATA = Join-Path $env:LOCALAPPDATA 'Waystone'
.\waystone.exe
```

For cross-compilation, add the target `GOOS` and `GOARCH` environment variables to the build command. The release workflow targets Linux, macOS (`darwin`) and Windows, each for `amd64` and `arm64`.

## Health and upgrades

- `GET /healthz` checks the HTTP server. `GET /readyz` also checks the database. The built-in `waystone healthcheck` uses the configured listener. Use `docker compose exec waystone /waystone healthcheck` or run `/usr/local/bin/waystone healthcheck` with the same listener settings as the service.
- Inspect logs with `docker compose logs --tail=50 waystone` or `journalctl -u waystone`.
- Back up data and configuration before an upgrade. Run one application instance per database. Schema upgrades run automatically at startup.
- For source builds, update to a reviewed revision and run `docker compose up -d --build --wait` again. For standalone deployments, stop the old server, replace the executable and restart it with the same configuration.
- Keep the previous binary and a matching backup together for rollback. Never delete the data volume as part of an upgrade. In particular, `docker compose down -v` removes it.

## Published packages

Use the source path above until the first release is published. After a version is available, choose a matching tag from [GitHub Releases](https://github.com/bochlab/waystone/releases). Linux and macOS use `.tar.gz` archives. Windows uses `.zip`. Verify the downloaded file against the same release's `checksums.txt` before extracting it. For example, on Linux AMD64 use `sha256sum --check --ignore-missing checksums.txt` in a fresh directory containing only that archive and checksum file.

A published multi-platform image can run in one command. Replace the example version with the desired published version.

```sh
docker run -d --name waystone --restart unless-stopped -p 127.0.0.1:8080:8080 -v waystone-data:/data ghcr.io/bochlab/waystone:0.1.0
```

To test source packaging locally, run `deploy/test-docker.sh waystone:local` after building the image. With the UI built, Helm and GoReleaser installed, and an origin remote configured, run `goreleaser release --snapshot --clean --skip=publish`. The chart is written under `dist/` and archives and checksums under `dist/release/`. No tag or publication is needed for this check.

The [release workflow](../.github/workflows/release.yml) runs only on a published Git tag matching `vMAJOR.MINOR.PATCH`. It checks the application before uploading release assets and pushing the versioned and latest images. For the first public release, verify GHCR package visibility and anonymous pulls from a separate environment.
