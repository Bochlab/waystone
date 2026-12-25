# Connect your browser

[Chrome and Brave](#chrome-and-chromium) · [Edge](#edge) · [Firefox](#firefox)

You do this once in each browser. After that, every shortcut you add to Waystone works right away.

First [create a shortcut](shortcuts.md#open-a-service) called `photos`, so you have something to try. Then open **Browser setup** in Waystone and keep that tab open. It has the three values you need.

![Browser setup in Waystone with the name, shortcut and URL to copy](assets/browser.webp)

**Copy the values from your own Waystone.** The pictures below use `go.example.com` as an example. Keep the `%s` at the end of the URL.

## Chrome and Chromium

These steps also work in Brave. The screenshots show Chrome.

1. Open a new tab. Paste this address into the address bar and press Enter.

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

3. Copy **Name**, **Shortcut** and **URL** from Waystone. Select **Add**.

   ![Chrome Add site search dialog filled in with Waystone, go and the example URL ending in %s](assets/chrome-add.png)

4. In the address bar, type `go` and press Tab. When Waystone appears, type `photos` and press Enter. Space works too if **Space or Tab** is selected on the settings page.

## Edge

1. Open a new tab. Paste this address into the address bar and press Enter.

   ```text
   edge://settings/privacy/services/search/searchEngines
   ```

2. Under **Address bar search engines**, choose **Add search engine**.

   ![Edge Settings with Add search engine on the right](assets/edge-search.png)

3. Copy **Search engine**, **Shortcut** and **URL** from Waystone. Select **Add**.

   ![Edge Add search engine dialog with the three example fields filled and Add at bottom right](assets/edge-add.png)

4. In the address bar at the top of the window, type `go` and press Space or Tab. When you see **Search Waystone**, type `photos` and press Enter.

## Firefox

1. In a new desktop Firefox tab, paste this address into the address bar and press Enter.

   ```text
   about:preferences#search
   ```

2. Under **Additional search engines**, choose **Add search engine**. Older versions call this **Search Shortcuts → Add**.

   ![Firefox Settings with Add search engine highlighted under Additional search engines](assets/firefox-search.png)

3. Copy **Search engine name**, then **URL**, then **Keyword**. Firefox calls the keyword optional, but Waystone needs it. Select **Add Engine**.

   ![Firefox Add Search Engine dialog with Waystone first, the example URL second and go in Keyword](assets/firefox-add.png)

4. In the address bar, type `go`, press **Space**, type `photos` and press Enter. Tab can move the keyboard focus away from the address bar.

## If it does not work

- **Your normal search opened.** In Chrome, Edge or Brave, press Tab after `go` instead of Space. Check that no other search engine in this browser uses `go`.
- **Waystone opened instead of your shortcut.** Sign in and check the spelling. Waystone suggests similar shortcuts.
- **The page cannot be reached.** `localhost` works only on the computer that runs Waystone. For other devices, [set up network access](deployment.md#use-it-from-other-computers) and add the new URL to your browser.

To test the server without the browser settings, open **Browser setup → Troubleshoot a shortcut** and paste the test URL into a new tab.

## Use a different word

You can enter any free word as the shortcut in your browser, such as `ws` instead of `go`. Keep the URL as it is. The word is yours alone, so other people can still use `go`.

To add another [search provider](shortcuts.md#search-another-site), such as `git`, select it in **Browser setup** and repeat the steps with its values.

## Google Workspace and Chrome policy

An administrator can add Waystone to every managed Chrome browser and Chromebook.

1. In Waystone, open **Browser setup → Managed Chrome & Google Workspace**. It lists the name, shortcut and URL of each provider.
2. In the Google Admin console, open **Devices → Chrome → Settings → Users & browsers** and find **Site search**.
3. Enter the values for a test group first. A managed URL ends in `{searchTerms}` instead of `%s`.
4. On a managed device, open `chrome://policy`, choose **Reload policies** and try a shortcut.

See [Google’s policy guide](https://support.google.com/chrome/a/answer/2657289) for more.

*Google Chrome is a trademark of Google LLC. Firefox is a trademark of the Mozilla Foundation. Microsoft Edge screenshots © Microsoft. Used with permission from Microsoft.*
