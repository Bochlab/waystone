# Principles and roadmap

Waystone should feel instant when you type `go photos` and stay simple enough to run on a small home server.

## Project principles

- Ship one executable. A writable directory and SQLite are enough. Support PostgreSQL for operators who prefer it.
- Resolve a successful address-bar lookup in one Waystone request without JavaScript. Honor edits immediately. Keep previews free of visits.
- Keep personal shortcuts private, even from other administrators. Explain where unmatched queries go. Keep external integrations optional and discovery opt-in for both the installation and each service.
- Make both Materia and Modern work with a keyboard, a phone and a desktop.
- Keep tests and delivery fast. Add a regression at the lowest layer that exercises the behavior. Reuse existing browser journeys and builds. Run large benchmarks on demand and upgrade rehearsals on release candidates.

## Accepted work

The [icon picker](shortcuts.md#choose-an-icon), [icon catalog for REST and MCP](api.md#icons) and [version 2 directory files](backup.md#portable-directory-files) require Waystone v0.4.0 or later. Check the [latest release](https://github.com/Bochlab/waystone/releases/latest) before upgrading.

Version 0.3.1 restored clipboard copying on local HTTP sites. Version 0.3.0 completed the [readiness tracker](https://github.com/Bochlab/waystone/issues/17).

- **Speed** — measured [address-bar latency](https://github.com/Bochlab/waystone/issues/18), kept [counting failures](https://github.com/Bochlab/waystone/issues/2) off the redirect path and reduced [directory transfers](https://github.com/Bochlab/waystone/issues/11).
- **Reliable updates** — added checks for [published downloads](https://github.com/Bochlab/waystone/issues/5), rehearsed [upgrade and rollback](https://github.com/Bochlab/waystone/issues/4) and clarified [release support](https://github.com/Bochlab/waystone/issues/12) and [compatibility](https://github.com/Bochlab/waystone/issues/15).
- **Administration** — added [owner recovery](https://github.com/Bochlab/waystone/issues/3), [account suspension](https://github.com/Bochlab/waystone/issues/7), [large transfers](https://github.com/Bochlab/waystone/issues/6), [optional metrics](https://github.com/Bochlab/waystone/issues/8) and [safe diagnostics](https://github.com/Bochlab/waystone/issues/16).
- **Everyday use** — explained [search privacy](https://github.com/Bochlab/waystone/issues/9), checked [browser compatibility](https://github.com/Bochlab/waystone/issues/10) and [accessibility](https://github.com/Bochlab/waystone/issues/13), and [published these principles](https://github.com/Bochlab/waystone/issues/14).

Follow the [release support](support.md) and [compatibility](compatibility.md) policies when planning changes. Before 1.0, maintainers still need to arrange an independent security review and watch first-time users set up their own browser and launch a shortcut.

## Ideas under consideration

First-use feedback could point to clearer browser setup steps. Real deployment measurements could justify further work on large directories. Share a reproducible workflow and anonymized timings with any proposal.

## Deferred

Multi-replica coordination and long-term maintenance of multiple release lines are outside this tracker. Proposals should explain how a single-instance installation stays fast, private and easy to upgrade.
