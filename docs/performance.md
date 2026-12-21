# Redirect performance

## Investigate a slow lookup

Use a **synthetic shared keyword** and a small, fast page you control on the local network. Check the expected destination privately. Do not share URLs, query text, IP addresses, cookies, tokens, HAR files, proxy logs or browser recordings.

1. Open the local page directly. Then type the shortcut in your normal profile. Repeat after a quiet period and at least 20 times warm. In browser network tools, preserve the navigation across redirects. A hit has **one** Waystone document request, a 302 and no script. A login, miss, extra HTTP-to-HTTPS hop or request to a different host has a different path. Register the final HTTPS origin directly.
2. Compare Enter to dispatch, DNS, TCP, TLS, waiting for response headers, the redirect handoff and the **destination** connection and load. Check for name resolution retries, IPv6 reachability, proxy authentication, cold starts and extensions if dispatch or connection setup dominates. Try a clean profile. Compare the same destination on the same network.
3. Where anonymous shared lookups are **already** enabled, time a GET without following redirects. Otherwise use the signed-in browser timing panel. Keep authentication enabled. The following command discards the body and prints only status and cumulative seconds. Verify the exact Location privately in the browser. A 302 to sign-in is not a hit.

```sh
curl -sS -o /dev/null -w 'status=%{response_code} dns=%{time_namelookup} connected=%{time_connect} secure=%{time_appconnect} first=%{time_starttransfer} total=%{time_total}\n' \
  'https://go.example.com/s/go?q=photos'
```

