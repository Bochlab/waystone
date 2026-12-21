# Release support

Use the [latest stable release](https://github.com/Bochlab/waystone/releases/latest). [Report security concerns privately](https://github.com/Bochlab/waystone/security/advisories/new), including on older versions. Remove credentials, URLs, search terms and identifying details.

## Collect diagnostics

Sign in as an administrator, open **Settings → Diagnostics** and choose **Show diagnostics**. Review the version, database engine and readiness, sign-in methods, MCP setting and discovery status. The last successful discovery times are UTC and reset on restart. A custom build may show `dev`. Choose **Copy Diagnostics summary** or use your device’s copy command on the selected text if the clipboard is unavailable. Nothing is submitted automatically.

This view requires a working authenticated session and is unavailable in open mode. If the database cannot authenticate you, use `waystone version` on the host and check `/readyz`. For a browser issue include the browser version and installation method separately. For slow lookups, collect [timings with a synthetic shortcut](performance.md#investigate-a-slow-lookup). Leave out addresses, credentials, account names, real queries, raw configuration and logs.

## Proposed maintenance scope

Maintainers still need to approve the supported window, backport criteria and retirement process below. There is no promised response time or long-term support period.

| Installation | Recommended action | Proposed maintenance |
| --- | --- | --- |
| Latest stable 0.x | Follow release notes and apply updates | Test fixes here and ship them in the next stable release. Support lasts until the next stable release replaces it. |
| Earlier 0.x | Reproduce on an upgraded copy | No routine backports. Consider an exceptional patch for a serious issue when an immediate upgrade is unsafe. Announce any exception in the advisory or release notes. |
| Branches, snapshots and prereleases | Use isolated test data | Development builds may change without notice. Rebuild from current source or return to a stable backup. |
| Deprecated installation methods | Follow the published migration path | Announce the replacement, last tested version and removal conditions in the guide and release notes. No maintenance after removal. |

## Before updating

Review the [integration compatibility and deprecation policy](compatibility.md) before changing browser registrations or automation.

1. Read the release notes for breaking changes and installation-specific steps. [Verify the downloads](https://bochlab.github.io/waystone/docs/downloads/#verify-release-provenance).
2. [Back up](backup.md) the database, executable and configuration. Test the [upgrade](deployment.md#health-and-upgrades) on a copy. For a large jump, follow any required intermediate versions.
3. If necessary, [roll back](backup.md#upgrades-and-changing-engines) with the previous executable **and** its matching backup. Recheck sessions and tokens after restore.
