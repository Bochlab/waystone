# Progress

- Reviewed references and established the initial API in CONTRACT.md. Initialized a Go module and Git repository. Implementation underway.

## Implementation and first integration pass

- Embedded application, catalog, migration, API, local accounts, native OIDC and stateless MCP implemented. Database tests passed against SQLite and PostgreSQL 18 with the Go race detector.
- Initial Playwright flows passed Chromium and Firefox. Verified both through a disposable Authentik server with local HTTPS proxies. Added screenshots from an isolated directory of example data.
- Tested Docker AMD64 and emulated ARM64, Compose, Helm 3/4, kind and an unprivileged Debian 13 LXC. Tested a two-node Docker-provisioned Talos 1.14.8 cluster on Kubernetes 1.37.1 with restricted pods and local-path storage. Verified setup key, alias resolution, Helm upgrade and SQLite persistence. The disposable worker used a 5 GiB free-space threshold because its host reports low percentage capacity.
- Built and browser-tested the static Pages preview. Source and GitHub Pages approved for publication. No tags, release uploads or public images authorized.
- Next checks include native browser activation, backup restoration, the source-only install command and live CI.

## Verification before publication

- Configured SiteSearchSettings in isolated Chromium 156. Used the real address bar with Tab for a first keyword, then Space for a second keyword added while the browser remained open. Both reached the expected local pages. The test used a disposable desktop without external networking.
- Verified both theme families on desktop and mobile, preference persistence, keyboard interaction, a simulated 10,000-item directory and automated accessibility checks. Real Authentik 2026.11.1 login and callback worked with Chromium and Firefox through local TLS proxies.
- Verified a Docker SQLite volume backup into an empty volume and a PostgreSQL 18 dump into a new database. Both retained the original session and shortcut.
- CloudNativePG 1.31 with PostgreSQL 19 passed on kind and Talos. The Docker Talos network required kube-proxy masquerading for service DNS. Rechecked setup and resolution after a Helm upgrade on PostgreSQL. Removed the test clusters.
- Confirmed the Debian installer, non-root systemd service, reinstall, and updater in an unprivileged Proxmox guest. The update used a local archive and checksum fixture. Removed the guest. The guest's baseline systemd reported failures for three unrelated mounts without nesting. Waystone itself was active and healthy.
- External checks still needed for managed Google Workspace, native Edge, production certificates, Cilium routing, Longhorn, Infisical, Argo CD reconciliation, Community Scripts submission and native Windows/macOS execution. Release binaries and registry images remain unpublished by design.
