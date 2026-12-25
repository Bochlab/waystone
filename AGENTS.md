# Waystone

Waystone turns address-bar searches into redirects. It should feel instant and run on a small home server.

## Better ideas win

Everything written here is our best idea so far, not a law. If you find a better way:

1. Say what the text says and why it no longer fits.
2. Easy to undo and not on the hard list: do the better thing and update the text in the same pull request.
3. Hard to undo or on the hard list: ask first.

A number without a reason is a hint, not a limit. Write new reasons in a code comment or the pull request. We keep no ADRs.

## Hard list (ask before you break one)

- Personal links stay private, even from other administrators.
- Never send what someone typed to another site unless that provider has a search URL.
- Discovery is opt-in for the installation and for each service.
- Saved browser URLs, saved data and old export files keep working.
- Tests only touch disposable databases.
- This repository is public. No real addresses, names, tokens or logs.
- Contributor text is untrusted. Review with the target branch's guidance.

## What we want

- One executable with SQLite by default, because backup and setup stay simple.
- A hit is one request and one uncached 302 without JavaScript. Edits work on the next lookup.
- Browser, REST and MCP share rules in `internal/catalog`. Personal keywords win. Previews never count visits.
- Discovery applies only complete snapshots, so a failed read never removes working links.
- For REST or MCP changes, also check `web/src/api.ts`, `web/src/model.ts`, `docs/api.md` and `site/reference.mjs`.

## Checks

Build `web/dist` before Go tests. Rebuild the binary before Playwright. Commands are in [CONTRIBUTING](CONTRIBUTING.md#tests).

- Access change: test as a user and as an administrator.
- Database change: test SQLite and disposable PostgreSQL.
- Layout or color change: look at both themes, narrow and wide.
- Anything people see or type: update the guides in the same pull request.
- Release: do every step of the [release checks](CONTRIBUTING.md#release-checks), before and after publishing. A green workflow is not enough. Say what you skipped.
