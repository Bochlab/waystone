# Users and passwords

## Forgot your password?

**If you are the owner**, the account made during setup, reset the password on the server. Waystone asks for a new one twice.

**Docker**

```sh
docker exec -it waystone /waystone recover-owner
```

**Docker Compose**

```sh
docker compose exec waystone /waystone recover-owner
```

**Kubernetes**

```sh
kubectl -n waystone exec -it deployment/waystone -- /waystone recover-owner
```

**Proxmox or Debian**, as root inside the container

```sh
runuser -u waystone -- env WAYSTONE_DATA=/var/lib/waystone /usr/local/bin/waystone recover-owner
```

**Standalone**

```sh
WAYSTONE_DATA="$HOME/.waystone" ./waystone recover-owner
```

This signs the owner out everywhere and revokes the owner’s API tokens. Shortcuts and other accounts stay as they are. If Waystone uses PostgreSQL outside a container, also set `WAYSTONE_DATABASE_URL`.

**If you have another local account**, nobody can reset your password, including an administrator. If you are still signed in somewhere, export your shortcuts there. An administrator can then delete the account and create a new one. Deleting it also deletes its personal shortcuts.

**If you use single sign-on**, reset the password at your identity provider.

## Add people

Open **Authentication** and choose **Add user**. Give the person their password. They can change it under **Settings**.

- **Regular users** see shared shortcuts and create their own personal ones.
- **Administrators** also manage shared shortcuts, providers and accounts. They cannot see other people’s personal shortcuts.

To let people use the accounts they already have, set up [single sign-on](sso.md). A [group at your provider](sso.md#choose-who-is-an-administrator) can decide who is an administrator.

## Use shared shortcuts without signing in

Under **Authentication**, turn on **Allow shared shortcuts without sign-in**. Anyone who can reach Waystone can then open shared shortcuts from their address bar. Personal shortcuts still need a sign-in.

**Open mode is different.** It gives every visitor the owner’s rights. Use it only if nobody else can reach Waystone.

## How long you stay signed in

You stay signed in for up to 30 days. After 7 days without using Waystone, you sign in again. Changing your password signs you out in every other browser.

## Block or remove someone

Open **Authentication** and find the person under **Users**. Names from single sign-on can repeat, so check the account ID too.

- **Suspend** signs the person out, revokes their API tokens and blocks new sign-ins. Their shortcuts stay. **Reactivate** lets them back in.
- **Delete** removes the account with its personal shortcuts and favorites. This cannot be undone.

With single sign-on, suspend the person in Waystone first, then remove their access at your identity provider. Removing them from an administrator group alone [does not block their tokens](sso.md#choose-who-is-an-administrator). Otherwise a deleted account comes back as a new one at the next sign-in.

API tokens keep working after someone signs out or changes their password. Revoke the ones you no longer need under **API tokens & MCP**.
