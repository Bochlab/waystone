<p align="center">
  <img src="docs/assets/banner.webp" alt="Waystone" width="100%">
</p>

<h1 align="center">Self-hosted shortcuts for your address bar</h1>

<p align="center">
  <a href="#quick-start"><strong>Quick start</strong></a> ·
  <a href="https://waystone.bochlab.dev/docs/">Docs</a> ·
  <a href="https://github.com/Bochlab/waystone/releases/latest">Releases</a> ·
  <a href="docs/browser.md">Browser setup</a> ·
  <a href="docs/api.md">API &amp; MCP</a>
</p>

<p align="center">
  <a href="https://github.com/Bochlab/waystone/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Bochlab/waystone?color=3974d3"></a>
  <a href="https://github.com/Bochlab/waystone/actions/workflows/ci.yml"><img alt="CI status" src="https://github.com/Bochlab/waystone/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-63e6c4"></a>
</p>

Type <kbd>go</kbd> <kbd>Space</kbd> <kbd>photos</kbd> <kbd>Enter</kbd> to open Immich. Type `git kubernetes` to search GitHub. When a service moves, change its address once and everyone’s shortcut keeps working.

Waystone uses the site search built into Chrome, Edge, Firefox and Brave. Add each provider to your browser once. New shortcuts and aliases work immediately, without an extension or special DNS. One Go executable includes the interface and SQLite.

![Waystone’s Materia dashboard previewing the shared go pics alias, with favorites, providers and frequently used shortcuts](docs/assets/dashboard.webp)

