# Compatibility before 1.0

Keep browser registrations and automation working through upgrades. Check the release notes for the version you run. The current guides may describe additions awaiting release.

## What integrations can rely on today

| Interface | Behavior and guidance |
| --- | --- |
| [Browser searches](browser.md) | Use `GET /s/{provider}?q=%s`. The browser substitutes the encoded query. Managed Chrome uses `{searchTerms}` in its policy. The default key `go` is permanent. An authorized match returns one uncached 302 without JavaScript. Sign-in, missing arguments and misses can open a page instead. A configured search fallback can receive unmatched input. |
| [REST](api.md#endpoints) | Keep the documented methods, paths and JSON types. Send only documented request fields and tolerate additional response fields. Treat IDs and revisions as opaque. Branch on HTTP status, never the wording of an error. Recheck permissions after account changes. |
| [MCP](api.md#optional-mcp-server) | When enabled, use Streamable HTTP at `/mcp` with a bearer token. Discover available tools and their schemas. Allow for additional tools. Read the [JSON text result](api.md#tools) when `structuredContent` is absent. REST and MCP previews never count visits. |
| [Directory files](backup.md#portable-directory-files) | Import version 1 or 2 as one JSON or YAML document per file. Only version 2 supports icon IDs. Unknown versions and fields fail validation. Import numbered parts in order. New entries receive fresh IDs and zero counts. Use a database backup to retain accounts, IDs and counts. |
| [Environment](deployment.md#configuration) | Use documented `WAYSTONE_*` names, accepted values and defaults. Preserve your environment alongside a backup. Review default changes before upgrading. |
| [Discovery](discovery.md) | Keep the explicit `waystone.keyword` label or `waystone.bochlab.dev/keyword` annotation. Check optional metadata precedence and confirm the next sync succeeds before removing old metadata. |
| [Helm](kubernetes.md#check-and-upgrade) | Keep the values file, Secret references and chart version together. Review changed keys, types, defaults and volume settings. Render and compare the new chart with your values before applying it. |

## Migration examples

- If an administrator renames a provider from `git` to `code`, update the saved URL from `/s/git?q=%s` to `/s/code?q=%s` and update managed policies. The browser activation word can remain `git`. Test an existing alias in a signed-in profile. Changing only the display name leaves the URL intact.
- For large unfiltered REST lists, keep the first `?limit=500` request. On versions with [cursor pagination](api.md#limits-and-pagination), replace `?limit=500&offset=500` with `?limit=500&after=LAST_ID` using the last ID returned. Restart on 409. Offset pagination remains available, including for search.
- Keep `GET /api/export?format=json` for one version 1 document. Add `&version=2` to include icon selections when both installations support them. To migrate to split files, add `&parts=true` and parse the outer JSON array. Save each string as its own file. Never import the array itself.
- REST and MCP clients can omit [`icon`](api.md#icons) on updates to preserve a saved choice. Send an empty string to clear it. Use the catalog identifier in integrations, since image filenames can change between builds.

## Deprecation policy

The [maintenance policy](support.md#maintenance-policy) explains which releases receive fixes.

Avoid intentional breaks in patch releases. For a breaking change in a later 0.x minor, ship a replacement and retain the old behavior for at least one stable release where safe. Keep saved browser URLs working through a server-side alias if paths change. Introduce a new file version for incompatible exports and retain a version 1 reader or provide a converter.

Announce deprecations in the tracking issue, affected guide and release notes. Include the affected versions, old and new behavior, earliest removal version, a before-and-after example, verification steps and a [rollback procedure](backup.md#upgrades-and-changing-engines). Repeat the notice at removal. Urgent privacy, security or data-loss fixes may shorten the overlap. Explain the exception and immediate action in the advisory or release notes when safe to disclose.
