# Shortcuts and searches

The first word you type is a **provider**, such as `go` or `git`. You add each provider to your browser once. The next word is a **shortcut**, such as `photos`. You can add as many shortcuts as you like without touching your browser again.

## Open a service

1. Choose **New shortcut**.
2. Keep the provider `go`. Enter the keyword `photos`, a name and the address.
3. Add other words for the same shortcut under **Aliases**, such as `pics`.
4. Choose **Create shortcut**. Now `go photos` works.

![New shortcut for Immich with the keyword photos and the alias pics](assets/shortcut.webp)

**Personal** shortcuts are yours alone. Not even an administrator can see them. Only administrators can create shared shortcuts. If a personal and a shared shortcut have the same keyword, yours opens.

If you rename a keyword, keep the old one as an alias. Otherwise the old word stops working.

Use **Quick launch** on the dashboard to try a shortcut. **Preview** shows where it goes without opening it.

## Search another site

A provider with a search address sends your words to that site. As an administrator, open **Providers** and pick one of the 50 templates.

![Popular search providers, including GitHub, YouTube and Docker Hub](assets/providers.webp)

1. Choose **GitHub** and then **Create provider**.
2. Open **Browser setup**, select GitHub and [add it to your browser](browser.md).
3. Type `git kubernetes` in the address bar to search GitHub.

You can change a template first, for example to use Amazon or Wikipedia in your own language.

For your own site, choose **New provider** and put `{q}` where the search words go. For example, `https://wiki.example.com/search?q={q}`.

## URL parameters

A shortcut can also take words. `{q}` stands for everything after the keyword. `{1}` to `{9}` stand for single words.

| Keyword | Address | What you type |
| --- | --- | --- |
| `repo` | `https://github.com/{1}/{2}` | `go repo bochlab waystone` |
| `issues` | `https://github.com/Bochlab/waystone/issues?q={q}` | `go issues browser setup` |

Put them after the host name.

## Choose an icon

Waystone picks an icon from the name, keyword or address. To choose another, select the icon beside **Name**. There are over 150 app logos and 19 general symbols.

![Icon picker with Immich selected and a button to go back to automatic](assets/icons.webp)

All icons come with Waystone, so nothing is loaded from other sites.

## Unknown keywords

If you type `go potos`, Waystone suggests `go photos`. You can also add `potos` as a new shortcut.

![Waystone suggests Immich for go potos and offers to add potos](assets/suggestions.webp)

This works for providers without a search address, such as `go`. A provider with one sends words it does not know to that site, including typos. The provider editor shows which site that is.

## Discovered shortcuts

A `docker` or `kubernetes` label in the list means that the shortcut comes from [automatic discovery](discovery.md). Change it at the service, not in Waystone.
