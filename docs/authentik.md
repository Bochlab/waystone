# Sign in with Authentik

Waystone works with local accounts alone. To add single sign-on, connect Waystone directly to Authentik over OpenID Connect (OIDC). Your existing Google Workspace sign-in can stay in Authentik.

```text
Google Workspace  →  Authentik  →  Waystone
    SAML or OAuth     OIDC code flow + PKCE
```

This example uses `https://go.example.com` for Waystone and `https://auth.example.com` for Authentik. Replace both hosts.

## 1. Keep a local administrator

Finish setup with **Create an administrator account** and save the password. On an existing installation that allows editing without signing in, enable password protection under **Authentication** first. That transition keeps the same owner and invalidates any tokens created while access was open.

Keep a signed-in administrator tab open during testing. OIDC adds a second sign-in method. You can still use the local owner account if Authentik is unavailable.

Before exposing a fresh installation to a network, restrict access or set a random `WAYSTONE_SETUP_KEY` for the setup wizard. Otherwise the first visitor can create the owner account. Give Waystone its own HTTPS origin, preserve the public `Host` header at the reverse proxy and forward `/auth/*` to Waystone. No Authentik proxy outpost or trusted identity headers are needed.

## 2. Create the Authentik application

If you are installing Authentik from scratch, set its [base URL](https://docs.goauthentik.io/install-config/configuration/#authentik_web__base_url). For an automated installation, use `AUTHENTIK_WEB__BASE_URL=https://auth.example.com` on the Authentik server and worker.

In the Authentik admin interface, open **Applications → Applications → New Application**. Create the application and provider together using the [Authentik provider wizard](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/create-oauth2-provider/).

| Setting | Value |
| --- | --- |
| Name / slug | Waystone / `waystone` |
| Provider | OAuth2/OpenID Connect |
| Client | Confidential, authorization code grant |
| Redirect URI | Strict, authorization, `https://go.example.com/auth/callback` |
| Signing key | An asymmetric signing certificate, for example RSA with RS256 |
| Scopes | `openid`, `profile`, `email` |
| Issuer mode | Default, unique per application |
| Launch URL | `https://go.example.com/` |

Choose your authorization flow. Save the client ID and client secret privately. Bind a group or policy that permits only the intended users. **Anyone Authentik allows into this application can create a Waystone account on first sign-in.**

Open the discovery document on your Authentik host.

```text
https://auth.example.com/application/o/waystone/.well-known/openid-configuration
```

Copy its `issuer` value exactly, including the final slash. Use the default [per-application issuer mode](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/#issuer-mode) so Waystone can discover the provider at that path.

## 3. Configure Waystone

Set these environment variables in the Waystone process. For the supplied Compose file, store them in a private `.env` alongside `compose.yaml` and run `docker compose up -d`. For Helm, see the [existing Secret example](kubernetes.md).

```dotenv
WAYSTONE_BASE_URL=https://go.example.com
WAYSTONE_OIDC_ISSUER=https://auth.example.com/application/o/waystone/
WAYSTONE_OIDC_CLIENT_ID=replace-with-client-id
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret
```

Keep the secret out of Git, command history and screenshots. Restart Waystone when changing settings. The base URL is the origin visible to browsers. Set it even behind a TLS-terminating proxy so the browser receives a secure, host-only session cookie. Remote OIDC connections require HTTPS. HTTP works on loopback for development.

## 4. Verify sign-in

1. Open a private browser window and visit Waystone. Select **Single sign-on**.
2. Authenticate with an allowed account. Check that you arrive as an ordinary user and see shared shortcuts. Create a personal shortcut and verify the owner cannot see it in the directory.
3. Sign out. With anonymous resolution off, try a configured search shortcut. After successful sign-in Waystone should continue to its destination.
4. Test a user outside the permitted Authentik group. Authentik should deny access.

### Add Google Workspace upstream

If Authentik already authenticates your Google users, no additional Waystone configuration is required. Otherwise choose one source in Authentik.

- **Workspace SAML.** Create a custom SAML app in Google Admin. With source slug `google`, use `https://auth.example.com/source/saml/google/acs/` for ACS and `https://auth.example.com/source/saml/google/metadata/` for the entity ID. Enable signed responses and assign the app to the intended users. In Authentik, import Google's signing certificate and configure a SAML source with Google's SSO URL. Follow [Authentik’s Workspace guide](https://docs.goauthentik.io/users-sources/sources/social-logins/google/workspace/) for certificate verification and attribute mappings.
- **Google OAuth.** Create an internal web client in Google Cloud with callback `https://auth.example.com/source/oauth/callback/google/`. Enter those credentials in a Google OAuth source with slug `google`. See [Authentik’s Google Cloud guide](https://docs.goauthentik.io/users-sources/sources/social-logins/google/cloud/).

Enable the source on the Authentik login screen. Google's client credentials stay in Authentik. Waystone uses only the client credentials from step 2.

## Account and session behavior

- Waystone identifies an OIDC account by the issuer and subject (`iss`, `sub`). A matching username or email never links a local account. Changing either identifier creates a separate account.
- SSO accounts start as regular users. Create local administrator accounts to manage shared shortcuts, providers and users. The initial owner is protected from deletion.
- Browser sessions last seven days. Signing out closes the current Waystone session. Authentik and Google keep their own sessions. Changing a local password revokes that user's other browser sessions.
- API tokens remain valid until revoked or the account is deleted. Signing out and changing a password leave tokens intact. Revoke unused tokens in Waystone.
- To offboard a user, deny future sign-ins in Authentik first. Existing Waystone sessions and API tokens remain independent. For immediate revocation, back up any needed data and delete the account in Waystone. **Deletion also removes personal shortcuts and favorites.** Anyone still allowed by the identity provider can sign in again as a new user.
- To disable SSO, remove all three `WAYSTONE_OIDC_*` variables and restart. Local accounts still work. Existing SSO credentials stop authenticating while their issuer is disabled.

## Other providers and troubleshooting

A generic OIDC provider needs discovery at the issuer's `/.well-known/openid-configuration`, an authorization code client with a secret, PKCE S256, a query-mode callback, and a signed ID token with a stable subject, audience and nonce. Waystone verifies the token using the provider's public signing keys. It does not need refresh tokens.

| Symptom or log stage | Check |
| --- | --- |
| No SSO option | Finish local setup, enable authentication and restart with all four variables. |
| `discovery` | Check the exact issuer, DNS, TLS trust and discovery URL from the Waystone host or container. |
| `callback` or `state` | Use the same browser and origin throughout. Start again in one tab. A sign-in expires after ten minutes. |
| `code exchange` | Check the client ID, secret, callback URI, grant and PKCE settings. |
| `ID token` or `claims` | Check the signing certificate, issuer, audience, server clocks and nonce support. |

The automated Go tests exercise a local OIDC provider with signed tokens. A separate browser test against a disposable Authentik 2026.11.1 installation verified sign-in, return to the requested shortcut, user permissions, logout and repeat sign-in in Chromium and Firefox over loopback HTTP and local HTTPS proxies. Verify your own access policies, Google Workspace source and production certificates before rolling out.
