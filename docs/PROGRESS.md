# Progress

The [public source](https://github.com/Bochlab/waystone) and [interactive preview](https://bochlab.github.io/waystone/) are live. The first publication includes source and Pages only. The Docker quick start builds from Git.

## Implementation and first integration pass

- Embedded application, catalog, migration, API, local accounts, native OIDC and stateless MCP implemented. Database tests passed against SQLite and PostgreSQL 18 with the Go race detector.
- Initial Playwright flows passed Chromium and Firefox. Verified both through a disposable Authentik server with local HTTPS proxies. Added screenshots from an isolated directory of example data.
- Tested Docker AMD64 and emulated ARM64, Compose, Helm 3/4, kind and an unprivileged Debian 13 LXC. Tested a two-node Docker-provisioned Talos 1.14.8 cluster on Kubernetes 1.37.1 with restricted pods and local-path storage. Verified setup key, alias resolution, Helm upgrade and SQLite persistence. The disposable worker used a 5 GiB free-space threshold because its host reports low percentage capacity.
- Built and browser-tested the static Pages preview. Cross-compiled six targets, verified checksums and tested the Helm chart and release packaging locally.

## Verification before publication

- Configured SiteSearchSettings in isolated Chromium 156. Used the real address bar with Tab for a first keyword, then Space for a second keyword added while the browser remained open. Both reached the expected local pages. The test used a disposable desktop without external networking.
- Verified both theme families on desktop and mobile, preference persistence, keyboard interaction, a simulated 10,000-item directory and automated accessibility checks. Real Authentik 2026.11.1 login and callback worked with Chromium and Firefox through local TLS proxies.
- Verified a Docker SQLite volume backup into an empty volume and a PostgreSQL 18 dump into a new database. Both retained the original session and shortcut.
- CloudNativePG 1.31 with PostgreSQL 19 passed on kind and Talos. The Docker Talos network required kube-proxy masquerading for service DNS. Rechecked setup and resolution after a Helm upgrade on PostgreSQL. Removed the test clusters.
- Confirmed the Debian installer, non-root systemd service, reinstall, and updater in an unprivileged Proxmox guest. The update used a local archive and checksum fixture. Removed the guest. The guest's baseline systemd reported failures for three unrelated mounts without nesting. Waystone itself was active and healthy.

## Publication and follow-up checks

- [CI](https://github.com/Bochlab/waystone/actions/workflows/ci.yml) and [Pages](https://github.com/Bochlab/waystone/actions/workflows/pages.yml) ran on GitHub Actions. Inspected the public README and deployed site. The interactive example, theme selector and preview images worked in Chromium and Firefox at desktop and phone widths.
- Built the public repository with the README Docker command. The container reached healthy state and passed the setup, shortcut, search, browser configuration, import and settings flow. Build time varies with the network and Docker cache.
- Added the engine through the native settings dialogs in Firefox ESR 153.9 and Edge 155 on isolated Linux desktops. Verified `go nas` and a newly added `go photos` in each address bar. Each destination recorded one visit.
- Tested the documented MCP settings in a disposable container without external networking. Codex CLI 0.179.0 discovered and called all eight tools via its app server. Firefox followed a destination updated through MCP. Claude Code 2.1.353 connected with the same HTTP configuration registered locally. These checks used a temporary Waystone token and no model calls.
- This test exposed a provider fallback preview that returned a database lookup error after successfully expanding the search URL. Fixed it and verified the REST and MCP previews on SQLite and PostgreSQL, including that previews do not add visits. Reran Go race tests, frontend tests and Playwright in Chromium and Firefox.
- External checks remain for managed Google Workspace sign-in and Chrome policy rollout, production certificates, Cilium routing, Longhorn, Infisical, Argo CD reconciliation, Community Scripts submission and native Windows/macOS execution. Authentik enforces its own upstream access rules. Waystone needs a stable issuer and subject from Authentik.

## Proxmox helper

On December 21, 2026 the [three submission files](../deploy/proxmox/README.md) passed Bash syntax, ShellCheck and the [DevScripts header check](https://github.com/community-scripts/DevScripts/blob/5f1cbd6983924a033fbd1ca2980c99c741defad9/.github/scripts/check-script-headers.py) in a local copy of the upstream repository. Importing the metadata into the [website generator](https://community-scripts.org/json-generator) and downloading it again preserved all fields.

An offline Debian 13.7 AMD64 VM with one CPU, 512 MiB RAM and a 2 GiB disk exercised the scripts with the [shared engine’s release functions](https://github.com/community-scripts/core/blob/1f3cda418c0db6e48905da7db0d7601e1f1f8d27/lib/forge.func) and real systemd. Verified the non-root service, setup key, redirect, counter, configuration preservation, upgrade, reinstall, no-op update and recovery after a failed download. The test substituted local release archives, network responses and host provisioning. Full container creation through the community engine, public release downloads and ARM64 host testing remain open.

## Standards

The final review found three issues against the contributor guidelines. Editing a name could split or deduplicate imported tags. The editor now preserves repeated tags and uses one tag per line when a tag contains a comma. Startup logs could include a private bind address, which has been removed. The README also lacked a Modern phone screenshot, now included alongside Materia.

Two consistency improvements came from the same review. Browser examples now exclude shared shortcuts overridden by personal commands. REST and MCP searches match all words across fields, just like directory search.

## Spec

The Kubernetes example for Cilium and Longhorn needed explicit image overrides before the first release and a warning about switching storage classes on an existing claim. Both are now in the guide. A template such as `{3}/{1}` could report too few missing arguments. It now reports the highest required position. Browser setup could suggest a static shortcut whose personal override required input. It now uses the same eligibility check as the dashboard.

All five standards findings and three spec findings were addressed. The main risks were accidental tag changes and an unusable deployment example.
