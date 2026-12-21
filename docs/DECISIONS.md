# Design decisions

## Browser first

[crhuber/golinks](https://github.com/crhuber/golinks) demonstrates the value of a lightweight binary. [armand1m/golinks](https://github.com/armand1m/golinks) documents native custom search and suggestions, and [GoLinks](https://www.golinks.io/) illustrates team discovery. Give each browser provider a stable URL. Shortcuts live beneath it and can change independently of the browser. Support aliases and positional parameters like those explored by [mkende](https://github.com/mkende/golink-url-shortener), with a deliberately small substitution grammar. Keep [Tailscale golink](https://github.com/tailscale/golink)'s private-by-default spirit without coupling identity to a network provider.

## One process

Use Go and Chi with embedded Vite assets. React is useful for the interactive editor and browser setup. It runs only on management pages and misses. A successful navigation needs no JavaScript. Use database/sql, pure-Go SQLite for portable builds and pgx for PostgreSQL. Indexed aliases and atomic counters avoid a cache or background queue. One running replica keeps coordination and backup simple. Keep API, MCP and browser validation in the same catalog code.

## Artwork and naming

[Materia UI](https://www.materia-ui.com/) and its [source](https://github.com/bruceblay/materia-ui) inspire the blue windows and RPG styling. Avoid redistributing game sprites, audio and fonts of uncertain provenance. See [art notes](art.md).

Waystone is a descriptive working name in a crowded space. An independent [Waystone Browser](https://waystone.njb1966.com/) exists, and there is a [reported UK software application](https://www.trademarkelite.com/uk/trademark/trademark-detail/UK00004487967/WAYSTONE). The project owner approved publishing source under bochlab/waystone with a distinct description. This search does not establish trademark clearance or affiliation.
