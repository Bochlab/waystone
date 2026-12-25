# Authentik setup

These steps create the client that Waystone needs for [single sign-on](sso.md). Replace `go.example.com` with your Waystone address and `auth.example.com` with your Authentik address.

## Create the application

1. In the Authentik admin interface, open **Applications → Applications** and create an application together with its provider.
2. Use these values and keep the defaults for the rest.

   | Setting | Value |
   | --- | --- |
   | Name and slug | `Waystone` and `waystone` |
   | Provider type | OAuth2/OpenID Connect |
   | Client type | Confidential |
   | Redirect URI | Strict, `https://go.example.com/auth/callback` |
   | Signing key | A certificate, such as the self-signed one that comes with Authentik |

3. Bind a group or policy to the application, so only the right people get in. **Everyone Authentik lets in gets a Waystone account.**
4. Copy the client ID and the client secret.

## Connect Waystone

Add these to your [Waystone settings](sso.md#configure-waystone) and restart. Keep the slash at the end of the issuer.

```dotenv
WAYSTONE_BASE_URL=https://go.example.com
WAYSTONE_OIDC_ISSUER=https://auth.example.com/application/o/waystone/
WAYSTONE_OIDC_CLIENT_ID=replace-with-client-id
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret
```

To make Authentik’s own administrators administrators in Waystone too, also add this. Any other group works as well.

```dotenv
WAYSTONE_OIDC_ADMIN_GROUP="authentik Admins"
```

For Helm, use the [example values](../deploy/examples/authentik.values.yaml). Then [try it](sso.md#try-it).

## Use a Helm blueprint

If Authentik runs on Kubernetes, a blueprint can create the application, the client and a `waystone-users` group for you. If objects with these names exist, it changes them.

1. Save the [blueprint](../deploy/examples/authentik-blueprint.yaml) as `authentik-blueprint.yaml` and replace both `https://go.example.com` addresses.
2. Create one random client secret and give it to both applications.

   ```sh
   secret=$(openssl rand -hex 32)
   kubectl -n authentik create secret generic waystone-client \
     --from-literal=WAYSTONE_OIDC_CLIENT_SECRET="$secret"
   kubectl -n waystone patch secret waystone-secrets \
     -p "{\"stringData\":{\"WAYSTONE_OIDC_CLIENT_SECRET\":\"$secret\"}}"
   kubectl -n authentik create secret generic waystone-blueprint \
     --from-file=waystone.yaml=authentik-blueprint.yaml
   ```

3. Merge the [provider values](../deploy/examples/authentik-provider.values.yaml) into your Authentik Helm values and upgrade Authentik.
4. Add the people who may use Waystone to the `waystone-users` group.
5. Merge the [Waystone values](../deploy/examples/authentik.values.yaml) into your `values.yaml` and upgrade Waystone.

Anyone who can edit the blueprint can change who gets in. Removing it does not delete what it created.

## Sign in with Google

Authentik can pass the sign-in on to Google. Set that up in Authentik, with its guides for [Google accounts](https://docs.goauthentik.io/users-sources/sources/social-logins/google/cloud/) or [Google Workspace](https://docs.goauthentik.io/users-sources/sources/social-logins/google/workspace/). Nothing changes in Waystone.
