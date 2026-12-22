# Connect the address bar

[Chrome, Chromium and Brave](#chrome-and-chromium) · [Edge](#edge) · [Firefox](#firefox) · [Managed Chrome](#google-workspace-and-chrome-policy)

Set up `go` once in each browser profile. Keep the [saved URL](compatibility.md#migration-examples) when upgrading unless your provider key or origin changes. Every shortcut under it works immediately. To follow along, [create a shortcut](shortcuts.md#open-a-service) called `photos` first, or use a keyword you already have.

Open **Browser setup** on your Waystone server. Choose your browser and select the **Waystone · go** provider. Keep that tab open so you can copy the three values into a second tab.

![Waystone Browser setup with the settings address and the three values to copy](assets/browser.webp)

**Use the URL from your own installation.** The screenshots use `go.example.com` as an example. Keep the literal `%s` at the end. Choose **Copy** beside each value. If the browser blocks automatic copying, Waystone selects the text for you. Press Ctrl+C or ⌘C, or tap **Copy** in the selection menu.

**Prefer a different keyword?** Enter an unused word such as `ws` in the browser’s **Shortcut** or **Keyword** field. Keep `/s/go?q=%s` in the URL. You can now type `ws photos` while others keep using `go photos`.

## Chrome and Chromium

**Brave** uses the same Site search controls as Chrome. Choose **Brave** in Waystone to copy its settings address. The screenshots below show Chrome.

1. Open a new tab. Paste the settings address for your browser into the address bar and press Enter.

   **Chrome and Chromium**

   ```text
   chrome://settings/searchEngines
   ```

   **Brave**

   ```text
   brave://settings/searchEngines
   ```

2. Scroll to **Site search** and choose **Add**. Leave your default search engine alone.

   ![Chrome Settings with Add at the right of Site search](assets/chrome-search.png)

3. Copy **Name**, **Shortcut** and **URL** from Waystone, in that order. The first two should read `Waystone` and `go`. Select **Add**.

   ![Chrome Add site search dialog filled in with Waystone, go and the example URL ending in %s](assets/chrome-add.png)

4. In the address bar, type `go` and press Tab. When Waystone appears, type `photos` and press Enter. Space also works if **Space or Tab** is selected in [Chrome’s site search settings](https://support.google.com/chrome/answer/95426?hl=en).

## Edge

1. Open a new tab. Paste this address into the address bar and press Enter.

   ```text
   edge://settings/privacy/services/search/searchEngines
   ```

2. Under **Address bar search engines**, choose **Add search engine**. On older versions, look for **Manage search engines** in [Address bar and search](https://support.microsoft.com/en-us/microsoft-edge/change-your-default-search-engine-in-microsoft-edge-cccaf51c-a4df-a43e-8036-d4d2c527a791).

   ![Edge Settings with Add search engine on the right](assets/edge-search.png)

3. Copy **Search engine**, **Shortcut** and **URL** from Waystone. The first two should read `Waystone` and `go`. Select **Add**.

   ![Edge Add search engine dialog with the three example fields filled and Add at bottom right](assets/edge-add.png)

4. In the address bar at the top of the window, type `go` and press Space or Tab. When you see **Search Waystone**, type `photos` and press Enter.

## Firefox

1. In a new desktop Firefox tab, paste this address into the address bar and press Enter.

   ```text
   about:preferences#search
   ```

2. Under **Additional search engines**, choose **Add search engine**. You can also type `Add search engine` in **Find in Settings** to highlight it. Some [Firefox versions](https://support.mozilla.org/en-US/kb/add-custom-search-engine-firefox) call this **Search Shortcuts → Add**.

   ![Firefox Settings with Add search engine highlighted under Additional search engines](assets/firefox-search.png)

3. Copy **Search engine name**, then **URL**, then **Keyword**. Firefox marks the keyword as optional. Enter `go` here so the shortcut works. Select **Add Engine**.

   ![Firefox Add Search Engine dialog with Waystone first, the example URL second and go in Keyword](assets/firefox-add.png)

4. In the address bar, type `go`, press **Space**, type `photos` and press Enter. Tab can move the keyboard focus away from the address bar.

## Check your setup

- **Your usual search site opened.** Check that `go` is unique in this browser profile. Use the address bar at the top of the window. In Chrome, Edge or Brave, try Tab after `go`.
- **Waystone opened.** Sign in with the account that owns the shortcut. If you mistyped the keyword, [choose a suggestion or add a shortcut](shortcuts.md#unknown-keywords). Check the provider, keyword and aliases under **Shortcuts**.
- **The server is unreachable.** Use an address you can open from this device. A browser on another machine cannot use the server’s `localhost`. Use HTTPS for shared access.

In Waystone, expand **Browser setup → Troubleshoot a shortcut** and paste the test URL into a new tab. If it opens the right destination, check the three fields saved in the browser. Add another provider, such as `git`, by selecting it in Waystone and repeating the steps with its own values.

For a visible pause, [time the lookup separately from the destination](performance.md).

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

## Native browser release check

Automated page tests exercise Chromium, Firefox and WebKit. They cannot verify a browser’s native site-search settings, address-bar dispatch or managed policy.

1. In fresh **Chrome**, **Edge**, **Firefox** and **Brave** desktop profiles, follow the instructions above using a local synthetic site. Save the exact URL including `%s`. Restart and confirm the entry persists.
2. Try `go` then Space, and Tab where supported. Open a known keyword and alias. Check that a parameter such as `café & #1` arrives intact and a typo stays local with the default provider.
3. Sign out and check sign-in return. Sign in and verify a personal override, then edit the destination and try again without re-registering. Confirm one uncached Waystone 302 for a signed-in hit.
4. Record browser and OS versions, activation method, pass or failure and any visible delay. Keep private addresses and profile data out of the results.

## How resolution works

Waystone checks the first word after the provider against your keywords and aliases, ignoring case. Personal matches take precedence over shared matches. If nothing matches, Waystone uses the provider’s [fallback behavior](shortcuts.md#unknown-keywords).

With anonymous navigation enabled, signed-out visitors can only use shared shortcuts and provider fallbacks. If you have a personal override, signing out exposes the shared destination to your browser. Suggestions require sign-in.

*Google Chrome is a trademark of Google LLC. Firefox is a trademark of the Mozilla Foundation. Microsoft Edge screenshots © Microsoft. Used with permission from Microsoft.*
