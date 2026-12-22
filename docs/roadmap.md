# Principles and roadmap

Waystone should feel instant when you type `go photos` and stay simple enough to run on a small home server.

## Project principles

- Ship one executable. A writable directory and SQLite are enough. Support PostgreSQL for operators who prefer it.
- Resolve a successful address-bar lookup in one Waystone request without JavaScript. Honor edits immediately. Keep previews free of visits.
- Keep personal shortcuts private, even from other administrators. Explain where unmatched queries go. Keep external integrations optional and discovery opt-in for both the installation and each service.
- Make both Materia and Modern work with a keyboard, a phone and a desktop.
- Keep tests and delivery fast. Add a regression at the lowest layer that exercises the behavior. Reuse existing browser journeys and builds. Run large benchmarks on demand and upgrade rehearsals on release candidates.

## Before 1.0

- Arrange an independent security review and observe new users setting up a browser and opening their first shortcut.
- Use reproducible workflows and anonymized timings to prioritize large-directory improvements. See the [readiness report](reports/17.md) for previous results.
- Check [release support](support.md) and [compatibility](compatibility.md) when proposing changes. [GitHub Releases](https://github.com/Bochlab/waystone/releases) records shipped work.

Multi-replica coordination and long-term support for multiple release lines remain deferred.
