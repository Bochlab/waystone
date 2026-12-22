# REST API and MCP

[Create a link with curl](#rest-quick-start) · [Connect an AI client](#optional-mcp-server) · [Endpoint reference](#endpoints) · [Compatibility](compatibility.md)

Open **API tokens & MCP** to create a named token for one integration. Copy it when it appears. The database stores a digest. Tokens have the current permissions of their owner, work until revoked and cannot manage accounts or issue other tokens. Use a regular account for personal shortcuts. Reserve administrator tokens for shared shortcuts and provider management.

![API tokens and MCP setup with the server URL and a copyable Codex configuration](assets/token.webp)

Set `WAYSTONE_URL` to your origin (for example `https://go.example.com`) and load `WAYSTONE_TOKEN` from a secret manager or an interactive prompt. Use HTTPS outside loopback. Do not put tokens in URLs, screenshots, shell history or committed configuration.

## REST quick start

Open **API tokens & MCP → Try the API with curl** for commands with your server address filled in. The examples below create a personal shortcut, preview the destination and search the directory.

```sh
curl -fsS "$WAYSTONE_URL/api/shortcuts" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --json '{
    "provider": "go", "keyword": "repo", "name": "Repository",
    "url": "https://github.com/{1}/{2}", "icon": "github",
    "aliases": ["gh"], "tags": ["code"],
    "personal": true, "favorite": true
  }'

curl -fsS -G "$WAYSTONE_URL/api/resolve" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --data-urlencode 'provider=go' --data-urlencode 'q=repo bochlab waystone'

curl -fsS -G "$WAYSTONE_URL/api/shortcuts" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" --data-urlencode 'q=code'
```

Resolution returns `{"url":"https://github.com/bochlab/waystone","suggestions":[],"message":""}`. An unmatched query returns the provider’s fallback URL if configured. Otherwise it returns an empty URL, a message and up to five suggestions for signed-in users. The preview does not increment counters or fetch the target. Browser navigation uses `GET /s/go?q=repo+bochlab+waystone` and receives a 302 on success. Never forward an API token to the destination.

An administrator can add a provider for GitHub searches.

```sh
curl -fsS "$WAYSTONE_URL/api/providers" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --json '{
    "key": "git", "name": "GitHub", "enabled": true,
    "template": "https://github.com/search?q={q}"
  }'
```

## Endpoints

Send JSON with `Content-Type: application/json` on POST and PUT. Shortcut and provider lists are arrays. Use the string `id` from a list or save response in item paths. PUT replaces editable fields with one exception for [icons](#icons). Include the existing values you want to keep. Successful saves return the stored item and successful deletions return 204. Errors use `{"error":"message"}` for invalid data (400), missing authentication (401), insufficient permission (403), unknown items (404) and conflicts (409).

| Method and path | Behavior |
| --- | --- |
| GET `/api/session` | Current user, role and capability flags |
| GET `/api/icons` | Bundled icons keyed by identifier, with display names and optional aliases |
| GET `/api/providers` | List providers, including disabled entries |
| POST `/api/providers` | Create a provider as administrator |
| PUT or DELETE `/api/providers/{id}` | Replace or delete as administrator. Move shortcuts before deletion. The default go key is permanent. |
| GET `/api/shortcuts?q=term&limit=50&offset=0` | List a page of visible shortcuts. Each search word must occur somewhere in the metadata, aliases or URL. Matching ignores case and word order. All parameters are optional. |
| POST `/api/shortcuts` | Create a shortcut. Defaults to provider go, personal for regular users and shared for administrators. |
| PUT or DELETE `/api/shortcuts/{id}` | Replace or delete your personal entry or, as administrator, a shared entry |
| PUT `/api/shortcuts/{id}/favorite` | Set `{"favorite":true}` or false for the current account |
| GET `/api/resolve?provider=go&q=nas` | Preview a match or suggestions |
| GET `/api/diagnostics` | Signed-in administrators can request a [support summary](support.md#collect-diagnostics) in the `summary` field. Open mode is excluded. |
| GET `/api/metrics` | [Aggregate operational metrics](performance.md#operational-metrics) for signed-in administrators. Disabled by default. |
| GET `/api/discovery` | Administrators can check sync status for each configured source. Returns `[]` when disabled. |
| GET `/api/export?format=yaml` | Download YAML or JSON for this account. Defaults to version 1. Add `&version=2` to keep icon selections. Append `&parts=true` for an ordered JSON array of complete file strings from one snapshot in the requested version. Wait for the complete array before using any file. |
| POST `/api/import/preview` | Check one file in a read-only snapshot. Returns `providers` and `shortcuts` counts, or the first conflict. |
| POST `/api/import` | Send `{"data":"...file contents..."}` as for preview. Checks the file again and commits it atomically. Returns counts. See [transfer rules](backup.md). |
| GET `/healthz` and `/readyz` | Unauthenticated liveness and database readiness |

### Shortcut previews

`GET /api/resolve` and MCP `resolve_shortcut` return the destination in `url` or a message and up to five visible `suggestions` by default. Pass `limit` from 1 to 50 to adjust the number of suggestions. Previews never count visits.

For a signed-in user, a [local miss](shortcuts.md#unknown-keywords) can include `missingKeyword`. For example, `Potos holiday album` returns `"missingKeyword":"potos"` when `potos` has no active match. Use this optional field to prefill a new shortcut after the user chooses to create one. Normal validation and permissions apply when saving.

The field is absent for invalid keywords, unavailable providers, external fallbacks and existing shortcuts that need arguments.

### Icons

Call `GET /api/icons` or MCP `list_icons` with your usual credentials. The response is a catalog such as `{"proxmox":{"name":"Proxmox VE","aliases":["pve","Proxmox Virtual Environment"]}, "generic-server":{"name":"Server"}}`. It contains no directory data.

Use an exact identifier in the optional `icon` field on a shortcut or provider. For example, send `"icon":"proxmox"` to select Proxmox VE. Unknown identifiers, file paths and image URLs fail validation. With REST, this returns 400.

- Omit `icon` on create for [automatic matching](shortcuts.md#choose-an-icon). Lists omit the field for automatic entries.
- Omit it on update to keep the current selection. Send `"icon":""` to reset. Include the rest of the editable fields on every update.
- You need permission to edit the entry. Discovered shortcuts always use automatic matching.

### Limits and pagination

Shortcut lists and searches return up to 500 items by default. Set `limit` from 1 to 500 and `offset` to the number of matching items to skip. For example, request `/api/shortcuts?limit=100&offset=100` for the second page. Continue until a page contains fewer than `limit` entries. Results are ordered by provider and keyword, with personal entries first for equal keys. Use an export for a consistent snapshot while others are editing.

An account can have 1,000 personal shortcuts. Existing entries above the limit remain editable. New personal shortcuts and moves into the personal directory return 409 at the limit. Shared and discovered shortcuts are separate.

The server enforces same-origin browser writes. The encoded JSON body is limited to 128 KiB, or 1 MiB for imports. Larger requests return 413. Use the dedicated preview path to check a file. Older servers ignore unknown query parameters on `POST /api/import` and commit the file.

Up to four accounts can upload one file each at a time. Waystone processes one complete import or preview alongside one export. A busy transfer or a sign-in rate limit returns 429 with `Retry-After` in seconds. An unrecognized hostname returns 421. See [network access](deployment.md#network-access).

Providers and shortcuts accept an optional [`icon` ID](#icons). Provider fields are `key`, `name`, `enabled` and `template`. Leave the template empty for suggestions or use an HTTP(S) search URL containing `{q}`. A shortcut takes `provider` (key), `keyword`, `name`, `url`, optional `category`, string arrays `aliases` and `tags`, and booleans `personal` and `favorite`. The server assigns `id` and `uses`. Keywords, aliases and provider keys use 1–64 ASCII letters, digits, dots, underscores and hyphens, starting with a letter or digit. They are saved lowercase. Use at most 20 tags and 20 aliases. Names are at most 120 bytes, categories and tags 64 bytes, URLs and queries 4096 bytes. URL placeholders can only appear after the host. [Template examples](shortcuts.md#url-parameters).

For an unfiltered walk, use `?limit=500&after=LAST_ID` instead of an offset after the first page. Supply the final visible item ID from the preceding page. Omit `q` and `offset`. A missing or no-longer-visible position returns 409. Restart the walk after a concurrent change.

### Browser sessions

`GET /api/session` returns `setupRequired`, `setupKeyRequired`, `open`, `anonymous`, `oidc`, `mcp` and either a `user` or `null`. The user has `id`, `username`, `admin`, `owner`, `local` and `suspended` fields. Administrators also receive `oidcRedirectURI` when a public origin is configured. In open mode, visitors have owner access. Anonymous resolution grants access only to shared destinations and provider fallbacks, without suggestions.

Signed-in sessions include two opaque values. The account’s `directoryRevision` tracks edits and `usageRevision` tracks committed visit counts. A tab checks both values and the account ID before reusing its directory. A restart, eviction or relevant write requires a fresh fetch. If `directoryRevision` changes during pagination, discard the partial result and restart. Count changes alone do not move cursors. The dashboard sends `X-Waystone-Account` with directory loads, edits and transfers to reject requests for a different account (409). This optional consistency check never grants access.

Use a same-origin browser session for account management. API tokens cannot change accounts or issue new tokens.

| Method and path | Request or result |
| --- | --- |
| POST `/api/setup` | Set `username`, `password`, `open` and `anonymous`. Include `setupKey` if required. Only available on first run. |
| POST `/api/login` or `/api/logout` | Send `username` and `password` to sign in or `{}` to sign out. |
| GET `/auth/oidc` and `/auth/callback` | Start and finish [OIDC sign-in](sso.md). The optional `next` on sign-in accepts a local `/s/` URL. |
| PUT `/api/password` | Send `currentPassword` and the new `password` for a local account. |
| PUT `/api/settings` | Administrators set `anonymous`. On an open instance, adding `username` and `password` enables authentication and revokes existing tokens. |
| GET or POST `/api/users` | Administrators list users or create a local user with `username`, `password` and `admin`. |
| PUT `/api/users/{id}/suspension` | Administrators send `{"suspended":true}` to block access and revoke sessions and tokens, or false to allow a fresh sign-in. Excludes yourself and the owner. Returns 204. |
| DELETE `/api/users/{id}` | Remove an account as an administrator. |
| GET or POST `/api/tokens` | List your token metadata or send `name` to create one. Only the create response contains `token`. |
| DELETE `/api/tokens/{id}` | Revoke one of your tokens. |

## Discovered shortcuts

[Discovery](discovery.md) adds shared entries under `go`. The optional `source` field is `docker` or `kubernetes`. A shortcut with `stale: true` is unavailable. Both fields are read-only. You can search for these links, resolve active ones and mark favorites. Change their destinations in the source deployment. Only administrators can delete unavailable entries.

Each object in `GET /api/discovery` includes `source`, `status` (`pending`, `ok` or `error`), active `count` and `skipped` from the last successful sync in this process. The UTC timestamp `lastSync` appears after the first success. During an outage the saved links remain active, even across restarts.

## Optional MCP server

1. Set `WAYSTONE_MCP=true` and restart Waystone. With Compose, add it to `.env` and run `docker compose up -d`.
2. In **API tokens & MCP**, create a token and store it securely. Set `WAYSTONE_TOKEN` in the environment that starts your client. For a remote client, set it on the remote host.
3. Choose [Codex](#codex), [Claude Code](#claude-code) or [Copilot](#copilot) and copy the configuration into the file shown. If it already contains other servers, add only the Waystone entry. The copied URL uses the address in your browser. Check that the client can reach it.
4. Restart the client and try a request. If using the examples below, replace `https://go.example.com` with your Waystone origin first.

> Create a personal Waystone shortcut called Photos with keyword `photos` under `go` for `https://photos.example.com/`. Look up Immich with `list_icons` and set that icon. Ask before replacing anything. Preview `go photos` and show me the destination.

The `/mcp` endpoint uses stateless Streamable HTTP. Every request needs a bearer token, including on an open installation. Keep client approvals enabled for changes. External clients may send your directory contents to their model providers.

### Codex

In `~/.codex/config.toml`, use the [HTTP MCP configuration](https://developers.openai.com/codex/mcp/). Export the token in the environment that launches Codex.

```toml
[mcp_servers.waystone]
url = "https://go.example.com/mcp"
bearer_token_env_var = "WAYSTONE_TOKEN"
```

### Claude Code

The [Claude Code MCP configuration](https://code.claude.com/docs/en/mcp) supports environment expansion. In a trusted project’s `.mcp.json`, reference the environment variable and approve the server when prompted.

```json
{
  "mcpServers": {
    "waystone": {
      "type": "http",
      "url": "https://go.example.com/mcp",
      "headers": {"Authorization": "Bearer ${WAYSTONE_TOKEN}"}
    }
  }
}
```

### Copilot

Use the [Copilot user configuration](https://code.visualstudio.com/docs/agents/reference/mcp-configuration) in `~/.copilot/mcp-config.json` or `$COPILOT_HOME/mcp-config.json` if set. To limit the available tools, replace `"*"` with specific [tool names](#tools).

```json
{
  "mcpServers": {
    "waystone": {
      "type": "http",
      "url": "https://go.example.com/mcp",
      "headers": {"Authorization": "Bearer ${WAYSTONE_TOKEN}"},
      "tools": ["*"]
    }
  }
}
```

### Tools

For a successful call, read the JSON in the first text block. Object results such as `list_icons` also include `structuredContent`. With the [2025 protocol](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#structured-content), clients expect that field to be an object. Waystone includes structured arrays and strings for list, search and delete results starting with [MCP 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/changelog).

| Tool | Arguments |
| --- | --- |
| `list_icons` | Empty object. Returns the [icon catalog](#icons). |
| `list_providers` | Empty object |
| `list_shortcuts` | `{}` or optional [pagination](#limits-and-pagination) such as `{"limit":50,"offset":0}` |
| `search_shortcuts` | `{"query":"photos"}` with the same optional `limit` and `offset` |
| `resolve_shortcut` | `{"provider":"go","query":"repo bochlab waystone"}` |
| `create_shortcut`, `update_shortcut` | Complete shortcut fields including `personal` and optional `icon`. Supply `id` for update only. Omit `uses`. |
| `save_provider` | Provider fields including optional `icon`. Supply an existing `id` to update. Administrator only. |
| `delete_provider` | `{"id":"..."}` for an empty non-default provider. Administrator only. |
