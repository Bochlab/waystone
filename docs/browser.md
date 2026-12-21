# Connect the address bar

Open **Browser setup** from the Waystone installation you want to use. Select a browser and provider. Copy each field using the buttons. If the clipboard is unavailable on an HTTP host, the field is selected so you can copy it manually.

| Field | Example |
| --- | --- |
| Name | Waystone |
| Shortcut or keyword | `go` |
| URL with the search placeholder | `https://go.example.com/s/go?q=%s` |

Replace the origin with your installation. A browser on another machine cannot use the server’s `localhost`. Use HTTPS for a shared service. Sign in from the browser profile that will use these shortcuts.

![Browser setup showing the name, shortcut, and search URL to copy into a browser](assets/browser.webp)

## Chrome and Chromium

1. Open `chrome://settings/searchEngines`. Alternatively, go to **Settings → Search engine → Manage search engines and site search**.
2. Beside **Site search**, select **Add**. Fill in the three fields above and save.
3. Enter `go` in the address bar. Press Tab or Space to activate the engine, type `photos`, then press Enter. Check the keyboard shortcut setting if Space does not activate site search.

See [Chrome’s site search guide](https://support.google.com/chrome/answer/95426?hl=en).

## Edge

1. Open `edge://settings/privacy/services/search/searchEngines`. On older versions, look for **Manage search engines** under **Address bar and search**.
2. Under **Address bar search engines**, choose **Add search engine**. Enter the name, shortcut and URL, then select **Add**.
3. Type `go`, press Tab or Space, type `photos` and press Enter. Use the address bar at the top of the window. A search box on a new tab can behave differently.

See [Microsoft’s address bar settings guide](https://support.microsoft.com/en-us/microsoft-edge/change-your-default-search-engine-in-microsoft-edge-cccaf51c-a4df-a43e-8036-d4d2c527a791).

## Firefox

1. In desktop Firefox 140 or later, open `about:preferences#search`.
2. Under **Additional search engines**, choose **Add search engine**. Earlier versions call this **Search Shortcuts → Add**.
3. Enter the engine name, URL containing `%s` and keyword `go`. Select **Add Engine**.
4. Type `go photos` in the address bar and press Enter. If the keyword is in use, change the existing shortcut or choose another keyword.

See [Mozilla’s instructions](https://support.mozilla.org/en-US/kb/add-custom-search-engine-firefox).

## Google Workspace and Chrome policy

Managed desktop Chrome and ChromeOS support [SiteSearchSettings](https://chromeenterprise.google/intl/en_uk/policies/site-search-settings/) from Chrome 128. This policy uses **{searchTerms}** in the URL. Manual browser setup uses **%s**.

In Waystone, expand **Managed Chrome & Google Workspace** on the setup page. Copy the generated JSON for the enabled providers. This example policy file configures two providers on Linux.

```json
{
  "SiteSearchSettings": [
    {"name":"Waystone","shortcut":"go","url":"https://go.example.com/s/go?q={searchTerms}"},
    {"name":"GitHub","shortcut":"git","url":"https://go.example.com/s/git?q={searchTerms}"}
  ]
}
```

In the Google Admin console, select **Devices → Chrome → Settings → Users & browsers**. Choose a test organizational unit or group. Find **Site search** and enter the name, shortcut and URL from each array item into its corresponding field. Review user overrides and existing keyword collisions before expanding the rollout. Save and reload policies from `chrome://policy`. Confirm the effective policy and test a shortcut with a managed profile. See [Google’s policy guide](https://support.google.com/chrome/a/answer/2657289).

Browser configuration and sign-in are separate. To use Workspace identities through Authentik, see [the Authentik example](authentik.md#optional-upstream-identity-source).

## How resolution works

Waystone checks the first word after the provider against your keywords and aliases, ignoring case. Personal matches take precedence over shared matches. If nothing matches, Waystone uses the provider’s [fallback behavior](shortcuts.md#unknown-keywords).

With anonymous navigation enabled, signed-out visitors can only use shared shortcuts and provider fallbacks. If you have a personal override, signing out exposes the shared destination to your browser. Suggestions require sign-in.

If you see a web search for the full command, the browser has not activated its shortcut. If you see a Waystone page, check the provider, keyword and sign-in status. Test `/s/go?q=photos` directly against your installation to separate these cases.
