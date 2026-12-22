# Redirect performance

A working shortcut takes **one request to Waystone**. It returns an uncached HTTP 302. Your browser opens the destination without running any Waystone JavaScript.

## Investigate a slow lookup

1. Create a test shortcut to a small page on your network. Open the page directly, then use the shortcut in the same browser.
2. In the browser’s Network panel, enable **Preserve log**. Check that Waystone redirects straight to the expected page. An extra redirect to HTTPS or sign-in adds another trip.
3. Compare the first lookup after a pause with 20 repeat lookups. Find where the time goes.

| Slow stage | What to check |
| --- | --- |
| Before the request | Try a clean browser profile and verify the [search URL](browser.md). |
| Connection | Check DNS, IPv6, TLS and proxy authentication. |
| Waiting for Waystone | Compare proxy and backend timings with [lookup metrics](#operational-metrics). Check database waits, disk latency and CPU limits. |
| After the 302 | Time the destination directly. Check its DNS and page load. |

If anonymous access is **already enabled**, time a shared shortcut without following the redirect. Otherwise use the signed-in browser.

```sh
curl -sS -o /dev/null -w 'status=%{response_code} first=%{time_starttransfer} total=%{time_total}\n' \
  'https://go.example.com/s/go?q=photos'
```

Share only the version, browser, database engine, approximate directory size and timing summaries. Keep addresses, queries, credentials, logs and recordings private.

## Visit counts

Waystone reads the current destination on every lookup. Successful visits update both counters in 25 ms batches. Rankings may briefly lag. Previews never count.

Graceful shutdown flushes pending visits. A crash, failed write, deleted shortcut or full queue (1,024 distinct pairs) can lose counts. After a crash or storage failure, check the default `go` provider before importing a directory.

## Operational metrics

Set `WAYSTONE_METRICS=true` (Helm `metrics: true`) and restart. Open `/api/metrics` as a signed-in administrator. Open mode is excluded. The endpoint returns 404 when disabled.

Compare two samples from the same process. The counters reset on restart.

- `navigation` tracks browser hits, misses and errors. `preview` tracks REST and MCP previews.
- `latency` counts requests in separate buckets. `boundsMs` gives each upper limit. The last bucket holds requests over 100 ms. Timings exclude the destination and visit writes.
- `counterFailures` counts lost visits from overload or failed writes. Rising `database.waits` and `waitMs` indicate competition for connections.
- `discovery` shows source status and the last successful sync.

## Reproduce the workload

[Run the local benchmarks](profiling.md) to compare SQLite and PostgreSQL, cold and warm requests, and directories of up to 50,000 shortcuts.
