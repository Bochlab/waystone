# Single sign-on

Connect Waystone to your identity provider with OpenID Connect (OIDC). People use their existing sign-in and get a personal directory on their first visit. Local accounts keep working alongside SSO.

```mermaid
sequenceDiagram
    accTitle: Sign in to Waystone
    accDescr: Your browser opens Waystone and signs in at the OIDC provider. The browser returns with a code. Waystone exchanges the code and PKCE verifier for an ID token, verifies it and starts your session.
    participant B as Browser
    participant W as Waystone
    participant P as OIDC provider
    B->>W: Start sign-in
    W-->>B: Redirect
    B->>P: Sign in with your provider
    P-->>B: Return with a code
    B->>W: Send code
    W->>P: Code + verifier
    P-->>W: ID token
    W-->>B: Session cookie
```

Your provider handles passwords, passkeys and multi-factor authentication. Waystone verifies the signed ID token and creates its own session.

## Before you start

1. Finish setup with a local administrator account. If editing is open, enable password protection under **Authentication**. This keeps the owner account and revokes tokens issued in open mode.
2. Give Waystone an HTTPS origin. The examples use `https://go.example.com`. Preserve the public `Host` header at the reverse proxy and forward `/auth/*` to Waystone.
3. Keep a local administrator tab open while testing. You can still sign in if the provider goes offline.

## Register a client

In **Authentication → OpenID Connect**, copy your redirect URI. Expand **Server configuration** for the grant, scopes and example environment variables.

Use one **confidential web client** in your provider. Limit access to the intended group. **Anyone your provider admits to this client can create a Waystone account.**

| Client setting | Value |
| --- | --- |
| Client ID | `waystone` or the ID your provider assigns |
| Redirect URI | `https://go.example.com/auth/callback`, exact match |
| Grant | Authorization code with PKCE `S256` |
| Response mode | Query |
| Scopes | `openid`, `profile`, `email` |
| Issuer | The exact `issuer` in your provider’s discovery document |

Save the client secret privately. Waystone uses one issuer per installation. Choose the instructions for your provider.

### Keycloak

1. Select your realm. Open **Clients → Create client**, choose **OpenID Connect** and enter `waystone`.
2. Turn on **Client authentication** and **Standard flow**. Select **S256** for PKCE. Leave implicit flow, direct access grants and service accounts off.
3. Set **Valid redirect URIs** to the callback above. Save and copy the client secret from **Credentials**.
4. Open the OpenID endpoint configuration in **Realm settings**. Copy the issuer, typically `https://id.example.com/realms/homelab`. Replace `homelab` with your realm. Use a realm or authentication policy restricted to your intended users.

