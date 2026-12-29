# Redirect performance

A successful address-bar lookup returns one uncached 302 without JavaScript. The resolver reads the current destination on every hit. Previews never count visits. Personal hits and overrides count toward the personal shortcut only. The provider total includes shared hits and fallback searches.

## Investigate a slow lookup

In the browser’s Network panel, enable **Preserve log**. Compare a synthetic shortcut with its direct destination, once cold and over 20 repeats. Check [browser setup](browser.md), DNS, TLS and proxy redirects before measuring the resolver. Measure the destination separately.

If anonymous navigation is already enabled, time a shared shortcut without following the redirect. Otherwise use the signed-in browser.

```sh
curl -sS -o /dev/null -w 'status=%{response_code} first=%{time_starttransfer} total=%{time_total}\n' \
  'https://go.example.com/s/go?q=photos'
```

Share only versions, engine, directory size and timings. Keep addresses, queries, logs and credentials private.

## Visit counts

Writes batch every 25 ms. Graceful shutdown flushes pending visits. Crashes, failed writes, deletion or a full queue (1,024 distinct pairs) can lose counts. After failures, check the default provider before importing.

## Operational metrics

Enable `WAYSTONE_METRICS=true` (Helm `metrics: true`) and restart. Compare two administrator samples from `/api/metrics` in the same process. Open mode is excluded. Disabled servers return 404.

- `navigation` tracks browser lookups and `preview` tracks REST and MCP. Latency buckets exclude destinations and visit writes. Each `boundsMs` value is an inclusive upper limit. The last bucket covers over 100 ms.
- `counterFailures` tracks dropped visits. Rising `database.waits` and `waitMs` signal pool contention. `discovery` includes the last successful sync.

## Reproduce the workload

Follow [local development and test setup](../CONTRIBUTING.md#local-development) for the embedded UI and Playwright. Set `WAYSTONE_TEST_DATABASE_URL` only for a disposable PostgreSQL database with schema creation rights. Otherwise PostgreSQL skips. Use disk-backed temporary storage and compare builds on the same host, outside CI.

```sh
export TMPDIR="$(mktemp -d "$HOME/waystone-profile.XXXXXX")"
CGO_ENABLED=0 go test -c -o "$TMPDIR/profile" .
WAYSTONE_PROFILE=http "$TMPDIR/profile" -test.run TestRedirectProfile -test.v
WAYSTONE_PROFILE=browser "$TMPDIR/profile" -test.run 'TestRedirectProfile/.*/^(10|1000|10000)$' -test.v
```

- HTTP tests 10 through 50,000 entries. Compare handler, first-byte and completed-request p50/p95/p99. Cold closes idle connections while preserving system caches. Warm reuses them. `miss` and `suggest` time the initial page and signed-in preview separately.
- `mixed` runs eight readers alongside favorite edits and discovery changes. At 10,000 entries, `writes8` adds eight writers. Alternate `WAYSTONE_METRICS=true` and `false` to measure overhead.
- Chromium compares direct, redirected and proxied navigation with JavaScript disabled. Handoff ends when the destination request starts. The dashboard pass enables JavaScript and measures API time and uncompressed body bytes. Set `WAYSTONE_DASHBOARD_ONLY=true` to skip the navigation loops. The dashboard pass measures three initial loads and ten paired returns, unchanged and after one confirmed visit. The lookup and count checks run outside the measured page requests.

Remove the size filter for all browser workloads.
