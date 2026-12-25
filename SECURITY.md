# Security

## Report a vulnerability

[Report a vulnerability privately on GitHub](https://github.com/Bochlab/waystone/security/advisories/new). Please keep sensitive details out of public issues and pull requests.

Include the Waystone version, installation method, affected feature and the impact you observed. Describe how to reproduce the behavior with example data. Remove credentials, private URLs, cookies, tokens and personal information from any attachments.

## Supported releases

Waystone supports one stable line, the latest stable release. Once 1.0 ships, 0.x is superseded. An urgent privacy, security or data-loss fix can include a [breaking change](docs/compatibility.md#deprecation-policy). The release note says what to do. Older releases receive no routine backports. See the [maintenance policy](docs/support.md#maintenance-policy) for exceptions. [Upgrade carefully](docs/deployment.md#health-and-upgrades) and keep a [tested rollback](docs/backup.md#upgrades-and-changing-engines).

## Verify a release

Use the [latest stable release](https://github.com/Bochlab/waystone/releases/latest). [Back up your data](docs/backup.md) and read the release notes before upgrading.

Since v0.2.1, GitHub attestations identify the [workflow](.github/workflows/release.yml) and tag that built each release. Sign in with `gh auth login` and set `TAG` to the release tag, including the leading `v`. Run the command for your archive or image. You can also substitute the chart, `compose.yaml` or `checksums.txt` for the archive.

```sh
gh attestation verify waystone_linux_amd64.tar.gz \
  --repo Bochlab/waystone --source-ref "refs/tags/$TAG" \
  --signer-workflow Bochlab/waystone/.github/workflows/release.yml

gh attestation verify "oci://ghcr.io/bochlab/waystone:${TAG#v}" \
  --repo Bochlab/waystone --source-ref "refs/tags/$TAG" \
  --signer-workflow Bochlab/waystone/.github/workflows/release.yml
```

## Protect a shared installation

- Restrict server console and database access. [Local owner recovery](docs/backup.md#recover-the-local-owner) can replace the owner password and revokes existing owner credentials.
- [Protect first-run setup](docs/deployment.md#network-access) before exposing Waystone. Open mode gives every visitor owner access. For shared redirects without sign-in, enable anonymous resolution on an authenticated instance.
- Restrict [single sign-on](docs/sso.md) to the intended users at your identity provider. [Suspend an account](docs/sso.md#suspend-or-offboard-a-user) to revoke sessions and tokens without deleting personal data. Revoke unused [API tokens](docs/api.md) separately when changing passwords.
- [Discovery](docs/discovery.md) is off by default. Anyone who can edit labels or annotations on a watched resource can publish a shared shortcut.
