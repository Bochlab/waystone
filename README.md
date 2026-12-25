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

Type `go photos` in your browser’s address bar to open Immich, or `git kubernetes` to search GitHub. When a service moves, change its address once in Waystone and the shortcut keeps working for everyone.

Waystone uses the site search that is built into Chrome, Edge, Firefox and Brave. You need no extension and no DNS changes. It is a single program with its own SQLite database.

![Waystone dashboard with a quick launcher, favorites and often used shortcuts](docs/assets/dashboard.webp)

## Quick start

### Docker

```sh
docker run -d --name waystone --restart unless-stopped --read-only --cap-drop ALL --security-opt no-new-privileges -p 127.0.0.1:8080:8080 -v waystone-data:/data ghcr.io/bochlab/waystone:0.12.0
```

Open **[localhost:8080](http://localhost:8080)** on the same computer. Only that computer can open it for now. To use Waystone from others too, [set up network access](docs/deployment.md#use-it-from-other-computers).

### Proxmox VE

Run this as root in **Node → Shell**. You can [read about the helper](docs/proxmox.md#quick-install) first.

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/Bochlab/waystone/v0.12.0/deploy/proxmox.sh)"
```

Choose **Default Install**. At the end you get the address and a command that shows your setup key.

You can also use [Docker Compose](docs/deployment.md#docker-compose), [Kubernetes](docs/kubernetes.md) or a [single program](docs/deployment.md#standalone) for Linux, macOS and Windows.

### Open your first shortcut

1. Create an administrator and choose **New shortcut**.
2. Keep the provider `go`. Enter the keyword `photos`, a name and the address of your photo server. To just try it, use `https://immich.app`.
3. Open **Browser setup** and copy the three values into [your browser’s search settings](docs/browser.md). You do this only once.
4. In the address bar, type `go`, press Space, type `photos` and press Enter. In Chrome, Edge and Brave, Tab works too.

![Browser address bar with Search Waystone and the word photos typed after it](docs/assets/address-bar.webp)

Every shortcut you add from now on works right away.

### What next?

- [Add shortcuts, aliases and searches](docs/shortcuts.md)
- [Let Docker or Kubernetes add shortcuts for you](docs/discovery.md)
- [Add people and passwords](docs/accounts.md)
- [Back up your data](docs/backup.md)

## What can I type?

| Address bar | What happens |
| --- | --- |
| `go nas` | Opens your NAS |
| `go potos` | Suggests `go photos` |
| `go repo bochlab waystone` | Opens `github.com/bochlab/waystone` |
| `git kubernetes` | Searches GitHub |
| `wiki backups` | Searches your own wiki |

The first word selects a provider. Start with `go` and pick from 50 search templates or add your own. Personal shortcuts stay private and win over shared ones.

![Shortcut list in the Modern theme with search, categories, favorites and visit counts](docs/assets/modern.webp)

## Guides

| Guide | What it covers |
| --- | --- |
| [Connect your browser](docs/browser.md) | Chrome, Edge, Firefox, Brave and managed Chrome |
| [Shortcuts and searches](docs/shortcuts.md) | Keywords, aliases, icons and search providers |
| [Install and upgrade](docs/deployment.md) | Docker Compose, HTTPS, settings, PostgreSQL and standalone |
| [Proxmox VE](docs/proxmox.md) | One command, or an existing Debian machine |
| [Kubernetes](docs/kubernetes.md) | Helm, Flux and Argo CD |
| [Backup and restore](docs/backup.md) | Backups, moving to another server, import and export |
| [Users and passwords](docs/accounts.md) | Forgotten passwords, adding and removing people |
| [Single sign-on](docs/sso.md) | Authentik, Keycloak and other OpenID Connect providers |
| [Automatic discovery](docs/discovery.md) | Shortcuts from Docker labels and Kubernetes routes |
| [API and MCP](docs/api.md) | Scripts, Codex, Claude Code and Copilot |

## Community

[Contribute](CONTRIBUTING.md) · [Report a bug or request a feature](https://github.com/Bochlab/waystone/issues/new/choose) · [Report a security issue privately](SECURITY.md)

Waystone is a [Bochlab](https://github.com/Bochlab) project released under the [MIT license](LICENSE). Thanks to [Materia UI](https://github.com/bruceblay/materia-ui) and [shadcn/ui](https://ui.shadcn.com/). [Third-party notices](web/public/licenses.txt).
