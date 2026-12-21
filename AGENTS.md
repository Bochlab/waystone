# Working on Waystone

Waystone turns browser searches into redirects. Keep the default install usable with a single executable and a writable directory. A successful address-bar lookup should require one request to Waystone and no client-side JavaScript.

## Where behavior belongs

- `internal/catalog` owns keyword resolution, URL expansion, permissions on shortcuts and storage. Browser redirects, REST and MCP share these rules. A preview must never increment a visit counter.
- `internal/auth` owns identity, sessions, OIDC and API tokens. Keep personal shortcuts private and test changes as both a regular user and an administrator.
- `internal/discovery` lists explicitly opted-in routes and containers. Only complete snapshots reach the catalog. Keep discovery disabled by default and test how updates, conflicts and outages affect shared links.
- `internal/server` connects HTTP and MCP to the catalog. Keep request limits and visibility consistent across clients. Check `web/src/api.ts`, `web/src/model.ts` and [the API guide](docs/api.md) when changing either interface.
- `web/src` serves both themes. Share interaction logic and check Materia and Modern at phone and desktop widths.
- `site/` builds the public address-bar preview and guides from `README.md` and `docs/`. Keep the preview local to the browser and use only example data.

## Verification

Build `web/dist` before running the Go suite. Go embeds those files at compile time, so rebuild the binary before testing UI changes with Playwright.

Use the [development and test commands](CONTRIBUTING.md#local-development) for the affected paths. Cover database changes on SQLite and a disposable PostgreSQL database. Keep examples and test fixtures free of credentials and real network addresses.
