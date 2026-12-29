# Single sign-on

Let people sign in with Authentik, Keycloak or another OpenID Connect provider. Each person gets their own account at their first sign-in. Local accounts keep working.

**Everyone your provider lets in gets a Waystone account.** Limit access to this client at your provider.

## Before you start

- Waystone needs an HTTPS address, such as `https://go.example.com`, set as [WAYSTONE_BASE_URL](deployment.md#use-it-from-other-computers).
- Keep a local administrator account. It still works when your provider is down.

## Register a client

Create a client at your provider with these values. Waystone shows the exact redirect address under **Authentication → OpenID Connect**.

![OpenID Connect section with the redirect URI to copy](assets/sso.webp)

| Setting | Value |
| --- | --- |
| Type | Confidential web client |
| Client ID | `waystone` |
| Redirect URI | `https://go.example.com/auth/callback` |
| Flow | Authorization code with PKCE `S256` |
| Scopes | `openid`, `profile`, `email` |

### Keycloak

1. In your realm, open **Clients → Create client**. Choose **OpenID Connect** and enter `waystone`.
2. Turn on **Client authentication** and **Standard flow**. Turn the other flows off. Choose **S256** for PKCE.
3. Enter the redirect address under **Valid redirect URIs** and save.
4. Copy the secret from **Credentials**.

The issuer is `https://id.example.com/realms/homelab`, with your own domain and realm.

### Authentik

Follow the [Authentik guide](authentik.md).

### Other providers

Any OpenID Connect provider that signs its ID tokens should work. The issuer is the `issuer` value at `/.well-known/openid-configuration` on your provider. Copy it exactly, including a slash at the end.

## Configure Waystone

**Docker Compose, Proxmox or Debian.** Add these to your [settings file](deployment.md#settings) and restart Waystone.

```dotenv
WAYSTONE_BASE_URL=https://go.example.com
WAYSTONE_OIDC_ISSUER=https://id.example.com/realms/homelab
WAYSTONE_OIDC_CLIENT_ID=waystone
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret
```

**Kubernetes.** Add the secret to `waystone-secrets` under the name `WAYSTONE_OIDC_CLIENT_SECRET`. Then add this to `values.yaml` and run your Helm upgrade.

```yaml
baseURL: https://go.example.com
oidc:
  enabled: true
  issuer: https://id.example.com/realms/homelab
  clientID: waystone
  existingSecret: waystone-secrets
```

## Try it

1. Open Waystone in a private window and choose **Single sign-on**.
2. Create a personal shortcut and try it from the address bar.
3. Check that your provider turns away someone who should not have access.

New people start as regular users, unless you [choose administrators](#choose-who-is-an-administrator). A person who already has a local account gets a second, separate one, even with the same name or email address. To suspend or remove someone, see [Users and passwords](accounts.md#block-or-remove-someone).

To turn single sign-on off, remove the `WAYSTONE_OIDC` settings and restart.

## Choose who is an administrator

People in one group at your provider can be [administrators](accounts.md#add-people) in Waystone. They manage shared shortcuts, providers and accounts.

1. Set `WAYSTONE_OIDC_ADMIN_GROUP` to the exact name of the group. In Helm it is `oidc.adminGroup`.

   ```dotenv
   WAYSTONE_OIDC_ADMIN_GROUP="waystone admins"
   ```

2. Your provider must send the group names in the `groups` claim of the ID token. Authentik does. In Keycloak, open the client’s dedicated scope, choose **Add mapper → By configuration → Group Membership**, enter `groups` as **Token Claim Name** and turn **Full group path** off.
3. Restart Waystone, sign out and sign in again.

**Anyone who can change this group decides who controls Waystone.** Waystone checks membership at each sign-in. After you remove someone from the group, administrator access ends at their next sign-in or 30 days after the last confirmation, whichever comes first. This includes REST and MCP. Their tokens keep regular user access. Signing out alone does not revoke tokens.

**To block someone immediately**, [suspend their account](accounts.md#block-or-remove-someone) in Waystone and remove their access at the provider. In v0.13.0, tokens can keep administrator rights indefinitely without another sign-in.

When upgrading from v0.13.0, Waystone uses the latest recorded session end for existing SSO administrators. If no session remains, sign in again to confirm your group before using administrator features.

## If something goes wrong

The Waystone log names the step that failed.

| What you see | What to check |
| --- | --- |
| No **Single sign-on** button | All four settings are set and Waystone was restarted. |
| You are not an administrator | The group name matches exactly, the ID token has `groups`, and you signed in again. |
| `discovery` | The issuer is exact, and the Waystone server can reach it over HTTPS. |
| `callback` or `state` | Start again in one tab and finish within ten minutes. |
| `code exchange` | The client ID, secret and redirect address match. |
| `ID token` or `claims` | The issuer matches, the provider signs its tokens and both clocks are right. |
