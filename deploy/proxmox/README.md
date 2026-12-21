# Waystone for Proxmox VE Community Scripts

**Pre-submission draft.** To run Waystone today, use the [Debian LXC installation guide](../../docs/proxmox.md#install-from-source-today). The helper expects a published Linux release and a matching install script in DevScripts. Running the host script now could leave an unfinished container.

## Files for DevScripts

Only these three files belong in a [DevScripts](https://github.com/community-scripts/DevScripts) pull request. Keep their relative paths.

| Waystone file | Purpose | Community Scripts template |
| --- | --- | --- |
| [ct/waystone.sh](ct/waystone.sh) | Container defaults and updates | [CT template](https://community-scripts.org/docs/contribution/templates_ct/appname) |
| [install/waystone-install.sh](install/waystone-install.sh) | Install the native Go executable and systemd unit inside the guest | [Install template](https://community-scripts.org/docs/contribution/templates_install/appname-install) |
| [json/waystone.json](json/waystone.json) | Website listing, resources, OIDC guide and setup instructions | [JSON template](https://community-scripts.org/docs/contribution/templates_json/appname) |

To edit the listing, open the [JSON metadata generator](https://community-scripts.org/json-generator), select **Import JSON** and choose `json/waystone.json`. Download the result and review the diff. Keep the website resources in sync with the CT defaults.

**Check the category ID after export.** Waystone belongs in **Dashboards & Frontends**, ID `10` in the [DevScripts category table](https://github.com/community-scripts/DevScripts/blob/main/json/metadata.json) used by the [import workflow](https://github.com/community-scripts/DevScripts/blob/main/.github/workflows/push_json_to_pocketbase.yml). In December 2026 the generator displayed ID `10` as Monitoring and exported `11` when selecting Dashboards. Keep `"categories": [10]` while the upstream table uses that ID.

## Submission notes

Start with the current [contribution guide](https://community-scripts.org/docs/contribution/contributing) and [pull request template](https://github.com/community-scripts/DevScripts/blob/main/.github/pull_request_template.md). The December 2026 criteria include six months of project history, active maintenance, 1,000 GitHub stars and official release tarballs. The [new script issue form](https://github.com/community-scripts/DevScripts/blob/main/.github/ISSUE_TEMPLATE/new-script.yaml) is separate from the PR.

### Draft for “Add Waystone LXC”

> Waystone manages browser shortcuts and site searches for individuals and small groups. The helper installs the Linux archive produced by Waystone’s GoReleaser configuration into an unprivileged Debian 13 container. The supplied systemd unit requires a locked `waystone` account. Keeping configuration in `/etc/waystone` and data in `/var/lib/waystone` lets the updater replace the contents of `/opt/waystone` without touching user data.

Add the actual host test results to the description before submission. Use **CT**, **New script** and the [Waystone repository](https://github.com/Bochlab/waystone) as the source. Keep the eligibility and AI disclosure sections intact. OpenAI Codex helped write, review and test these files. The submitting author should review them against [DevScripts’ guidelines](https://github.com/community-scripts/DevScripts/blob/main/AGENTS.md) and report the assistance accurately. Leave ARM64 marked **not tested** until the helper runs on that platform.

## Verification

From a Waystone checkout with a reviewed DevScripts clone alongside it, run the upstream header checker without creating a container.

```sh
(
  cd deploy/proxmox
  python3 -I ../../../DevScripts/.github/scripts/check-script-headers.py \
    --repo community-scripts/DevScripts --all
)
```

The [verification record](../../docs/PROGRESS.md#proxmox-helper) covers the local checks. Before opening a PR, follow the [fork testing guide](https://community-scripts.org/docs/contribution/fork_setup) on a disposable Proxmox host. Verify that the helper creates the guest, downloads an official archive and starts Waystone on port 8080. Complete setup, create a shortcut, run `update` inside the guest and confirm the shortcut, settings and counter survive. Mark only the platforms actually tested.
