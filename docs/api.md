# API and MCP

Use the [REST API](https://waystone.bochlab.dev/api/) from scripts or connect an AI client with [MCP](#optional-mcp-server). Every endpoint and tool has its own page with its fields and an example to copy.

## Get a token

1. Open **API tokens & MCP** and create a token for each script or client.
2. Choose **Read-only** to search, preview and export. Choose **Read/write** to also make changes.
3. Copy the token when it appears. Waystone shows it only once.

![Creating a token with a name and read-only or read/write access](assets/token.webp)

A token can do what your account can do, so use a regular account if you only need personal shortcuts. Treat a token like a password and send it only over HTTPS. It works until you revoke it or the account is suspended or deleted. For [SSO administrators](sso.md#choose-who-is-an-administrator), sign in at least every 30 days to keep administrator access through REST and MCP. Token use alone cannot renew the role.

## REST quick start

Put your address and token in two variables. Then save a personal shortcut and preview where it goes.

```sh
export WAYSTONE_URL=https://go.example.com
read -rs WAYSTONE_TOKEN && export WAYSTONE_TOKEN
```

```sh
curl -fsS "$WAYSTONE_URL/api/shortcuts" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --json '{
    "keyword": "repo", "name": "Repository",
    "url": "https://github.com/{1}/{2}", "personal": true
  }'

curl -fsS -G "$WAYSTONE_URL/api/resolve" \
  -H "Authorization: Bearer $WAYSTONE_TOKEN" \
  --data-urlencode 'provider=go' --data-urlencode 'q=repo bochlab waystone'
```

The answer contains `https://github.com/bochlab/waystone`. A preview never opens the site or counts a visit.

### Errors and limits

An error looks like `{"error":"message"}`. Use the status code in scripts, because the text can change.

| Status | Meaning |
| --- | --- |
| 400 | Something in the request is invalid. |
| 401, 403 | The token is missing or wrong, or it may not do this. |
| 404 | The item does not exist or you cannot see it. |
| 409 | It conflicts with another item, or someone changed it first. |
| 413 | The request is larger than 128 KiB, or 1 MiB for an import. |
| 421 | Waystone does not know this host name. Set [WAYSTONE_BASE_URL](deployment.md#settings). |
| 429 | Too many attempts. Wait for the seconds in `Retry-After`. |

- `PUT` replaces the whole item. Send every value you want to keep.
- An account can have 1,000 personal shortcuts.
- Read `id` and `editVersion` from a response and send them back unchanged.

### Browser sessions

These endpoints manage accounts and tokens. They work only for someone signed in through the browser. An API token gets 403.

| Endpoint | What it does |
| --- | --- |
| POST `/api/setup` | First run only. Send `username`, `password` and, if required, `setupKey`. |
| POST `/api/login`, `/api/logout` | Sign in with `username` and `password`, or sign out with `{}`. |
| GET `/auth/oidc` | Start [single sign-on](sso.md). |
| PUT `/api/password` | Send `currentPassword` and the new `password`. |
| PUT `/api/settings` | Administrators set `anonymous` to allow shared shortcuts without sign-in. |
| GET, POST `/api/users` | Administrators list accounts or add one with `username`, `password` and `admin`. |
| PUT `/api/users/{id}/suspension` | Administrators send `suspended` as `true` or `false`. |
| DELETE `/api/users/{id}` | Administrators delete an account. |
| GET, POST `/api/tokens` | List your tokens or create one with `name` and `readOnly`. |
| DELETE `/api/tokens/{id}` | Revoke a token. |

## Optional MCP server

MCP lets an AI client search and edit your shortcuts.

1. Set `WAYSTONE_MCP=true` in your [settings](deployment.md#settings) and restart Waystone.
2. [Create a token](#get-a-token) and set it as `WAYSTONE_TOKEN` where your AI client runs.
3. Add Waystone to [Codex](#codex), [Claude Code](#claude-code) or [Copilot](#copilot) and restart the client.

Then try a request like this one, which needs a read/write token.

> Create a personal shortcut `photos` for `https://photos.example.com/` with the Immich icon. Then preview `go photos`.

The client sends what it reads, including your addresses, to its AI provider. Keep its approval step on for changes.

### Codex

Add this to `~/.codex/config.toml`.

```toml
[mcp_servers.waystone]
url = "https://go.example.com/mcp"
bearer_token_env_var = "WAYSTONE_TOKEN"
```

### Claude Code

Add this to `.mcp.json` in your project.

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

Add this to `~/.copilot/mcp-config.json`.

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

The [tool reference](https://waystone.bochlab.dev/api/mcp/) shows every tool with its arguments and an example. If you write your own client, read the JSON in the first text block of a result. The endpoint is `/mcp` and uses Streamable HTTP without sessions.
