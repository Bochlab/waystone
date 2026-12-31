# Security

## Report a vulnerability

[Report a vulnerability privately on GitHub](https://github.com/Bochlab/waystone/security/advisories/new). Please keep sensitive details out of public issues and pull requests.

Include the Waystone version, installation method, affected feature and the impact you observed. Describe how to reproduce the behavior with example data. Remove credentials, private URLs, cookies, tokens and personal information from any attachments.

## Supported releases

Only the latest release gets fixes. See [Compatibility](docs/compatibility.md).

## Known flaws in parts we use

Waystone contains open-source packages. We look for published flaws in them automatically:

- **Every change:** [CI](.github/workflows/ci.yml) fails if our Go code calls a function with a known flaw, or if an npm package in the web interface has one.
- **Every release:** the [workflow](.github/workflows/release.yml) scans the image for AMD64 and ARM64. It publishes nothing if it finds a high or critical flaw that has a fix.
- **Every week:** [a scan](.github/workflows/image-scan.yml) checks the newest released image again, because flaws are also found in old versions. It opens an issue if you should expect a new release.

A scanner only knows published flaws and cannot tell whether one can hurt Waystone. Flaws we accept for a while are in [.trivyignore](.trivyignore) with a reason and an end date.

## Verify a release

Every download and image carries a signed record of the [workflow](.github/workflows/release.yml) and tag that built it. To check it, install the [GitHub CLI](https://cli.github.com/) 2.68.0 or newer, sign in with `gh auth login` and set `TAG` to the release, such as `TAG=v0.14.0`. The first command also works for the chart, `compose.yaml` and `checksums.txt`.

```sh
gh attestation verify waystone_linux_amd64.tar.gz \
  --repo Bochlab/waystone --source-ref "refs/tags/$TAG" \
  --signer-workflow Bochlab/waystone/.github/workflows/release.yml

gh attestation verify "oci://ghcr.io/bochlab/waystone:${TAG#v}" \
  --repo Bochlab/waystone --source-ref "refs/tags/$TAG" \
  --signer-workflow Bochlab/waystone/.github/workflows/release.yml
```

## Protect a shared installation

- [Set a setup key](docs/deployment.md#use-it-from-other-computers) before others can reach Waystone. The first visitor becomes the owner.
- Do not use open mode. It gives every visitor the owner’s rights. To share links without sign-in, [allow only shared shortcuts](docs/accounts.md#use-shared-shortcuts-without-signing-in).
- Limit who can use the server’s console and database. Anyone with access can [reset the owner’s password](docs/accounts.md#forgot-your-password).
- With single sign-on, limit who can use the client at your provider.
- With [discovery](docs/discovery.md), anyone who can edit a label can publish a shared shortcut.