See the [Keycloak client guide](https://www.keycloak.org/docs/latest/server_admin/index.html#oidc_clients) or use the [Waystone Helm example](../deploy/examples/keycloak.values.yaml).

### Authentik

Create an application and **OAuth2/OpenID Connect** provider. Select a confidential client, a signing certificate, a strict authorization redirect and the default per-application issuer. Bind an access group to the application. For slug `waystone` the issuer typically ends in `/application/o/waystone/`, including the trailing slash.

Follow the [Authentik guide](authentik.md) for the provider wizard or an optional Helm blueprint that creates the application, client and group.

### Other OIDC providers

Use the same client settings. Waystone looks up `/.well-known/openid-configuration` under the issuer and uses the published signing keys. The provider must issue signed ID tokens with a stable subject, the client as audience and the request nonce. Refresh tokens are unnecessary.

If your identity service uses an upstream directory, LDAP, SAML or another login service, configure that connection in the identity service. Waystone only needs the OIDC client.

## Configure Waystone

Set these variables in the Waystone process, replacing the example issuer with the one you copied. Keep the secret out of Git, shell history and screenshots.

```dotenv
WAYSTONE_BASE_URL=https://go.example.com
WAYSTONE_OIDC_ISSUER=https://id.example.com
WAYSTONE_OIDC_CLIENT_ID=waystone
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret
```

- **Docker Compose** reads these from a private `.env` alongside `compose.yaml`. Run `docker compose up -d` to recreate the container.
- **Helm** accepts the same settings through `baseURL`, `oidc.issuer`, `oidc.clientID` and a [Kubernetes Secret](kubernetes.md#secrets-and-sso). Set `oidc.enabled: true`.
- **Systemd** reads `/etc/waystone/waystone.env`. Run `systemctl restart waystone` after editing.

Use the HTTPS origin visible to browsers even when a proxy terminates TLS. This sets the Secure flag on the session cookie. HTTP is supported on loopback for local testing.

In **Authentication → OpenID Connect**, copy the redirect URI and check it against your provider’s registration. When someone opens Waystone through another allowed hostname, sign-in moves to the host in `WAYSTONE_BASE_URL` before contacting the provider. Their session belongs to that host. Use the same origin in **Browser setup**.

## Verify sign-in

1. Open a private window, visit Waystone and select **Single sign-on**.
2. Sign in as an allowed user. Check that the account can see shared links and create a personal shortcut. Confirm the local administrator cannot see the personal entry.
3. Sign out. With anonymous resolution off, try the personal shortcut from your address bar. After sign-in, Waystone should open its destination. An encoded return path longer than 2,500 bytes falls back to the dashboard.
4. Confirm your provider denies an account outside the allowed group.

## Accounts and sessions

- Waystone identifies accounts by issuer and subject (`iss`, `sub`). A matching name or email never links a local account. A change to either identifier creates a separate account.
- SSO accounts start as regular users. Create local administrators to manage shared shortcuts, providers and users. The initial owner cannot be suspended or deleted.
- A browser session ends after 7 days without use and at most 30 days after sign-in. Opening Waystone and using a shortcut from the address bar both count as use. Waystone records use about once an hour, so a session can end up to an hour early. Signing out closes the current Waystone session. Your provider manages its own sessions. Changing a local password revokes that account’s other browser sessions.
- API tokens remain valid until revoked, suspension or account deletion. Signing out and changing a password leave tokens intact. Revoke unused tokens in Waystone.
- To disable SSO, remove all three `WAYSTONE_OIDC_*` variables and restart. Existing SSO credentials stop authenticating while their issuer is disabled. Local accounts still work.

### Suspend or offboard a user

In **Authentication → Users**, identify the account, select **Suspend** and confirm. SSO display names can change or repeat. Check the full Waystone account ID in the row and confirmation against the intended user’s ID (`user.id` in their signed-in `/api/session` response). Administrators can suspend another local administrator, a regular local account or an SSO identity. You cannot suspend yourself or the owner. Suspension ends Waystone browser sessions and revokes all API tokens, including MCP access. Personal entries and favorites stay private. Publicly available anonymous redirects remain available to anyone.

For SSO, also withdraw access at the identity provider. Waystone blocks the suspended issuer and subject pair. Another identity or a changed subject can still create a separate account. Deletion removes personal data and the block, so only delete when you intend that outcome.

Use **Reactivate** to allow a new sign-in with the same identity. Previous sessions and tokens stay revoked. Issue new integration tokens as needed.

For a lost local owner password, [recover from the server console](backup.md#recover-the-local-owner).

## Troubleshooting

| Symptom or log stage | Check |
| --- | --- |
| No SSO option | Finish setup, enable authentication and restart with all four variables. |
| `discovery` | Check the exact issuer, DNS, TLS trust and discovery URL from the Waystone host. |
| `callback` or `state` | Use the same browser and origin throughout. Start again in one tab within ten minutes. |
| `code exchange` | Check the client ID, secret, callback URI, authorization code grant and PKCE. |
| `ID token` or `claims` | Check the signing certificate, issuer, audience, server clocks and nonce support. |
