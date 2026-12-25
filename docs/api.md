# REST API and MCP

[REST reference](https://waystone.bochlab.dev/api/) · [MCP tools](https://waystone.bochlab.dev/api/mcp/) · [Connect an AI client](#optional-mcp-server)

Open **API tokens & MCP**. Create a named token for one integration and copy it when it appears. Waystone stores a digest. Choose **Read-only** (the initial UI selection) to list, search, preview or export what you can see. This includes your personal entries. Read-only tokens cannot write, change favorites, import or use counted `/s/` routes. Use `/api/resolve` or MCP `resolve_shortcut` instead. Writes return HTTP 403 or an MCP tool error. **Read/write** inherits your current permissions. Existing tokens keep this access. Revoke and replace a token to change access. Use a regular account for personal shortcuts. Reserve administrator tokens for shared links and provider changes.

![API tokens showing read-only and read/write access, with an MCP server URL and copyable Codex configuration](assets/token.webp)

Set `WAYSTONE_URL` to your origin, such as `https://go.example.com`. Load `WAYSTONE_TOKEN` from a secret manager or interactive prompt. Use HTTPS outside loopback. Keep tokens out of URLs, screenshots, shell history and committed files.

## REST quick start

In **API tokens & MCP → Try the API with curl**, copy commands with your server address filled in. With a **read/write** token, these two requests save a personal shortcut and preview its destination.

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
```

Check that `url` is `https://github.com/bochlab/waystone`. A preview never opens the target or counts a visit. Browser navigation uses `GET /s/go?q=repo+bochlab+waystone` and returns a 302 on success. Never forward an API token to a destination.

## Endpoints

The [REST reference](https://waystone.bochlab.dev/api/) includes methods, parameters and copyable requests and responses for each operation.

| Task | Start here |
| --- | --- |
| Find or edit a link | [List shortcuts](https://waystone.bochlab.dev/api/), [resolve a query](https://waystone.bochlab.dev/api/resolve-shortcut/) or [set a favorite](https://waystone.bochlab.dev/api/set-favorite/) |
| Manage searches | [List providers](https://waystone.bochlab.dev/api/list-providers/) or [add a provider](https://waystone.bochlab.dev/api/create-provider/) |
| Move a directory | [Export](https://waystone.bochlab.dev/api/export-directory/), [preview an import](https://waystone.bochlab.dev/api/preview-import/) and [import](https://waystone.bochlab.dev/api/import-directory/) |
| Check an installation | [Session](https://waystone.bochlab.dev/api/get-session/), [discovery](#discovered-shortcuts), [diagnostics](https://waystone.bochlab.dev/api/get-diagnostics/), [metrics](https://waystone.bochlab.dev/api/get-metrics/) or [readiness](https://waystone.bochlab.dev/api/check-readiness/) |

Send JSON on POST and PUT. Use the string `id` from a list or save response in item paths. **PUT replaces editable fields** except for [icons](#icons). Include `personal` explicitly to preserve visibility. The default is personal for regular users and shared for administrators. Successful saves return the stored item. Favorites and deletions return 204.

Errors use `{"error":"message"}`. Check the HTTP status for invalid input (400), missing authentication (401), insufficient permission (403), missing items (404) and conflicts (409). An unrecognized hostname returns 421. See [network access](deployment.md#network-access).

### Conditional edits

Keep the integer `editVersion` returned with each shortcut or provider. Treat it as opaque. Shortcut versions include your own favorite state, so starring a shared entry never invalidates another account’s draft. Include it in the PUT body, MCP `update_shortcut` or MCP `save_provider` alongside the fields to keep. A competing save returns HTTP 409 or an MCP tool error without changing the entry. Read it again and reconcile the draft before retrying. Use the new version returned on success. Visits do not change it. Older clients that omit the version still replace the entry unconditionally. Directory files omit it.

### Shortcut previews

`GET /api/resolve` and MCP `resolve_shortcut` return a shortcut or fallback destination in `url`. Without a destination, check `message` and `suggestions`. The default limit is five suggestions. Pass `limit` from 1 to 50 to change it.

Signed-in previews include `match` for an effective shortcut, even when arguments are missing. It gives `name`, canonical `keyword`, `personal`, the matched `alias` if used, and discovery `source` if present. A provider search returns `fallback: true` instead. Neither exposes these details to anonymous callers.

For each suggestion, launch its `alias` when present and its `keyword` otherwise. For example, a shared `repo` may still be available as `code` when your personal `repo` opens a different destination. The suggestion keeps the shared shortcut’s canonical `keyword` and lists `"alias":"code"`.

A signed-in [local miss](shortcuts.md#unknown-keywords) can include `missingKeyword`. For example, `Potos holiday album` returns `"missingKeyword":"potos"` when no active entry matches. Use it to prefill a new shortcut after the user chooses to create one. Invalid keywords, unavailable providers, external fallbacks and existing shortcuts missing arguments omit this field.

### Icons

Look up names and aliases with [GET /api/icons](https://waystone.bochlab.dev/api/list-icons/) or [list_icons](https://waystone.bochlab.dev/api/mcp/list-icons/). The catalog contains no directory data.

- Send a bundled ID such as `"icon":"proxmox"` on a shortcut or provider. Unknown IDs, paths and remote URLs fail validation.
- Omit `icon` on create for [automatic matching](shortcuts.md#choose-an-icon). Lists omit the field for automatic entries.
- Omit it on update to preserve the current selection. Send `"icon":""` to reset. Discovered shortcuts take their icon from the [service metadata](discovery.md#reuse-existing-metadata) or use automatic matching.

### Personal exports

`GET /api/export/personal?version=2&format=yaml&parts=true` exports only your own personal entries, even as an administrator. It accepts the same versions, formats and part limits as `GET /api/export`. Install the providers on the target before importing. Older servers that lack this path return an error. See [changing engines](backup.md#upgrades-and-changing-engines).

### Limits and pagination

- **Lists and searches** return up to 500 shortcuts by default. Use `limit` from 1 to 500 and a non-negative `offset`. For example, `/api/shortcuts?limit=100&offset=100` returns page two. Stop when a page is shorter than `limit`.
- **Unfiltered walks** can continue with `?limit=500&after=LAST_ID` using the last visible ID. Omit `q` and `offset`. Restart on 409. Use an [export](backup.md#portable-directory-files) for one consistent snapshot.
- **Personal directories** hold 1,000 shortcuts per account. New entries and moves into a full directory return 409. Existing entries stay editable.
- **Request bodies** can contain 128 KiB of encoded JSON, or 1 MiB for imports. Larger requests return 413. Always preview via `POST /api/import/preview`. Older servers ignore query parameters on `POST /api/import` and commit the file.
- **Busy transfers and sign-in limits** return 429 with `Retry-After` in seconds. Four accounts can upload one file each at once. One import or preview can run alongside one export.

### Browser sessions

`GET /api/session` returns capability flags and the current user or `null`. `sessionEnded` is `true` only when Waystone knows that this browser’s session reached its [time limit](sso.md#accounts-and-sessions). Administrators can also receive `oidcRedirectURI`. In open mode visitors have owner access. Anonymous resolution permits only shared destinations and provider fallbacks, without suggestions.

Before reusing a directory, compare the account ID, `directoryRevision` and `usageRevision`. Restart pagination if the directory revision changes. Count changes alone do not move cursors. If only `usageRevision` changed, `GET /api/usage` returns `providers` and `shortcuts` objects mapping visible IDs to nonzero counts. Treat omitted IDs as zero. Recheck the session after the request and discard the result if the account or directory changed. Send the optional `X-Waystone-Account` header on directory requests to reject an account mismatch with 409. It never grants access.

Use a same-origin browser session for account management. API tokens cannot change accounts or issue tokens.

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
| GET or POST `/api/tokens` | List your tokens including `readOnly`, or send `{"name":"lookup","readOnly":true}` to create one. Omission defaults to read/write for compatibility. Only the create response contains `token`. |
| DELETE `/api/tokens/{id}` | Revoke one of your tokens. |

## Discovered shortcuts

[Discovery](discovery.md) adds shared links under `go`. The optional `source` (`docker` or `kubernetes`) and `stale` fields are read-only. Change destinations in the deployment. Only administrators can delete stale entries.

[GET /api/discovery](https://waystone.bochlab.dev/api/check-discovery/) shows each source’s status (`pending`, `ok` or `error`), active `count`, `skipped` and `lastSync` in UTC after the first success. Signed-in administrators also receive optional `details` with up to 20 skipped `identifier` and `reason` pairs per source from the latest complete poll. Saved links survive failed polls and restarts.

[POST /api/discovery/sync](https://waystone.bochlab.dev/api/sync-discovery/) with `{}` checks every source at once and returns the same list. It never overlaps the check that runs every minute. It waits up to ten seconds for one that is running and then returns 409. A failed source has the status `error` in a normal 200 response.

## Optional MCP server

1. Set `WAYSTONE_MCP=true` and restart Waystone. With Compose, add it to `.env` and run `docker compose up -d`.
2. Create a token in **API tokens & MCP**. Use read-only to search and preview, or read/write for the creation example below. Set `WAYSTONE_TOKEN` in the environment that launches your client, on the remote host if applicable.
3. Choose [Codex](#codex), [Claude Code](#claude-code) or [Copilot](#copilot). Copy the configuration and merge the Waystone entry into your existing file. Replace `https://go.example.com` in the examples with your reachable origin.
4. Restart the client and try this request.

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

Browse the [MCP tool reference](https://waystone.bochlab.dev/api/mcp/) for arguments, JSON-RPC calls and decoded results. Use `tools/list` to discover the tools available on your installation.

Read the JSON in the first text block of a successful call. Object results such as `list_icons` also include `structuredContent`. The [2025 protocol](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#structured-content) requires an object there. Waystone also returns structured arrays and strings starting with [MCP 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/changelog).
