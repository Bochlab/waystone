# Shortcuts and providers

A provider is the first word you type, like `go` or `git`. A shortcut is a keyword under that provider. Add each provider to your browser once. Everything under it stays in Waystone.

## Open a service

Choose **Shortcuts → New shortcut**. Keep `go`, enter `photos` as the keyword, and give it a name and the URL of your photo server. Add `pics` as an alias to make `go pics` work too.

![New shortcut for Immich with the keyword photos, the alias pics, a Media category and Favorite selected](assets/shortcut.webp)

Choose **Create shortcut**. If `go` is already in your [browser settings](browser.md), try `go photos` right away. You can also test it from **Quick launch** on the dashboard.

In **Quick launch**, enter a command and choose **Preview** to check the effective shortcut, alias, scope and destination. A local miss stays on the server. For external searches, check which host would receive your query. Preview never contacts that host or adds a visit. Pressing Enter in the input launches immediately.

When Waystone detects a directory change, Quick launch keeps your text and clears the previous preview. Launch and Preview resume once the updated directory loads. If the refresh fails, return to the tab to retry.

Administrators can share a shortcut with everyone or check **Personal** to keep it private. Regular users create personal shortcuts. Each account can store 1,000 personal shortcuts. Shared and discovered entries do not count toward this limit. **Favorite** pins the shortcut to your own dashboard.

When changing a keyword under the same provider, leave **Keep photos as an alias** checked to keep the old command working. You can promote an existing alias to the new keyword. Each shortcut can have up to 20 aliases. If a rename conflicts or exceeds the limit, the original stays in place. Dropping an old name can expose unmatched queries to the provider’s search URL. Personal matches still take priority.

If someone saves a shortcut or provider while you edit it, your save stops and the draft stays open. Open the directory in another tab to compare the latest version. Copy any changes you want to keep into the newer entry.

## Choose an icon

In a shortcut or provider editor, select the icon beside **Name**. Search by name or alias, try a suggestion, or browse **Applications** and **Generic**. Select an icon and save the entry. Your selection follows the entry across devices, even if you change its name, keyword or URL.

![Materia icon picker with Immich selected for a photo library and a button to reset to automatic](assets/icons.webp)

To use the keyboard, type a search, press ↓ to enter the results, then use the arrow keys and press Enter to choose. Escape returns to the editor without changing the selection.

Choose **Reset to automatic** and save to follow the preview again. Automatic selection checks the name, keyword or provider key, shortcut aliases and destination hostname in that order. For example, `pve` matches Proxmox VE and `pihole` matches Pi-hole. If no application matches, Waystone tries a generic symbol such as **Photos**, then a globe. Existing entries work without edits.

![Searching for home in the Modern dark icon picker on a phone](assets/icons-modern.webp)

The picker includes over 150 application logos, mostly from [Dashboard Icons](https://dashboardicons.com/) and [Simple Icons](https://simpleicons.org/), plus 19 generic Lucide symbols. Waystone serves the images itself. Matching and searching run in your browser without saving guesses, contacting destination sites or sending names to an icon service. **Browse Dashboard Icons** opens an external site only when you follow the link. You can assign only icons bundled with Waystone.

## Search another site

As an administrator, open **Providers**. **Popular** shows nine of the 50 built-in templates. Choose **All** to see every available template, browse the seven categories or search by name or shortcut. The count beside **All** drops as you add providers. Templates stay local until you add a provider and use it.

![Popular templates including Docker Hub, Proxmox VE Wiki, Proxmox VE Helper Scripts and Home Assistant Integrations](assets/providers.webp)

Choose **GitHub**, keep `git` or pick another available shortcut, then select **Create provider**. In **Browser setup**, select GitHub and add its configuration to your browser. Now `git kubernetes` searches GitHub.

Under **Homelab**, try **Docker Hub** for `docker nginx`, **Proxmox VE Wiki** for `pve backup` or **Home Assistant Integrations** for `ha zigbee`. With **Proxmox VE Helper Scripts**, `pves immich` searches the [Community Scripts catalog](https://community-scripts.org/scripts?q=immich) without running any scripts.

**Dashboard Icons** lets you search the external catalog from the address bar with `icons proxmox`. It does not import images. The destination site receives the search terms when you use a provider. Use only public terms with public sites.

Templates are starting points. Updates to the collection leave your existing providers, URLs and browser shortcuts intact.

You can edit a template before saving. For example, change the Amazon domain for your country or the Wikipedia language from `en` to `fr`. Under **Developer**, `mdn` searches Mozilla’s web development reference. You can use `docs` for your own documentation.

For a custom search, use **New provider** and replace the query in the destination with `{q}`. For example, `https://wiki.example.com/search?q={q}` sends the search words to your wiki.

## URL parameters

If you enter only `go repo bochlab`, choose the repository suggestion and append a space and `waystone` in **Arguments**. You can cancel without counting a visit.

Use placeholders after the hostname. Waystone encodes each value before inserting it. Use literal slashes between path segments.

| Keyword under `go` | Destination URL | Try it |
| --- | --- | --- |
| `repo` | `https://github.com/{1}/{2}` | `go repo bochlab waystone` |
| `issues` | `https://github.com/Bochlab/waystone/issues?q={q}` | `go issues browser setup` |

`{q}` uses all words after the shortcut. `{1}` through `{9}` select individual words. For these examples you only need the `go` browser entry.

If a substituted path segment is exactly `.` or `..`, Waystone asks for a different value. Browsers treat those segments as navigation. Dots in filenames, version numbers and search terms in a query string work as usual.

## Managed shortcuts

The Docker or Kubernetes label under a keyword identifies a [discovered shortcut](discovery.md). Search for `docker` or `kubernetes` to filter the directory. You can favorite these entries. Change the label or annotation in the deployment to edit the link. An **Unavailable** entry no longer owns its keyword.

## Unknown keywords

Try `go potos` after saving `go photos`. With the default local provider, **Did you mean?** offers the saved Immich shortcut. Select it to open your photo library, or edit the search and choose **Try again**. Waystone waits for your choice. Only opening a destination counts a visit.

![Waystone suggests Immich for go potos and offers to add potos as a new shortcut](assets/suggestions.webp)

If you meant `potos`, choose **Add “potos” as a new shortcut**. This works even when there are no suggestions. Check the provider and keyword, enter a name and destination, then choose **Create shortcut**. For `go potos summer album`, the editor fills in only `go` and `potos`. Cancelling leaves your directory unchanged.

![The add shortcut link on a phone in Modern dark with no matching keyword](assets/new-keyword.webp)

Sign in to see up to 50 matches, ranked by keyword or alias in the current provider. Each row shows the command and destination host. Personal shortcuts take precedence over shared ones. If a shortcut uses [parameters](#url-parameters), Waystone keeps the words after the typo or asks for arguments when needed.

Leave a provider’s **Search URL** empty to keep misses local. Setting a search URL forwards the full unmatched query, including any typos, to that site. The provider editor shows the receiving hostname before you save. That site can also receive [unavailable discovered keywords](discovery.md#check-the-result) when there is no active personal or shared match.