4. Compare the public origin with a trusted loopback connection to the **same** backend, using the same test entry. Subtract adjacent timestamps to estimate transport stages. A proxy's upstream response time can separate backend wait from proxy work. Disable proxy caching and avoid logging paths, query strings or credentials. If both paths are slow, check database waits, disk latency and concurrent imports or discovery. Keep SQLite on local storage with reliable locking.
5. If the HTTP wait is much longer than the [lookup metrics](#operational-metrics), test from a separate local client. The lookup timer starts after request dispatch. Under concurrent writes, check CPU throttling, CPU affinity and overrides such as `GOMAXPROCS=1`. Compare with the [Go runtime default](https://pkg.go.dev/runtime#GOMAXPROCS) before changing capacity.
6. Report only version, browser, engine, approximate catalog size, access mode, sample sizes, stage medians and p95s for cold and warm tests. Include the direct destination control. A local benchmark cannot establish why another installation paused.

## Visit counts

A hit reads the current account, provider and shortcut from the database. No destination cache is needed. One worker batches usage increments by provider and shortcut ID for 25 ms. It commits both counters together and drains pending visits on graceful shutdown. Counts and usage rankings may lag briefly. If a shortcut is deleted before accounting, neither counter receives that visit. Previews never enqueue a visit.

A crash, failed transaction or overload can lose counts. Up to 1,024 distinct pairs can wait while a batch writes. Additional pairs are dropped until space is available. The worker uses a one-second database context and emits at most one generic warning per minute. A slow driver can outlast that deadline. Lookups never wait for a counter result. Database read errors still fail the request.

The first successful `go` lookup immediately blocks imports that would replace that provider. The same worker saves this flag separately from the counters and retries a failed save on the next batch. After a crash or storage failure before either write commits, review the default provider before importing.

## Operational metrics

Set `WAYSTONE_METRICS=true` and restart to enable `GET /api/metrics`. In Helm use `metrics: true`. A signed-in administrator can open the path on the Waystone origin or use an administrator API token over HTTPS. That token also grants write access. Keep it private. Open mode, ordinary accounts and signed-out visitors cannot read these statistics. When disabled the endpoint returns 404. Nothing is sent elsewhere.

The JSON contains process totals since startup. Take two samples and subtract to inspect a time interval. Discard the interval across a restart.

- `navigation` counts address-bar lookups. `preview` combines REST previews and MCP `resolve_shortcut` calls. A destination, including an external fallback, counts as a hit. No destination counts as a miss. Validation and storage failures count as errors. Sign-in prompts and rejected credentials do not count.
- `latency` contains separate bucket counts for up to 5 ms, over 5 through 15, over 15 through 25, over 25 through 30, over 30 through 100 and above 100. `boundsMs` lists the inclusive upper bounds. For example, sum the last three counts and divide by all six for the share exceeding 25 ms. HTTP timing covers session lookup through resolution. MCP timing covers the resolver only. Neither includes the destination or asynchronous counter commits.
- `counterFailures` counts lost visits from overload or failed writes. Compare with navigation hits. `database` gives pool `limit`, `open` and `inUse` connections, total `waits` for a connection and accumulated `waitMs`. Look for sustained growth in waits alongside slow lookups. These waits exclude SQL execution and lock time. SQLite totals combine one writer and four query-only connections. PostgreSQL reserves four connections each for reads and writes.
- `discovery` lists configured sources, status, counts and `lastSync` in UTC. A missing timestamp means no successful refresh since startup. Investigate errors and timestamps older than several one-minute intervals. The last complete snapshot remains available after a failed poll.

## Reproduce the workload

From a clean development shell, [build the UI](deployment.md#build-from-source) and install the e2e dependencies and Chromium. Set `WAYSTONE_TEST_DATABASE_URL` only to a **disposable** PostgreSQL database where the role can create schemas. Without it the PostgreSQL cases skip. Choose a disk-backed temporary directory on the test storage. Run the two passes separately, outside normal CI.

```sh
export TMPDIR="$(mktemp -d "$HOME/waystone-profile.XXXXXX")"
CGO_ENABLED=0 go test -c -o "$TMPDIR/profile" .
WAYSTONE_PROFILE=http "$TMPDIR/profile" -test.run TestRedirectProfile -test.v
WAYSTONE_PROFILE=browser "$TMPDIR/profile" -test.run 'TestRedirectProfile/.*/^(10|1000|10000)$' -test.v
```

For browser coverage at all five catalog sizes, remove `/.*/^(10|1000|10000)$` from the browser test filter. To compare metrics overhead, repeat the HTTP command with `WAYSTONE_METRICS=true` and then `false`, alternating the order between runs. To isolate 10,000 entries use `-test.run 'TestRedirectProfile/.*/^10000$'`.

The HTTP pass seeds 10, 100, 1,000, 10,000 and 50,000 entries. A real loopback client checks the status, exact Location and no-store policy without following the redirect. Each profile line gives engine and size, case, request count, requests/second, allocated bytes/request and aggregate pool wait milliseconds/request. Allocation includes the test client and concurrent work. Following rows give nearest-rank p50, p95 and p99 in milliseconds for the full handler, first response byte and completed HTTP response.

- Cold closes idle HTTP and database connections between requests. It does not flush OS or database caches. Warm uses keep-alive and a signed-in session. Anonymous, personal, override, alias and parameter cases use the same directory.
- Mixed uses eight concurrent signed-in clients plus a loop alternating a favorite edit and a changed discovery snapshot, with a 5 ms pause per iteration. This is deliberately heavier than the normal one-minute discovery interval. At 10,000 entries, `writes8` adds a separate 1,000-hit stress run with eight readers and eight favorite writers, each pausing 1 ms between writes.
- Miss measures the browser's initial local miss response. Suggest measures the separate signed-in preview for a typo. With few samples, upper percentiles represent the maximum.
- The browser pass uses Chromium with JavaScript disabled for navigation, a separate local destination and a loopback TLS reverse proxy with a test certificate. Cold creates fresh browser contexts. Warm skips the first navigation. Unavailable timing phases are omitted. Dispatch includes automation overhead. Handoff ends when the destination request starts. Total includes page load. The dashboard pass uses JavaScript and measures three initial API loads from the first API request to the last response. It then times ten visibility refreshes through the final session response, including API body bytes before compression and excluding headers and rendering.

For initial loads alone including 50,000 entries, run `WAYSTONE_DASHBOARD_ONLY=true WAYSTONE_PROFILE=browser "$TMPDIR/profile" -test.run 'TestRedirectProfile/.*/^(1000|10000|50000)$' -test.v`. Each `body` line measures response bytes for one additional GET without following redirects.

Waystone keeps up to 1,024 opaque directory revisions in memory, one per recently active account. A tab revalidates its session on return. If the account, directory and visit counts still match, the client keeps the existing directory and filters. The next load uses ordered pages of up to 500 items. An edit during a load triggers one retry from the beginning. A second change produces a reload prompt. Count updates affect rankings only and are picked up on the next refresh. Keep one process per database. Redirects always use live database reads.

Keep new tests small. Run these profiles when investigating performance or checking a release. Shared CI machines are unsuitable for hard latency thresholds.
