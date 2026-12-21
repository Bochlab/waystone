<p align="center">
  <img src="docs/assets/banner.webp" alt="Waystone" width="100%">
</p>

<h1 align="center">Self-hosted shortcuts for your address bar</h1>

<p align="center">
  <a href="https://bochlab.github.io/waystone/"><strong>Try the demo</strong></a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="https://bochlab.github.io/waystone/docs/">Docs</a> ·
  <a href="https://github.com/Bochlab/waystone/releases/latest">Downloads</a> ·
  <a href="docs/browser.md">Browser setup</a> ·
  <a href="docs/api.md">API &amp; MCP</a>
</p>

<p align="center">
  <a href="https://github.com/Bochlab/waystone/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Bochlab/waystone?color=3974d3"></a>
  <a href="https://github.com/Bochlab/waystone/actions/workflows/ci.yml"><img alt="CI status" src="https://github.com/Bochlab/waystone/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-63e6c4"></a>
</p>

Type <kbd>go</kbd> <kbd>Space</kbd> <kbd>photos</kbd> <kbd>Enter</kbd> to open Immich. Type `git kubernetes` to search GitHub. When a service moves, change its address once and everyone’s shortcut keeps working.

Waystone uses the site search built into Chrome, Edge and Firefox. Add each provider to your browser once. New shortcuts and aliases work immediately, without an extension or special DNS. One Go executable includes the interface and SQLite.

![Waystone’s Materia dashboard with quick launch, favorites, providers and frequently used shortcuts](docs/assets/dashboard.webp)

## Quick start

Run the prebuilt Docker image or [build from source](docs/deployment.md#build-the-docker-image). The named volume keeps your data across restarts and upgrades.

```sh
docker run -d --name waystone --restart unless-stopped -p 127.0.0.1:8080:8080 -v waystone-data:/data ghcr.io/bochlab/waystone:0.1.0
```

1. Open **[localhost:8080](http://localhost:8080)** and create an administrator.
2. Choose **New shortcut**. Keep provider `go`, enter keyword `photos`, name `Immich` and the address of your photo server. Try `https://immich.app` for a public example.
3. In **Browser setup**, copy the name, shortcut and URL into [your browser’s site search settings](docs/browser.md).
4. In a new tab, type `go`, press Space or Tab, then type `photos` and press Enter.

This command listens on the Docker host’s loopback interface. For a shared server, [protect first-run setup and configure HTTPS](docs/deployment.md#network-access).

Prefer [Docker Compose](docs/deployment.md#docker-compose), a [standalone binary](docs/deployment.md#standalone), [Proxmox](docs/proxmox.md) or [Helm](docs/kubernetes.md)?

## What can I type?

| Address bar | Set up in Waystone | Result |
| --- | --- | --- |
| `go nas` | Shortcut `nas` → `https://nas.example.net` | Open your NAS |
| `go files` | Alias of `nas` | Open the same NAS |
| `go repo bochlab waystone` | Shortcut `repo` → `https://github.com/{1}/{2}` | Open a repository |
| `git kubernetes` | Enable the GitHub provider template | Search GitHub |
| `yt talos install` | Enable the YouTube provider template | Search YouTube |
| `wiki longhorn` | Provider `wiki` → `https://wiki.example.net/search?q={q}` | Search your wiki |

The first word selects a provider. Your personal keywords take precedence over shared ones. Unknown keywords show suggestions or go to a fallback search URL you choose. The default `go` provider keeps misses local.

Search your directory by name, tag or alias. Star favorites, group links by category and see usage counts without storing a search history. Use local accounts, allow anonymous shared redirects or sign in with [Authentik or another OIDC provider](docs/authentik.md).

## Add links from scripts or AI clients

The [REST API](docs/api.md#rest-quick-start) lets scripts create and update shortcuts. Enable the optional [MCP server](docs/api.md#optional-mcp-server), connect Codex or Claude Code with a Waystone token and try a request like this.

> Add a personal shortcut for `go photos` pointing to `https://photos.example.com/`. Preview the destination before I use it.

Tokens inherit the account’s permissions. A regular user can manage personal links. An administrator can also manage shared links and providers.

## Two themes

Materia offers six window colors and optional sound effects. Modern has light and dark modes. Preferences stay in your browser.

![Modern light shortcut directory showing search, categories, favorites and usage counts](docs/assets/modern.webp)

<details>
<summary>Modern dark, mobile and browser setup screenshots</summary>

![Modern dark dashboard](docs/assets/dark.webp)

<img src="docs/assets/mobile.webp" alt="Mobile Materia dashboard" width="320">
<img src="docs/assets/mobile-modern.webp" alt="Modern shortcut directory on a phone" width="320">

![Browser setup with copyable search provider settings](docs/assets/browser.webp)

</details>

## Documentation

| Guide | Topics |
| --- | --- |
| [Browser setup](docs/browser.md) | Chrome, Edge, Firefox, Workspace policies and URL templates |
| [Installation and upgrades](docs/deployment.md) | Docker, Compose, standalone binaries, PostgreSQL and HTTPS |
| [Proxmox VE](docs/proxmox.md) | Unprivileged Debian LXC and systemd |
| [Kubernetes](docs/kubernetes.md) | Helm, Talos, Gateway API, Longhorn, CloudNativePG and GitOps |
| [Single sign-on](docs/authentik.md) | Authentik, Google Workspace and generic OIDC |
| [Backup and migration](docs/backup.md) | SQLite, PostgreSQL, JSON and YAML |
| [REST API and MCP](docs/api.md) | Tokens, curl examples, Codex and Claude Code |

## Community

[Contribute](CONTRIBUTING.md) · [Report a bug or request a feature](https://github.com/Bochlab/waystone/issues/new/choose) · [Report a security issue privately](SECURITY.md)

Waystone is a [Bochlab](https://github.com/Bochlab) project released under the [MIT license](LICENSE). Thanks to [Materia UI](https://github.com/bruceblay/materia-ui) and [shadcn/ui](https://ui.shadcn.com/). [Third-party notices](web/public/licenses.txt).
