# Proxmox VE helper

Use the [host command](../../docs/proxmox.md#quick-install) to create a Waystone LXC. Bochlab maintains this helper. It uses the [Community Scripts engine](https://github.com/community-scripts/core) and is independent of the official catalog.

The [launcher](../proxmox.sh) sets the scripts directory and pins the tested engine revision. This keeps the standard wizard, source confirmation, storage selection and guest `update` command. Running the CT file by itself would look for an unpublished installer in DevScripts.

| File | Purpose | Upstream template |
| --- | --- | --- |
| [ct/waystone.sh](ct/waystone.sh) | Container defaults and updates | [CT](https://community-scripts.org/docs/contribution/templates_ct/appname) |
| [install/waystone-install.sh](install/waystone-install.sh) | Release download, setup key and systemd service | [Installer](https://community-scripts.org/docs/contribution/templates_install/appname-install) |
| [json/waystone.json](json/waystone.json) | Catalog entry | [Metadata](https://community-scripts.org/docs/contribution/templates_json/appname) |

## Maintenance

Test changes with the [Proxmox check](../../CONTRIBUTING.md#proxmox-check). It covers Default Install. If you change the container options, also walk through Advanced Install by hand and destroy the container afterwards.

The `update` command always runs the scripts from the version that created the container. Older containers therefore install new releases with old scripts, so keep the release archive working with them.

## Upstream submission

1. Check the [current eligibility criteria](https://community-scripts.org/docs/contribution/contributing). The standard path requires six months of history, active maintenance, 1,000 GitHub stars and published release archives.
2. Validate the listing with the [metadata generator](https://community-scripts.org/json-generator) and the [DevScripts category table](https://github.com/community-scripts/DevScripts/blob/main/json/metadata.json).
3. Copy the three files in the table into a DevScripts fork. Follow the [fork testing guide](https://community-scripts.org/docs/contribution/fork_setup) to repeat both installation and update tests against that fork. Use the [pull request template](https://github.com/community-scripts/DevScripts/blob/main/.github/pull_request_template.md), report the platforms actually tested and disclose AI assistance.
