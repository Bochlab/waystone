# Contributing to Waystone

A good first contribution is a reproducible bug, a clearer installation step or a small fix. For a larger change, [open an issue](https://github.com/Bochlab/waystone/issues/new/choose) with the workflow you want to improve. Use [private reporting](SECURITY.md) for security concerns.

If you use a coding assistant, give it the issue or pull request link and specify whether you want a review or a change. If it does not load [AGENTS.md](AGENTS.md) automatically, point it to that file. For outside contributions, use the copy from the target branch.

## What belongs here

[AGENTS.md](AGENTS.md) says what must not break, what we want and how to change a rule when you have a better idea. It applies to people too. Running several servers at once and long-term support for old versions are not planned before 1.0.

Treat fast tests and delivery as a product requirement. Cover each behavior once at the cheapest layer that can catch the regression. Reserve cross-engine checks for real compatibility risks. Reuse existing fixtures, builds and CI jobs. If a new check makes CI clearly slower, say so and why it is worth it. Keep profiling and bulk tests on demand and upgrade rehearsals in the release workflow.

## Local development

Use Node.js 26 LTS, npm and the Go version in [go.mod](go.mod). From the repository root, build the UI first so Go can embed it.

```sh
(cd web && npm ci --ignore-scripts && npm run build)
CGO_ENABLED=0 go build -o waystone .
WAYSTONE_ADDR=127.0.0.1:8080 WAYSTONE_DATA=./data ./waystone
```

Open <http://127.0.0.1:8080> and complete setup. Use a clean shell with `WAYSTONE_DATABASE_URL` unset so the dev server uses local SQLite.

For live UI changes, leave Go running and start `npm run dev --prefix web` in another terminal. Vite proxies API, sign-in and resolver requests to port 8080. A resolver miss loads Go’s embedded UI and assets. Rebuild the UI and binary and restart Go to test changes on that page.

The [public address-bar preview and documentation](https://waystone.bochlab.dev/) are a separate static site. Edit the guides in `docs/` and the quick start in `README.md`. Only the guides listed in [the site builder](site/build.mjs) appear in navigation and search. If you rename or remove a section, add its old address to `moved` in the same file. Keep project policies and test procedures in the repository. To preview them, run the site build below and serve `dist/pages` at the root of a static HTTP server.

### Build the Docker image

```sh
docker build -t waystone:local .
WAYSTONE_IMAGE=waystone:local docker compose up -d --wait
```

To build a release without a checkout, use its tag.

```sh
docker build --build-arg VERSION=0.13.0 -t waystone:0.13.0 https://github.com/Bochlab/waystone.git#v0.13.0
```

To share a program you compiled without Docker, run `scripts/notices.sh` before `go build`. It adds the third-party license notices.

### Application icons

Go and the frontend share [the icon catalog](internal/catalog/icons.json). Keep IDs stable for saved selections, REST, MCP and version 2 directory files. Use exact app names, distinctive aliases and public service hosts. Keep destination matching in the browser. Reserve `generic-` for the Lucide symbols in `web/src/icon-picker.tsx`.

Review the source license and brand guidance. Record the source revision, modifications and notices in [licenses.txt](web/public/licenses.txt). Add a compact, static `web/src/icons/<id>.svg` and, only when needed, a light foreground variant named `<id>-light.svg` for dark surfaces. Inspect the XML for active content, external references and embedded images. Run the frontend tests and look at the new icon once on light and once on dark. Vite emits separate hashed SVGs so adding a logo should never put its image data in JavaScript.

### Writing guides

Write for someone who runs Waystone at home. Start with what most people came for and use everyday words. Say each thing once and link to it from other pages. Leave out how it works inside and what older versions did, unless the reader must act on it. Keep warnings about lost data, leaked secrets and open servers beside the step they belong to.

Run every command you write on a disposable installation. Use invented names and `example.com` in screenshots.

## Tests

Run checks that cover your change. [CI](.github/workflows/ci.yml) runs the regression suite on pull requests.

| Area | From the repository root |
| --- | --- |
| Frontend | `npm test --prefix web && npm run build --prefix web` |
| Go | `go vet ./... && go test -race ./...` |
| Public site | `npm ci --prefix site --ignore-scripts && npm run build --prefix site` |
| Browser | Build `waystone` and the public site, then `(cd e2e && npm ci --ignore-scripts && npx playwright install --only-shell chromium firefox webkit && npm test)` |
| Docker | `docker build -t waystone:ci . && scripts/test-docker.sh` |
| Helm | `scripts/test-chart.sh` |

Go tests use temporary SQLite databases. To include PostgreSQL, point `WAYSTONE_TEST_DATABASE_URL` at a disposable database where the test role may create and drop schemas. Browser tests start their own servers on loopback ports 19464–19468.

The public site builds guides from Markdown and the [REST and MCP reference](site/reference.mjs) from shared examples. When you change an endpoint or tool, update its fields and examples. The browser tests run every published example against a test server and compare the MCP arguments with `tools/list`. To run only those, use `(cd e2e && npm test -- --project=reference)`. Search runs in the browser and loads its local index on first use.

If you add a query, a lock or a write to the redirect path, [measure before and after](docs/performance.md#reproduce-the-workload). Put the two numbers in the pull request.

### Accessibility checks

The Chromium management tests include axe-core rules for [WCAG 2.2 A and AA](https://www.w3.org/TR/WCAG22/), checks of text and control colors against each Materia panel corner and both Modern palettes, and keyboard and reflow regressions. Use `(cd e2e && npm test -- --project=management)` after rebuilding the executable and site. Passing automated checks does not establish conformance.

Before 1.0, a person does one full pass with a keyboard and a screen reader, such as NVDA with Firefox or VoiceOver with Safari. Agents can run the automated checks but never claim to have done this pass. Write down the browser, operating system, screen reader, theme and any barriers.

- Complete both setup steps, go back, sign in and correct an error. Confirm the step, labels, required fields, error and success messages are announced clearly, without repeats.
- Tab and Shift+Tab through the skip link, main navigation, phone menu, search, filters, favorite button and shortcut editor. Verify logical order, visible unobscured focus, control names and pressed states. Check that Escape returns from the deletion confirmation to the editor and from the editor to its opener.
- Use Enter and Space to act on controls. Check the result count and status announcements after changes. Confirm focus remains usable after deleting the focused item.
- Check both themes at phone and desktop widths, 200% text zoom and 400% browser zoom from 1280 px. Look for clipped content, overlaps and horizontal page scrolling. Review image backgrounds, hover, focus, selected and error states manually. Repeat with reduced motion and forced colors.

## Pull requests

Start a branch from the latest `main` and open a pull request against `main`. Keep each change focused. Include a regression test for a bug, run `gofmt` on edited Go files and commit any changed lockfiles. Add a screenshot with sample data when it helps to judge the change. One theme is enough unless colors changed. Call out changes to stored data, configuration or public endpoints. For a breaking change, check [the promises for 0.x](docs/compatibility.md) and write the release note entry. Include license notices for any new assets.

## Release checks

1. Review the security impact of changes since the last release, especially sign-in, who can see a shortcut and deployment defaults.
2. If lookups, sign-in or browser setup changed, run the [address-bar script](#address-bar-script) in Chrome, Edge, Firefox and Brave. Pass or fail is enough.
3. Compare the guides with everything that changed: `git diff $(git describe --tags --abbrev=0 --match 'v*')`. Check each new or changed command, setting, message and screen against the README, the guides, the [API reference](site/reference.mjs) and the screenshots. Run the changed commands. Fix stale text in the release, not later.
4. If packaging, installers or `deploy/` changed, run the [Release workflow](.github/workflows/release.yml) by hand once. It tests the archives on all six platforms without publishing. Also run the [Proxmox check](#proxmox-check).
5. Merge, then push an annotated tag. CI tests the upgrade, the restore and all six platforms and [scans the image](#security-checks) before it publishes.
6. Check what people get, not only the workflows:
   - **Release page:** the notes read well and `sha256sum --check checksums.txt` passes on the downloads.
   - **Image:** it starts, and `waystone version` and `waystone backup -` work in it.
   - **Website:** the commands name the new version, and the pages you changed look right.
   - **Proxmox:** the [Proxmox check](#proxmox-check) passes with the published version. Do this for every release, because the Proxmox engine and Debian change without us.
7. Close the finished issues and delete the merged branch.

```sh
git tag -a --cleanup=whitespace -F notes.md vX.Y.Z
git push origin vX.Y.Z
```

`--cleanup=whitespace` keeps the Markdown headings in the release notes. The workflow checks that the tag matches the chart version, the default image in `compose.yaml` and the Proxmox launcher. Update the examples and install instructions to the same version.

If export or import streaming changed, run the transfer benchmark with the disposable PostgreSQL URL. It round-trips 10,001 providers and large escaped files.

```sh
go test ./internal/catalog -run '^$' -bench '^BenchmarkTransfer$' -benchtime=1x
```

### Dependencies

[Dependabot](.github/dependabot.yml) updates Go, npm, GitHub Actions and Docker build images weekly. Keep updates out of a release, except for security fixes.

- Keep `modernc.org/libc` at the [exact version the SQLite driver requires](https://pkg.go.dev/modernc.org/sqlite#hdr-Fragile_modernc_org_libc_dependency).
- Match the Go version in `go.mod` and the Docker builder. Use the same supported Node.js LTS in Docker and CI.
- Pin actions to a commit and images to an index digest.
- Dependabot does not update the versions of `govulncheck`, Trivy, Helm and GoReleaser in the workflows. Change them by hand, and Trivy in both `release.yml` and `image-scan.yml`. Trivy was [tampered with in March 2026](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23), so wait a week or two before you take a new version of it or its action.

### Security checks

| Check | When | Turns red for |
| --- | --- | --- |
| `security` in CI | Every pull request, `main` and releases | A known flaw that our Go code calls, or one in an npm package under `dependencies` in `web`. Build tools do not count. |
| `scan` in Release | Before publishing | A high or critical flaw with a fix in the AMD64 or ARM64 image |
| [Image scan](.github/workflows/image-scan.yml) | Mondays and by hand | Only a broken scan. Flaws go to the Security tab. High or critical ones with a fix also go to one issue, which closes when a later scan is clean. |

A red check usually means that someone published a flaw, not that your change is wrong. Fix it in a separate pull request.

1. Read the name of the package and the version that fixes it in the log or the issue.
2. Update it:
   - **Go package:** `go get <package>@<version> && go mod tidy`
   - **Go itself (`stdlib`):** the version in `go.mod` and the builder in the `Dockerfile`
   - **npm package:** `npm audit fix --package-lock-only --prefix web`
3. If the release stopped, nothing was published. Merge the fix and tag the new commit. If the issue is open, publish a release with the fix, then run Image scan by hand to close it.

If Trivy reports something that cannot hurt Waystone, add it to [.trivyignore](.trivyignore) with a reason and an end date. `govulncheck` and `npm audit` have no such list. If they report a flaw without a fix, stop using that function or package.

To check before you push, build the web interface and run `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` and `npm audit --prefix web --omit=dev`.

### Rehearse a release locally

`scripts/test-upgrade.sh` upgrades and restores copies of a SQLite directory and a PostgreSQL dump from the latest stable image. Build `waystone:ci` first. It uses synthetic accounts and removes its containers, volumes and network on exit. After a hard kill, remove only what the interrupted run left behind.

With the frontend built, Helm and GoReleaser installed, `goreleaser release --snapshot --clean` packages into `dist/release` and `dist`.

### Proxmox check

This script connects to your Proxmox VE server with SSH and creates a temporary container with the helper. It opens a shortcut, makes a backup, runs `update`, restarts the container and then destroys it. It takes a few minutes and leaves your other containers alone.

```sh
scripts/test-proxmox.sh root@pve.example.com        # the published version, with the command from the website
scripts/test-proxmox.sh root@pve.example.com local  # this checkout, also with a damaged download. Build ./waystone first.
```

It uses the default installation without menus. Compare the menus with the [guide](docs/proxmox.md) by hand if they changed.

### Address-bar script

Playwright cannot check browser settings or the real address bar. This script can.

```sh
(cd e2e && npm ci --ignore-scripts)
scripts/test-address-bar.sh
```

It needs Docker on an amd64 machine and a built `waystone` executable. It installs the current Chrome, Edge, Brave and Firefox in a container without network access. In a fresh profile of each, it registers `go` in the browser’s own settings, signs in, restarts the browser and types into the address bar. It checks a shared link, a personal override, `café & #1`, a typo and an edited destination, and that each hit is one uncached 302.

It does not cover managed policy, macOS, Windows or a sign-in that starts from the address bar.

### Publishing the guides

Pages builds current guides on documentation changes. Install commands and example files use the latest published stable tag. A successful tag run of Release triggers another Pages build. Pending or failed candidates leave the stable pins alone. If a download, digest or image platform is missing, publication stops and the previous site stays live.

Dry-run with `npm run build:stable --prefix site` in a checkout with all release tags, GitHub CLI, curl and Docker Buildx. It checks the published checksum file against GitHub asset digests and checks both Linux architectures in the image index. It writes only local site files. Use `npm run build --prefix site` for offline candidate and fixture checks. Keep version pins in the documented command formats and extend the fixture for new ones.
