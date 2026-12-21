<p align="center">
  <img src="docs/assets/banner.webp" alt="Waystone" width="100%">
</p>

<h1 align="center">Self-hosted shortcuts for your address bar</h1>

<p align="center">
  <a href="https://bochlab.github.io/waystone/"><strong>Try the interactive preview</strong></a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="docs/browser.md">Browser setup</a> ·
  <a href="docs/deployment.md">Deployment</a> ·
  <a href="docs/api.md">API &amp; MCP</a>
</p>

<p align="center">
  <a href="https://github.com/bochlab/waystone/actions/workflows/ci.yml"><img alt="CI status" src="https://github.com/bochlab/waystone/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-63e6c4"></a>
</p>

Type <kbd>go</kbd> <kbd>Space</kbd> <kbd>photos</kbd> <kbd>Enter</kbd> to open Immich. Type `git kubernetes` to search GitHub. When a service moves, update its address in Waystone and everyone’s shortcut keeps working.

Waystone uses your browser’s built-in site search. Set up each provider once. New shortcuts and aliases work immediately, without an extension, special DNS or a slash in the command.

![Waystone’s Materia dashboard with quick launch, favorites, providers and frequently used shortcuts](docs/assets/dashboard.webp)

## Quick start

You need Docker. Run this in a POSIX shell to build the current source and keep your data in a named volume. The first build downloads dependencies. Prebuilt images and binaries have not been published yet.

```sh
docker run -d --name waystone -p 127.0.0.1:8080:8080 -v waystone-data:/data "$(docker build -q https://github.com/bochlab/waystone.git)"
```

Or build with [Docker Compose](compose.yaml) from a checkout.

```sh
git clone https://github.com/bochlab/waystone.git
cd waystone
docker compose up -d --build --wait
```

1. Open **[localhost:8080](http://localhost:8080)** and create an administrator.
2. Choose **New shortcut**. Keep provider `go`, enter keyword `photos`, name `Immich` and the URL of your photo server. For a public test, try `https://immich.app`.
3. Open **Browser setup**. Copy the name, shortcut and URL into your browser’s site search settings.
4. Open a new tab and type `go`, press Space or Tab, type `photos` and press Enter.

These commands bind to the Docker host’s loopback interface. For a shared server, [protect setup and configure HTTPS](docs/deployment.md#network-access) before inviting users. In open mode, anyone who can reach Waystone can change its configuration.

## What can I type?

| Address bar | Configuration | Result |
| --- | --- | --- |
| `go nas` | Shortcut under `go` → `https://nas.example.net` | Open your NAS |
| `go files` | Alias of `nas` | Open the same NAS |
| `go repo bochlab waystone` | Shortcut `repo` → `https://github.com/{1}/{2}` | Open a repository |
| `git kubernetes` | Enable the GitHub provider template | Search GitHub |
| `yt talos install` | Enable the YouTube provider template | Search for a video |
| `wiki longhorn` | Provider URL `https://wiki.example.net/search?q={q}` | Search your wiki |
| `repo waystone` | Provider URL `https://github.com/bochlab/{q}` | Open a Bochlab repository |

The first word selects a browser provider. Within that provider, a personal keyword takes precedence over a shared one. A miss shows suggestions or sends the query to your configured search URL. The default `go` provider keeps unknown queries local.

## Designed for small installations

- **One executable.** Go serves the embedded React interface and handles redirects directly. SQLite is the default. PostgreSQL is optional.
- **Your directory.** Search names, tags and aliases. Star favorites, group by category and see usage counts. Waystone stores counts without a search history.
- **Your access rules.** Use a local account, allow anonymous shared redirects, or sign in with Authentik or another OIDC provider. Keep personal links separate from shared ones.
- **Your tools.** Transfer shortcuts with YAML or JSON. Use scoped-by-user API tokens with REST or an optional MCP endpoint. Normal operation requires no AI service.

### Pick your theme

Materia has six window colors and optional synthesized sounds, off by default. Modern offers light and dark modes. Preferences stay in your browser.

![Modern light shortcut directory showing search, categories, favorites and usage counts](docs/assets/modern.webp)

<details>
<summary>Modern dark, mobile and browser setup screenshots</summary>

![Modern dark dashboard](docs/assets/dark.webp)

<img src="docs/assets/mobile.webp" alt="Mobile Materia dashboard" width="320">
<img src="docs/assets/mobile-modern.webp" alt="Modern shortcut directory on a phone" width="320">

![Browser setup with copyable search provider settings](docs/assets/browser.webp)

</details>

## Guides

| I want to… | Start here |
| --- | --- |
| Configure Chrome, Edge, Firefox or a managed browser | [Browser setup and Workspace policies](docs/browser.md) |
| Install, configure or upgrade | [Docker, Compose and standalone](docs/deployment.md) · [Debian and Proxmox](docs/proxmox.md) |
| Use Kubernetes | [Helm, Talos, Gateway API and CloudNativePG](docs/kubernetes.md) |
| Sign in through Google Workspace and Authentik | [Native OIDC](docs/authentik.md) |
| Back up or migrate my instance | [Backup, restore and data transfer](docs/backup.md) |
| Connect scripts, Codex or Claude Code | [REST API and MCP](docs/api.md) |
| Run tests or contribute | [Contributing](CONTRIBUTING.md) · [Verification notes](docs/PROGRESS.md) |

## Credits and license

Waystone is an independent [Bochlab](https://github.com/bochlab) project under the [MIT license](LICENSE). The interface draws on [Materia UI](https://github.com/bruceblay/materia-ui) and [shadcn/ui](https://ui.shadcn.com/). See [design decisions](docs/DECISIONS.md), [artwork](docs/art.md) and [frontend notices](web/public/licenses.txt).
