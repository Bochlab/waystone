# Authentik setup

Use this example if Authentik is your [OpenID Connect provider](sso.md). Choose the wizard or the Helm blueprint. Both create a client for `https://go.example.com` at `https://auth.example.com`. Replace these origins with your own.

## Use the wizard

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

Continue to [connect Waystone](#connect-waystone).

## Use a Helm blueprint

The [Authentik blueprint](../deploy/examples/authentik-blueprint.yaml) creates a confidential client, an application and a group binding. It reads the client secret from the Authentik environment. Waystone needs no administrator access to Authentik. Ingress labels alone do not register an OIDC client.

Start with a new application. Review the names `Waystone`, `waystone` and `waystone-users`. An existing object with the same identifier can be updated, and existing members of the group can sign in.

1. Save the blueprint as `authentik-blueprint.yaml`. Replace both occurrences of `https://go.example.com`. Check that the signing certificate, default flows and scope mappings exist in your installation.
2. Generate a long random client secret with your secret manager. Put the same `WAYSTONE_OIDC_CLIENT_SECRET` value in the `waystone-client` Secret in Authentik’s namespace and the `waystone-secrets` Secret in Waystone’s namespace. Keep the [setup key](kubernetes.md#secrets-and-sso) separate from the client secret.
3. Mount the blueprint using the Authentik chart. The example assumes the `authentik` namespace.

```sh
kubectl -n authentik create secret generic waystone-blueprint \
  --from-file=waystone.yaml=authentik-blueprint.yaml
```

4. Merge the [provider values](../deploy/examples/authentik-provider.values.yaml) into your **Authentik** Helm values. Preserve other `blueprints.secrets` and `global.env` entries. Upgrade Authentik through your normal Helm or GitOps process.
5. Check the [blueprint status](https://docs.goauthentik.io/customize/blueprints/) in Authentik. Confirm that the application allows the `waystone-users` group and add only the intended accounts to it.

Treat the blueprint as privileged configuration. Limit who can edit the Secret. Authentik reconciles changes to mounted blueprints. Removing a blueprint does not delete the objects it created.

## Connect Waystone

Use these settings in the [Waystone configuration](sso.md#configure-waystone), or merge the [Waystone Helm values](../deploy/examples/authentik.values.yaml) into your deployment.

```dotenv
WAYSTONE_BASE_URL=https://go.example.com
WAYSTONE_OIDC_ISSUER=https://auth.example.com/application/o/waystone/
WAYSTONE_OIDC_CLIENT_ID=waystone
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret
```

Use the actual client ID and issuer if the wizard assigned different values. Restart Waystone and [verify sign-in](sso.md#verify-sign-in). No Authentik proxy outpost or forwarded identity headers are required.

## Optional upstream identity source

Authentik can authenticate users locally or through a source you already operate. If you use Google Workspace, choose one of these options. The Waystone configuration stays the same.

- **Workspace SAML.** Create a custom SAML app in Google Admin. With source slug `google`, use `https://auth.example.com/source/saml/google/acs/` for ACS and `https://auth.example.com/source/saml/google/metadata/` for the entity ID. Enable signed responses and assign the app to the intended users. In Authentik, import Google's signing certificate and configure a SAML source with Google's SSO URL. Follow [Authentik’s Workspace guide](https://docs.goauthentik.io/users-sources/sources/social-logins/google/workspace/) for certificate verification and attribute mappings.
- **Google OAuth.** Create an internal web client in Google Cloud with callback `https://auth.example.com/source/oauth/callback/google/`. Enter those credentials in a Google OAuth source with slug `google`. See [Authentik’s Google Cloud guide](https://docs.goauthentik.io/users-sources/sources/social-logins/google/cloud/).

Enable the source on the Authentik login screen. Google's client credentials stay in Authentik. Waystone uses only its Authentik client credentials.
