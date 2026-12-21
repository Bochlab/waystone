# Shortcuts and providers

A provider is the first word you type, like `go` or `git`. A shortcut is a keyword under that provider. Add each provider to your browser once. Everything under it stays in Waystone.

## Open a service

Choose **Shortcuts → New shortcut**. Keep `go`, enter `photos` as the keyword, and give it a name and the URL of your photo server. Add `pics` as an alias to make `go pics` work too.

![New shortcut for Immich with the keyword photos, the alias pics, a Media category and Favorite selected](assets/shortcut.webp)

Choose **Create shortcut**. If `go` is already in your [browser settings](browser.md), try `go photos` right away. You can also test it from **Quick launch** on the dashboard.

Administrators can share a shortcut with everyone or check **Personal** to keep it private. Regular users create personal shortcuts. Each account can store 1,000 personal shortcuts. Shared and discovered entries do not count toward this limit. **Favorite** pins the shortcut to your own dashboard.

## Search another site

As an administrator, open **Providers**. Choose a popular site, browse a category or search all 50 templates by name or shortcut. Templates stay local until you add a provider and use it.

![Popular templates including Google, YouTube, Wikipedia, Google Maps, Reddit, Amazon, GitHub, Google Images and DuckDuckGo](assets/providers.webp)

Choose **GitHub**, keep `git` or pick another available shortcut, then select **Create provider**. In **Browser setup**, select GitHub and add its configuration to your browser. Now `git kubernetes` searches GitHub.

You can edit a template before saving. For example, change the Amazon domain for your country or the Wikipedia language from `en` to `fr`. Under **Developer**, `mdn` searches Mozilla’s web development reference. You can use `docs` for your own documentation.

For a custom search, use **New provider** and replace the query in the destination with `{q}`. For example, `https://wiki.example.com/search?q={q}` sends the search words to your wiki.

## URL parameters

Use placeholders after the hostname. Waystone encodes each value before inserting it. Use literal slashes between path segments.

| Keyword under `go` | Destination URL | Try it |
| --- | --- | --- |
| `repo` | `https://github.com/{1}/{2}` | `go repo bochlab waystone` |
| `issues` | `https://github.com/Bochlab/waystone/issues?q={q}` | `go issues browser setup` |

`{q}` uses all words after the shortcut. `{1}` through `{9}` select individual words. For these examples you only need the `go` browser entry.

## Managed shortcuts

The Docker or Kubernetes label under a keyword identifies a [discovered shortcut](discovery.md). Search for `docker` or `kubernetes` to filter the directory. You can favorite these entries. Change the label or annotation in the deployment to edit the link. An **Unavailable** entry no longer owns its keyword.

## Unknown keywords

Leave a provider’s **Search URL** empty to see suggestions for unknown keywords when signed in. Set a search URL to forward the full unmatched query, including any typos, to that site. The provider editor shows the receiving hostname before you save. That site can also receive [unavailable discovered keywords](discovery.md#check-the-result) when there is no active personal or shared match. Keep the default `go` provider local if your keywords are private.
