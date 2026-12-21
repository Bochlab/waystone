# Principles and roadmap

Waystone should feel instant when you type `go photos` and stay simple enough to run on a small home server.

## Project principles

- Ship one executable. A writable directory and SQLite are enough. Support PostgreSQL for operators who prefer it.
- Resolve a successful address-bar lookup in one Waystone request without JavaScript. Honor edits immediately. Keep previews free of visits.
- Keep personal shortcuts private, even from other administrators. Explain where unmatched queries go. Keep external integrations optional and discovery opt-in for both the installation and each service.
- Make both Materia and Modern work with a keyboard, a phone and a desktop.
- Keep tests and delivery fast. Add a regression at the lowest layer that exercises the behavior. Reuse existing browser journeys and builds. Run large benchmarks on demand and upgrade rehearsals on release candidates.

## Accepted work

The [readiness tracker](https://github.com/Bochlab/waystone/issues/17) records scope and completion. Check release notes for availability. There are no target dates.

- **Speed** — measure [address-bar latency](https://github.com/Bochlab/waystone/issues/18), keep [counting failures](https://github.com/Bochlab/waystone/issues/2) off the redirect path and reduce [directory transfers](https://github.com/Bochlab/waystone/issues/11).
- **Reliable updates** — verify [published downloads](https://github.com/Bochlab/waystone/issues/5), rehearse [upgrade and rollback](https://github.com/Bochlab/waystone/issues/4) and clarify [release support](https://github.com/Bochlab/waystone/issues/12) and [compatibility](https://github.com/Bochlab/waystone/issues/15).
- **Administration** — provide [owner recovery](https://github.com/Bochlab/waystone/issues/3), [account suspension](https://github.com/Bochlab/waystone/issues/7), [large transfers](https://github.com/Bochlab/waystone/issues/6), [optional metrics](https://github.com/Bochlab/waystone/issues/8) and [safe diagnostics](https://github.com/Bochlab/waystone/issues/16).
- **Everyday use** — explain [search privacy](https://github.com/Bochlab/waystone/issues/9), exercise [browser compatibility](https://github.com/Bochlab/waystone/issues/10), test [accessibility](https://github.com/Bochlab/waystone/issues/13) and [publish these principles](https://github.com/Bochlab/waystone/issues/14).

Follow the [release support](support.md) and [compatibility](compatibility.md) policies when planning changes. Before 1.0, maintainers still need to arrange an independent security review and watch first-time users set up their own browser and launch a shortcut.

## Ideas under consideration

First-use feedback could point to clearer browser setup steps. Real deployment measurements could justify further work on large directories. Share a reproducible workflow and anonymized timings with any proposal.

## Deferred

Multi-replica coordination and long-term maintenance of multiple release lines are outside this tracker. Proposals should explain how a single-instance installation stays fast, private and easy to upgrade.
