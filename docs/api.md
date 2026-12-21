# REST and MCP

Use **API tokens** to create a named token for one integration. Copy it when it appears. The database stores a digest. Tokens have the current permissions of their owner, work until revoked and cannot manage accounts or issue other tokens. Use a regular account for personal shortcuts. Reserve administrator tokens for shared shortcuts and provider management.

Set `WAYSTONE_URL` to your origin (for example `https://go.example.com`) and load `WAYSTONE_TOKEN` from a secret manager or an interactive prompt. Use HTTPS outside loopback. Do not put tokens in URLs, screenshots, shell history or committed configuration.

## REST quick start

Create a personal shortcut, preview the destination, then search the directory.

```sh
curl -fsS "$WAYSTONE_URL/api/shortcuts" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --json '{"provider":"go","keyword":"repo","name":"Repository","url":"https://github.com/{1}/{2}","aliases":["gh"],"tags":["code"],"personal":true,"favorite":true}'

curl -fsS -G "$WAYSTONE_URL/api/resolve" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --data-urlencode 'provider=go' --data-urlencode 'q=repo bochlab waystone'

curl -fsS -G "$WAYSTONE_URL/api/shortcuts" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" --data-urlencode 'q=code'
```

Resolution returns `{"url":"https://github.com/bochlab/waystone","suggestions":[],"message":""}`. A miss returns an empty URL, a message and up to five suggestions. The preview does not increment counters or fetch the target. Browser navigation uses `GET /s/go?q=repo+bochlab+waystone` and receives a 302 on success. Never forward an API token to the destination.

An administrator can create a provider with:

```sh
curl -fsS "$WAYSTONE_URL/api/providers" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --json '{"key":"git","name":"GitHub","template":"https://github.com/search?q={q}","enabled":true}'
```

## Endpoints

Send JSON with `Content-Type: application/json` on POST and PUT. Collections are arrays. Use the string `id` from a list or save response in item paths. PUT replaces editable fields. Include the existing values you want to keep. Successful saves return the stored item and successful deletions return 204. Errors use `{"error":"message"}` for invalid data (400), missing authentication (401), insufficient permission (403), unknown items (404) and conflicts (409).

| Method and path | Behavior |
| --- | --- |
| GET `/api/session` | Current user, role and capability flags |
| GET `/api/providers` | List providers, including disabled entries |
| POST `/api/providers` | Create a provider as administrator |
| PUT or DELETE `/api/providers/{id}` | Replace or delete as administrator. Move shortcuts before deletion. The default go key is permanent. |
| GET `/api/shortcuts?q=term` | List visible shortcuts. Each search word must occur somewhere in the metadata, aliases or URL. Matching ignores case and word order. |
| POST `/api/shortcuts` | Create a shortcut. Defaults to provider go, personal for regular users and shared for administrators. |
| PUT or DELETE `/api/shortcuts/{id}` | Replace or delete your personal entry or, as administrator, a shared entry |
| PUT `/api/shortcuts/{id}/favorite` | Set `{"favorite":true}` or false for the current account |
| GET `/api/resolve?provider=go&q=nas` | Preview a match or suggestions |
| GET `/api/export?format=yaml` | Download YAML or JSON for this account |
| POST `/api/import` | Send `{"data":"...file contents..."}`. Returns counts. See [transfer rules](backup.md). |
| GET `/healthz` and `/readyz` | Unauthenticated liveness and database readiness |

See [browser session endpoints](CONTRACT.md) for setup, local login, password changes, settings, users and token management. The server enforces same-origin browser writes. Ordinary request bodies are limited to 128 KiB and import requests to 16 MiB.

Provider fields are `key`, `name`, `enabled` and `template`. Leave the template empty for suggestions or use an HTTP(S) search URL containing `{q}`. A shortcut takes `provider` (key), `keyword`, `name`, `url`, optional `category`, string arrays `aliases` and `tags`, and booleans `personal` and `favorite`. The server assigns `id` and `uses`. Keywords, aliases and provider keys use 1–64 ASCII letters, digits, dots, underscores and hyphens, starting with a letter or digit. They are saved lowercase. Use at most 20 tags and 20 aliases. Names are at most 120 bytes, categories and tags 64 bytes, URLs and queries 4096 bytes. URL placeholders can only appear after the host. [Template examples](browser.md#how-resolution-works).

## Optional MCP server

Set `WAYSTONE_MCP=true` and restart. The endpoint at `/mcp` supports stateless Streamable HTTP. Every request needs a bearer token, including on an open installation. Keep client approvals enabled for changes. Connecting an external AI client may send your directory contents to its model provider.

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

### Tools

| Tool | Arguments |
| --- | --- |
| `list_shortcuts`, `list_providers` | Empty object |
| `search_shortcuts` | `{"query":"photos"}` |
| `resolve_shortcut` | `{"provider":"go","query":"repo bochlab waystone"}` |
| `create_shortcut`, `update_shortcut` | Complete shortcut fields including `personal`. Supply `id` for update only. Omit `uses`. |
| `save_provider` | All provider fields. Supply an existing `id` to update. Administrator only. |
| `delete_provider` | `{"id":"..."}` for an empty non-default provider. Administrator only. |

Start with “List my Waystone providers, then preview go photos without visiting it.” Check the result against the directory before allowing writes.
