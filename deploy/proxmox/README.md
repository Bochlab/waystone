# Proxmox VE Community Scripts

This is a **submission draft** for [DevScripts](https://github.com/community-scripts/DevScripts). Use the [Debian LXC installer](../../docs/proxmox.md) for a working installation. Running this draft directly can leave an unfinished container because the upstream installer is not yet available.

| File | Purpose | Upstream template |
| --- | --- | --- |
| [ct/waystone.sh](ct/waystone.sh) | Container defaults and updates | [CT](https://community-scripts.org/docs/contribution/templates_ct/appname) |
| [install/waystone-install.sh](install/waystone-install.sh) | Native binary and systemd service | [Installer](https://community-scripts.org/docs/contribution/templates_install/appname-install) |
| [json/waystone.json](json/waystone.json) | Catalog listing and requirements | [Metadata](https://community-scripts.org/docs/contribution/templates_json/appname) |

## Before submission

1. Check the [eligibility criteria](https://community-scripts.org/docs/contribution/contributing) and [pull request template](https://github.com/community-scripts/DevScripts/blob/main/.github/pull_request_template.md). Disclose Codex assistance with the scripts and tests.
2. Import the listing into the [metadata generator](https://community-scripts.org/json-generator) and check the exported category against the [DevScripts table](https://github.com/community-scripts/DevScripts/blob/main/json/metadata.json). The generator can display a different label for category `10`, Dashboards & Frontends.
3. Copy the three files to their matching paths in a DevScripts fork. Follow the [fork testing guide](https://community-scripts.org/docs/contribution/fork_setup) on a disposable host. Verify guest creation, download, first-run setup and a redirect. Run `update` inside the guest and confirm the shortcut, counters and configuration survive. Report only architectures tested end to end.