The commands below follow this checkout. For the latest published release, use the [online quick start](https://waystone.bochlab.dev/docs/#quick-start).

## Quick start

### Docker

```sh
docker run -d --name waystone --restart unless-stopped --read-only --cap-drop ALL --security-opt no-new-privileges -p 127.0.0.1:8080:8080 -v waystone-data:/data ghcr.io/bochlab/waystone:0.10.1
```

Open **[localhost:8080](http://localhost:8080)** on the Docker host. The named volume keeps your data across upgrades. For a shared server, [protect setup and configure HTTPS](docs/deployment.md#network-access).

### Proxmox VE

[Review the Bochlab helper](docs/proxmox.md#quick-install), then run this in the **Proxmox node shell as root**.

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/Bochlab/waystone/v0.10.1/deploy/proxmox.sh)"
```

Confirm `Bochlab/waystone` in the Community Scripts wizard. Choose **Default Install** for an unprivileged Debian 13 LXC or **Advanced Install** to customize it. Open the URL at the end and run the displayed command to read your setup key.

Other options include [Docker Compose](docs/deployment.md#docker-compose), a [standalone binary](docs/deployment.md#standalone) and [Kubernetes with Helm](docs/kubernetes.md).

### Open your first shortcut

1. Create an administrator and choose **New shortcut**.
2. Keep provider `go`. Enter keyword `photos`, name `Immich` and your photo server’s URL. For a public example, use `https://immich.app`.
3. In **Browser setup**, copy the name, shortcut and URL into [your browser’s site search settings](docs/browser.md).
4. Type `go` in the address bar, press Space, type `photos` and press Enter. Chrome, Edge and Brave also support Tab.

## What can I type?

| Address bar | Set up in Waystone | Result |
| --- | --- | --- |
| `go nas` | Shortcut `nas` → `https://nas.example.net` | Open your NAS |
| `go files` | Alias of `nas` | Open the same NAS |
| `go potos` | Save `photos` under the default `go` provider and sign in | [Open the suggested `go photos` or add `potos`](docs/shortcuts.md#unknown-keywords) |
| `go repo bochlab waystone` | Shortcut `repo` → `https://github.com/{1}/{2}` | Open a repository |
| `git kubernetes` | Enable the GitHub provider template | Search GitHub |
| `yt home automation` | Enable the YouTube provider template | Search YouTube |
| `wiki backups` | Provider `wiki` → `https://wiki.example.net/search?q={q}` | Search your wiki |

The first word selects a [provider](docs/shortcuts.md). Pick from 50 optional templates or add your own. Your personal keywords take precedence over shared ones. The default `go` provider keeps misses local. Other providers can send unmatched searches to a URL you choose.

Search your directory by name, tag or alias. Star favorites, group links by category and see usage counts without storing a search history. [Choose an icon](docs/shortcuts.md#choose-an-icon) from over 150 application logos and 19 generic symbols, or let Waystone match one locally. All icons work offline.

Use local accounts, allow anonymous shared redirects or sign in with [your OIDC provider](docs/sso.md).

## Let services add their own shortcuts

Turn on [automatic discovery](docs/discovery.md) and add a keyword to a Docker service or Kubernetes route. Waystone can reuse a Homepage link or infer the address from a simple Ingress, HTTPRoute or Traefik rule. Only services you mark appear in the shared directory.

For example, add these labels to a Compose service to make `go photos` follow it.

```yaml
labels:
  waystone.keyword: photos
  waystone.name: Immich
  waystone.url: https://photos.example.com
```

## Add links from scripts or AI clients

The [REST API](docs/api.md#rest-quick-start) lets scripts create and update shortcuts. For AI clients, [enable MCP](docs/api.md#optional-mcp-server), then open **API tokens & MCP** in Waystone. Create a **Read/write** token for the example below and copy the configuration for Codex, Claude Code or Copilot. Try a request like this.

> Add a personal shortcut for `go photos` pointing to `https://photos.example.com/`. Use the Immich icon. Preview the destination before I use it.

Browse the [REST endpoints](https://waystone.bochlab.dev/api/) and [MCP tools](https://waystone.bochlab.dev/api/mcp/) for copyable requests and example responses. Choose **Read-only** (the default in the dashboard) for integrations that only list, search or preview. **Read/write** follows the account’s permissions. A regular user can manage personal links. An administrator can also manage shared links and providers.

## Two themes

Materia offers six window colors and optional sound effects. Modern has light and dark modes. Preferences stay in your browser.

![Modern light shortcut directory showing search, categories, favorites and usage counts](docs/assets/modern.webp)

<details>
<summary>Modern dark, mobile, browser setup, guides, API and MCP screenshots</summary>

![Modern dark dashboard previewing the destination of go pics](docs/assets/dark.webp)

<img src="docs/assets/mobile.webp" alt="Mobile Materia dashboard with an optional browser setup tip" width="320">
<img src="docs/assets/mobile-modern.webp" alt="Modern shortcut directory on a phone" width="320">

![Browser setup with copyable search provider settings](docs/assets/browser.webp)

![Popular search providers with category filters and template search](docs/assets/providers.webp)

![API tokens and copyable Claude Code configuration in Modern light](docs/assets/mcp.webp)

![Browser setup guide with documentation search and grouped navigation](docs/assets/guides.webp)

![REST reference for previewing a shortcut, with query parameters, a curl request and the JSON response](docs/assets/api-reference.webp)

![MCP reference with all nine tools, arguments and a JSON-RPC example for resolve_shortcut](docs/assets/mcp-reference.webp)

</details>

## Documentation

| Guide | Topics |
| --- | --- |
| [Browser setup](docs/browser.md) | Chrome, Edge, Firefox, Brave and Workspace policies |
| [Shortcuts and providers](docs/shortcuts.md) | Keywords, aliases, search templates and fallback behavior |
| [Installation and upgrades](docs/deployment.md) | Docker, Compose, standalone binaries, PostgreSQL and HTTPS |
| [Verify a release](SECURITY.md#verify-a-release) | Check the origin of a download or Docker image with GitHub attestations |
| [Proxmox VE](docs/proxmox.md) | One-command LXC wizard and manual Debian installation |
| [Kubernetes](docs/kubernetes.md) | Helm, persistent storage, Ingress, Gateway API and PostgreSQL |
| [Automatic discovery](docs/discovery.md) | Docker labels, Kubernetes annotations, Homepage and Traefik |
| [Single sign-on](docs/sso.md) | OpenID Connect with Keycloak, Authentik and other providers |
| [Backup and migration](docs/backup.md) | SQLite, PostgreSQL, JSON and YAML |
| [REST API and MCP](docs/api.md) | Tokens, curl examples, Codex, Claude Code and Copilot |

## Community

[Contribute](CONTRIBUTING.md) · [Report a bug or request a feature](https://github.com/Bochlab/waystone/issues/new/choose) · [Report a security issue privately](SECURITY.md)

Waystone is a [Bochlab](https://github.com/Bochlab) project released under the [MIT license](LICENSE). Thanks to [Materia UI](https://github.com/bruceblay/materia-ui) and [shadcn/ui](https://ui.shadcn.com/). [Third-party notices](web/public/licenses.txt).
