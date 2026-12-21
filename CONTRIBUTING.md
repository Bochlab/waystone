# Contributing to Waystone

Start with a small reproducible example or a concrete use case. Keep normal operation possible from one executable and a data directory. A change to resolution should behave consistently in the browser, API and MCP tools. See [design decisions](docs/DECISIONS.md) and the [HTTP contract](docs/CONTRACT.md).

## Local development

Use Node.js 24, npm and the Go version in `go.mod`. Build the web assets before compiling or testing the root package.

```sh
(cd web && npm ci && npm test && npm run build)
go vet ./...
go test -race ./...
CGO_ENABLED=0 go build -o waystone .
WAYSTONE_ADDR=127.0.0.1:8080 ./waystone
```

For UI work, keep the server running and use `npm run dev` in `web`. Vite proxies API, sign-in and resolver requests. Rebuild the UI and executable to check the embedded production version. To distribute a standalone executable, run `deploy/notices.sh` after building the UI and before compiling Go.

- **Database tests** use temporary SQLite directories. For PostgreSQL, set `WAYSTONE_TEST_DATABASE_URL` to a dedicated disposable PostgreSQL URL with schema creation permissions. Tests create and drop isolated schemas.
- **Browser tests** start a separate loopback server on port 19464. After compiling, run `cd e2e && npm ci && npx playwright install chromium && npm test`. For Firefox install it with Playwright and run `npx playwright test --browser=firefox`.
- **Containers and charts** can be checked with `docker build -t waystone:ci . && deploy/test-docker.sh` and `deploy/test-chart.sh`. Run integration checks in a disposable cluster using a dedicated kubeconfig.
- **Portfolio site** uses `site/build.sh` after installing the frontend dependencies. Serve `dist/pages` locally, for example with `python3 -m http.server 8090 --bind 127.0.0.1 --directory dist/pages`. The preview has no backend.
- **Releases** are maintainer-only. The tag workflow runs CI, packages six native targets and a Helm chart, and pushes a multi-platform image. Use `goreleaser release --snapshot --clean` with Helm installed to check packages without publishing. Verify artifact names, embedded licenses and checksums.

## Pull requests

Describe the behavior, why it helps, tests run and any migration or deployment impact. Include screenshots of visible changes in Materia and Modern at mobile and desktop widths. Use synthetic data. Format Go with gofmt. Keep lockfiles current and include source and license information for new assets. Never include real credentials, private addresses or user data in logs, screenshots or commits.

For sensitive reports, use GitHub’s private vulnerability reporting option when enabled. Avoid posting secrets or private instance details in public issues.
