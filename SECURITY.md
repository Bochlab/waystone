# Security

## Report a vulnerability

[Report a vulnerability privately on GitHub](https://github.com/Bochlab/waystone/security/advisories/new). Please keep sensitive details out of public issues and pull requests.

Include the Waystone version, installation method, affected feature and the impact you observed. Describe how to reproduce the behavior with example data. Remove credentials, private URLs, cookies, tokens and personal information from any attachments.

## Supported releases

Waystone supports the latest stable 0.x release. Older releases receive no routine backports. See the [maintenance policy](docs/support.md#maintenance-policy) for exceptions. [Upgrade carefully](docs/deployment.md#health-and-upgrades) and keep a [tested rollback](docs/backup.md#upgrades-and-changing-engines).

## Verify a release

Use the [latest stable release](https://github.com/Bochlab/waystone/releases/latest). [Back up your data](docs/backup.md) and read the release notes before upgrading.

Starting with v0.2.1, you can [verify GitHub build attestations](https://bochlab.github.io/waystone/docs/downloads/#verify-release-provenance) for the standalone archives, Docker image, Helm chart, Compose file and checksums. This ties each download to the [release workflow](.github/workflows/release.yml) and the Git tag that produced it.

## Protect a shared installation

- Restrict server console and database access. [Local owner recovery](docs/backup.md#recover-the-local-owner) can replace the owner password and revokes existing owner credentials.
- [Protect first-run setup](docs/deployment.md#network-access) before exposing Waystone. Open mode gives every visitor owner access. For shared redirects without sign-in, enable anonymous resolution on an authenticated instance.
- Restrict [single sign-on](docs/sso.md) to the intended users at your identity provider. [Suspend an account](docs/sso.md#suspend-or-offboard-a-user) to revoke sessions and tokens without deleting personal data. Revoke unused [API tokens](docs/api.md) separately when changing passwords.
- [Discovery](docs/discovery.md) is off by default. Anyone who can edit labels or annotations on a watched resource can publish a shared shortcut.
