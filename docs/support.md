# Release support

[Report security concerns privately](https://github.com/Bochlab/waystone/security/advisories/new), including on older versions. Omit credentials, addresses, queries and identifying details.

## Collect diagnostics

As a signed-in administrator, open **Settings → Diagnostics → Show diagnostics** and review the summary before sharing it. **Copy Diagnostics summary** copies the version, database status, sign-in methods, MCP setting and discovery status. Discovery times are UTC and reset on restart. Custom builds may report `dev`.

In open mode or if sign-in fails, use `waystone version` and `/readyz`. Include the installation method and relevant browser version. For slow lookups, [time a synthetic shortcut](performance.md#investigate-a-slow-lookup). Omit logs and raw configuration.

## Maintenance policy

- Maintain one stable line. Support the [latest stable release](https://github.com/Bochlab/waystone/releases/latest) until its replacement. When 1.0 ships it supersedes 0.x. The 1.x compatibility guarantees do not extend the maintenance period of an older minor or patch. Test fixes there and ship them in the next stable release. No response time or long-term support period is guaranteed.
- Reproduce older issues on an upgraded copy. Backport only by exception for serious issues when immediate upgrades are unsafe. Announce exceptions in the advisory or release notes.
- Test development builds with isolated data. They may change without notice.
- For retired installation methods, document the replacement, last tested version and removal conditions in the guide and release notes. Maintenance ends at removal.

## Before updating

Check the [compatibility policy](compatibility.md), required intermediate versions and release notes. [Verify the release](../SECURITY.md#verify-a-release) and test the [upgrade](deployment.md#health-and-upgrades) on a copy. For [rollback](backup.md#upgrades-and-changing-engines), restore the previous executable, configuration and matching database backup. Review sessions and tokens.
