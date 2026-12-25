# Compatibility

## Promises for 0.x

Until 1.0, Waystone promises three things.

1. **Saved browser URLs keep working**, as long as you keep the same origin and provider key.
2. **Saved data migrates on upgrade.** A new version updates your database when it starts.
3. **Old export files still import.** This covers versions 1 and 2, in JSON and YAML.

Everything else can change in a 0.x release. The release note says what breaks and what to do. The guides can describe features awaiting release.

## Draft for 1.0, may change

This is the plan for the 1.x line. Do not rely on it yet.

Waystone keeps a single executable, embedded SQLite and a writable data directory as the default. PostgreSQL remains optional. Supported upgrades migrate saved data at startup. Keep the public origin and provider keys unchanged to preserve browser registrations.

| Interface | Planned for 1.x |
| --- | --- |
| [Browser searches](browser.md) | Keep `GET /s/{provider}?q=%s` and the default key `go`. The browser substitutes the encoded query. Managed Chrome uses `{searchTerms}`. An authorized hit takes one uncached 302 without JavaScript. Edits apply to the next lookup. Sign-in, missing arguments and misses can open a page. |
| [Keywords and aliases](shortcuts.md) | Match a keyword or alias within its provider, case-insensitively. Your personal matches take priority over shared ones. Other accounts, including administrators, cannot see or resolve your personal entries. Anonymous lookup, when enabled, uses shared entries and provider fallbacks only. Open access shares one owner identity. A miss stays local unless the provider has a search URL. |
| [Arguments](shortcuts.md#url-parameters) | `{q}` expands the remaining text, `{1}` through `{9}` select whitespace-separated words. Values are encoded as individual URL components. A provider fallback receives the full unmatched query. Missing required arguments do not trigger fallback. |
| [REST](api.md#endpoints) | Preserve documented methods, paths, fields, JSON types, status meanings and bearer authentication. Send documented fields, accept additional response fields and treat IDs and revisions as opaque. Branch on the HTTP status. Error wording can change. Recheck permissions after account changes. Read-only tokens remain restricted to reads and previews. |
| [MCP](api.md#optional-mcp-server) | Preserve optional Streamable HTTP at `/mcp`, bearer authentication, documented tool names, required arguments, result types and [JSON text results](api.md#tools). Discover tools and allow additions. REST and MCP previews never visit the destination or increment counts. |
| [Directory files](backup.md#portable-directory-files) | Keep version 1 and 2 JSON and YAML readers, one document per file. Unknown versions and fields fail validation. Import numbered parts in order. Only v2 carries manual icon selections. New entries get fresh IDs and zero counts. Use a database backup to retain accounts, IDs and counts. |
| [Icons](api.md#icons) | Preserve saved catalog IDs and their meaning across REST, MCP and v2 imports. If artwork changes, keep the ID or a compatible mapping. Omission preserves an existing selection and an empty string clears it. |
| [Configuration](deployment.md#configuration) | Retain documented `WAYSTONE_*` names, accepted values and defaults. New integrations are optional. Preserve configuration and secrets with backups. |
| [Discovery](discovery.md) | Require installation and service opt-in. Keep the `waystone.keyword` Docker label, `waystone.bochlab.dev/keyword` Kubernetes annotation, documented metadata precedence and complete-snapshot behavior. A failed poll keeps the last complete snapshot. |
| [Docker](deployment.md#docker-compose) | Preserve the image’s `/data` volume, container port 8080, non-root operation and documented Compose settings. Pin image versions and reuse the data volume. |
| [Helm](kubernetes.md#check-and-upgrade) | Retain documented values, types, defaults, Secret references and persistence behavior. Render the new chart with your saved values before applying. |

Layouts, ranking and ordering of suggestions, exact messages, generated asset paths and internal database schemas can evolve. Use supported APIs and exports for integrations. Direct database queries and in-place schema downgrades are outside the contract.

## Migration examples

- If an administrator renames a provider from `git` to `code`, update the saved URL from `/s/git?q=%s` to `/s/code?q=%s` and update managed policies. The browser activation word can remain `git`. Test an existing alias in a signed-in profile. Changing only the display name leaves the URL intact.
- For large unfiltered REST lists, keep the first `?limit=500` request. On versions with [cursor pagination](api.md#limits-and-pagination), replace `?limit=500&offset=500` with `?limit=500&after=LAST_ID` using the last ID returned. Restart on 409. Offset pagination remains available, including for search.
- Keep `GET /api/export?format=json` for one version 1 document. Add `&version=2` to include icon selections when both installations support them. To migrate to split files, add `&parts=true` and parse the outer JSON array. Save each string as its own file. Never import the array itself.
- REST and MCP clients can omit [`icon`](api.md#icons) on updates to preserve a saved choice. Send an empty string to clear it. Use the catalog identifier in integrations, since image filenames can change between builds.

## Deprecation policy

The [maintenance policy](support.md#maintenance-policy) explains which releases receive fixes.

**Before 1.0 a clean break is fine.** The release note says what breaks and what to do. The three promises above still hold.

The draft for 1.x is stricter.

- **Patch releases** correct defects without intentional public interface changes.
- **Minor releases** may add compatible endpoints, tools, optional fields or settings. Existing clients, files and registrations must continue to work. A deprecation in 1.x keeps the old behavior throughout 1.x.
- **Major releases** may remove deprecated behavior after advance notice, a documented replacement and a tested migration and rollback path. Keep server-side aliases for replaced browser paths where possible. Use a new file version for incompatible changes.

Announce a breaking change with one release note entry: what changes, what to do and [how to go back](backup.md#upgrades-and-changing-engines). Urgent privacy, security or data-loss fixes may need a breaking change before the next major release. Explain them the same way.
