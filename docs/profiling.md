# Profile redirects and dashboard loads

Use the opt-in Go tests to compare builds on the same machine. For a slow shortcut on a running installation, start with the [troubleshooting steps](performance.md#investigate-a-slow-lookup).

## Run the profiles

From the repository root, [build the UI](deployment.md#build-from-source) and install the browser test dependencies with `(cd e2e && npm ci --ignore-scripts && npx playwright install --only-shell chromium)`. Set `WAYSTONE_TEST_DATABASE_URL` only to a **disposable** PostgreSQL database where the role can create schemas. Without it the PostgreSQL cases skip. Choose a disk-backed temporary directory on the test storage. Run the two passes separately, outside normal CI.

```sh
export TMPDIR="$(mktemp -d "$HOME/waystone-profile.XXXXXX")"
CGO_ENABLED=0 go test -c -o "$TMPDIR/profile" .
WAYSTONE_PROFILE=http "$TMPDIR/profile" -test.run TestRedirectProfile -test.v
WAYSTONE_PROFILE=browser "$TMPDIR/profile" -test.run 'TestRedirectProfile/.*/^(10|1000|10000)$' -test.v
```

For browser coverage at all five catalog sizes, remove `/.*/^(10|1000|10000)$` from the browser test filter. To compare metrics overhead, repeat the HTTP command with `WAYSTONE_METRICS=true` and then `false`, alternating the order between runs. To isolate 10,000 entries use `-test.run 'TestRedirectProfile/.*/^10000$'`.

## Read the HTTP results

The HTTP pass seeds 10, 100, 1,000, 10,000 and 50,000 entries. A real loopback client checks the status, exact Location and no-store policy without following the redirect. Each profile line gives engine and size, case, request count, requests/second, allocated bytes/request and aggregate pool wait milliseconds/request. Allocation includes the test client and concurrent work. Following rows give nearest-rank p50, p95 and p99 in milliseconds for the full handler, first response byte and completed HTTP response.

- Cold closes idle HTTP and database connections between requests. It does not flush OS or database caches. Warm uses keep-alive and a signed-in session. Anonymous, personal, override, alias and parameter cases use the same directory.
- Mixed uses eight concurrent signed-in clients plus a loop alternating a favorite edit and a changed discovery snapshot, with a 5 ms pause per iteration. This is deliberately heavier than the normal one-minute discovery interval. At 10,000 entries, `writes8` adds a separate 1,000-hit stress run with eight readers and eight favorite writers, each pausing 1 ms between writes.
- Miss measures the browser's initial local miss response. Suggest measures the separate signed-in preview for a typo. With few samples, upper percentiles represent the maximum.

## Measure browser navigation

The browser pass uses Chromium with JavaScript disabled for navigation, a separate local destination and a loopback TLS reverse proxy with a test certificate. Cold creates fresh browser contexts. Warm skips the first navigation. Unavailable timing phases are omitted. Dispatch includes automation overhead. Handoff ends when the destination request starts. Total includes page load.

## Measure the dashboard

The dashboard pass uses JavaScript and measures three initial API loads from the first API request to the last response. It then times ten visibility refreshes through the final session response, including API body bytes before compression and excluding headers and rendering.

For initial loads alone including 50,000 entries, run `WAYSTONE_DASHBOARD_ONLY=true WAYSTONE_PROFILE=browser "$TMPDIR/profile" -test.run 'TestRedirectProfile/.*/^(1000|10000|50000)$' -test.v`. Each `body` line measures response bytes for one additional GET without following redirects.

Waystone keeps up to 1,024 opaque directory revisions in memory, one per recently active account. A tab revalidates its session on return. If the account, directory and visit counts still match, the client keeps the existing directory and filters. The next load uses ordered pages of up to 500 items. An edit during a load triggers one retry from the beginning. A second change produces a reload prompt. Count updates affect rankings only and are picked up on the next refresh. Keep one process per database. Redirects always use live database reads.

Keep new tests small. Run these profiles when investigating performance or checking a release. Shared CI machines are unsuitable for hard latency thresholds.
