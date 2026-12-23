# Contributing to Waystone

A good first contribution is a reproducible bug, a clearer installation step or a small fix. For a larger change, [open an issue](https://github.com/Bochlab/waystone/issues/new/choose) with the workflow you want to improve. Use [private reporting](SECURITY.md) for security concerns.

If you use a coding assistant, give it the issue or pull request link and specify whether you want a review or a change. If it does not load [AGENTS.md](AGENTS.md) automatically, point it to that file. For outside contributions, use the copy from the target branch.

## What belongs here

Start with the [principles and roadmap](docs/roadmap.md). Keep one executable and SQLite as the default. A successful lookup takes one Waystone request without JavaScript. Preserve private personal shortcuts and side-effect-free previews. Keep external integrations optional and require explicit opt-in for discovery.

Treat fast tests and delivery as a product requirement. Cover each behavior once at the cheapest layer that can catch the regression. Reserve cross-engine checks for real compatibility risks. Reuse existing fixtures, builds and CI jobs. Measure added wall time for new checks. Keep profiling and bulk tests on demand and upgrade rehearsals in the release workflow.

## Local development

Use Node.js 26 LTS, npm and the Go version in [go.mod](go.mod). From the repository root, build the UI first so Go can embed it.

```sh
(cd web && npm ci --ignore-scripts && npm run build)
CGO_ENABLED=0 go build -o waystone .
WAYSTONE_ADDR=127.0.0.1:8080 WAYSTONE_DATA=./data ./waystone
```

Open <http://127.0.0.1:8080> and complete setup. Use a clean shell with `WAYSTONE_DATABASE_URL` unset so the dev server uses local SQLite.

For live UI changes, leave Go running and start `npm run dev --prefix web` in another terminal. Vite proxies API, sign-in and resolver requests to port 8080. A resolver miss loads Go’s embedded UI and assets. Rebuild the UI and binary and restart Go to test changes on that page.

The [public address-bar preview and documentation](https://waystone.bochlab.dev/) are a separate static site. Edit the guides in `docs/` and the quick start in `README.md`. Only the guides listed in [the site builder](site/build.mjs) appear in navigation and search. Keep project policies and test procedures in the repository. To preview them, run the site build below and serve `dist/pages` at the root of a static HTTP server.

### Application icons

Go and the frontend share [the icon catalog](internal/catalog/icons.json). Keep IDs stable for saved selections, REST, MCP and version 2 directory files. Use exact app names, distinctive aliases and public service hosts. Keep destination matching in the browser. Reserve `generic-` for the Lucide symbols in `web/src/icon-picker.tsx`.

Review the source license and brand guidance. Record the source revision, modifications and notices in [licenses.txt](web/public/licenses.txt). Add a compact, static `web/src/icons/<id>.svg` and, only when needed, a light foreground variant named `<id>-light.svg` for dark surfaces. Inspect the XML for active content, external references and embedded images. Check the frontend tests, contrast in all themes and the built asset sizes. Vite emits separate hashed SVGs so adding a logo should never put its image data in JavaScript.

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

Go tests use temporary SQLite databases. To include PostgreSQL, point `WAYSTONE_TEST_DATABASE_URL` at a disposable database where the test role may create and drop schemas. Browser tests start their own server on loopback ports 19464–19467.

The public site builds guides from Markdown and the [REST and MCP reference](site/reference.mjs) from shared examples. When changing an endpoint or tool, update its fields and examples, check the rendered request against a disposable instance and compare MCP arguments with `tools/list`. Keep samples fictional. Search runs in the browser and loads its local index on first use.

For resolver, storage or large-directory changes, run the [opt-in latency and transfer measurements](docs/performance.md#reproduce-the-workload) locally. The [readiness report](docs/reports/17.md) includes reference results and test conditions.

### Accessibility checks

The Chromium management tests include axe-core rules for [WCAG 2.2 A and AA](https://www.w3.org/TR/WCAG22/), checks of text and control colors against each Materia panel corner and both Modern palettes, and keyboard and reflow regressions. Use `(cd e2e && npm test -- --project=management)` after rebuilding the executable and site. Passing automated checks does not establish conformance.

Before releasing interface changes, use a keyboard and a screen reader such as NVDA with Firefox or VoiceOver with Safari. Record the browser, operating system, assistive technology, theme and any barriers.

- Complete both setup steps, go back, sign in and correct an error. Confirm the step, labels, required fields, error and success messages are announced clearly, without repeats.
- Tab and Shift+Tab through the skip link, main navigation, phone menu, search, filters, favorite button and shortcut editor. Verify logical order, visible unobscured focus, control names and pressed states. Check that Escape returns from the deletion confirmation to the editor and from the editor to its opener.
- Use Enter and Space to act on controls. Check the result count and status announcements after changes. Confirm focus remains usable after deleting the focused item.
- Check both themes at phone and desktop widths, 200% text zoom and 400% browser zoom from 1280 px. Look for clipped content, overlaps and horizontal page scrolling. Review image backgrounds, hover, focus, selected and error states manually. Repeat with reduced motion and forced colors.

## Pull requests

Start a branch from the latest `main` and open a pull request against `main`. Keep each change focused. Include a regression test for a bug, run `gofmt` on edited Go files and commit any changed lockfiles. For visible changes, include screenshots of both themes with sample data. Call out changes to stored data, configuration or public endpoints. Check [compatibility expectations](docs/compatibility.md) and include migration examples for breaking changes. Include license notices for any new assets.

## Release checks

[Dependabot](.github/dependabot.yml) checks Go, npm, GitHub Actions and Docker build images weekly. Review updates before merging. Keep `modernc.org/libc` at the [exact version the SQLite driver requires](https://pkg.go.dev/modernc.org/sqlite#hdr-Fragile_modernc_org_libc_dependency). Match the Go version in `go.mod` and the Docker builder. Use the same supported Node.js LTS in Docker and CI.

For directory transfer changes, run `go test ./internal/catalog -run '^$' -bench '^BenchmarkTransfer$' -benchtime=1x` with the disposable PostgreSQL URL. This round-trips 10,001 providers and large escaped files in both formats without slowing every pull request.

Run the [native browser check](#native-browser-release-check) before a release.

Review the security impact of changes since the last release, especially those affecting authentication, shortcut visibility and deployment defaults.

Before tagging, run `go list -m -u all` and `npm outdated --prefix web`, repeating the npm check for `site` and `e2e`. Refresh compatible versions and lockfiles together. Check image index digests and action commit pins when updating them.

The Release workflow runs `scripts/test-upgrade.sh` in the existing Docker job before packaging, including for manual snapshots. To rehearse locally, build `waystone:ci` first. The script uses GitHub CLI, Docker, OpenSSL, jq and curl with synthetic accounts. It upgrades and restores independent copies of a stopped SQLite directory and a PostgreSQL dump from the latest stable image. It removes the test containers, volumes, network and backups on exit. A hard kill or host crash can bypass cleanup. If that happens, identify and remove only resources from the interrupted run.

With the frontend built, Helm and GoReleaser installed, run `goreleaser release --snapshot --clean` to package locally. Inspect the archives in `dist/release` and the chart in `dist`. Running the Release workflow manually tests the archives on all six native platforms without publishing.

After checks pass, merge the release pull request and tag the merged commit on `main`. The [release workflow](.github/workflows/release.yml) publishes from an annotated `vX.Y.Z` tag. Use `git tag -a --cleanup=whitespace -F notes.md vX.Y.Z` to preserve Markdown headings in the release notes. Keep the chart version, default image, examples, Proxmox launcher and install instructions aligned. Verify the published checksums, attestations and an anonymous container pull.

### Native browser release check

Playwright cannot verify browser settings, address-bar dispatch or managed policy. Use fictional shortcuts and fresh Chrome, Edge, Firefox and Brave desktop profiles.

1. Follow [Browser setup](docs/browser.md). Restart and check that the URL still ends in `%s`.
2. Try `go` with Space and, where supported, Tab. Test a keyword, an alias, `café & #1` arguments and a typo. A default-provider miss should stay local.
3. Check sign-in return, a personal override and an edited destination without re-registering. Expect one uncached Waystone 302 on a signed-in hit.
4. Record browser and OS versions, activation method, outcome and delays. Omit private addresses and profile data.

### Publishing the guides

Pages builds current guides on documentation changes. Install commands and example files use the latest published stable tag. A successful tag run of Release triggers another Pages build. Pending or failed candidates leave the stable pins alone. If a download, digest or image platform is missing, publication stops and the previous site stays live.

Dry-run with `npm run build:stable --prefix site` in a checkout with all release tags, GitHub CLI, curl and Docker Buildx. It checks the published checksum file against GitHub asset digests and checks both Linux architectures in the image index. It writes only local site files. Use `npm run build --prefix site` for offline candidate and fixture checks. Keep version pins in the documented command formats and extend the fixture for new ones.
