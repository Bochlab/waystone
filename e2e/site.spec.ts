import { expect, test } from '@playwright/test'

test('preview commands and search the public docs under a project path', async ({ page }) => {
  const root = 'https://example.org/waystone/'
  const unexpected: string[] = []
  await page.route('**/*', async route => {
    const url = route.request().url()
    if (!url.startsWith(root)) {
      unexpected.push(url)
      return route.abort()
    }
    const path = new URL(url).pathname
    const file = path.slice('/waystone/'.length) + (path.endsWith('/') ? 'index.html' : '')
    await route.fulfill({ path: '../dist/pages/' + file })
  })

  await page.goto(root)
  const preview = page.getByRole('dialog')
  await page.getByRole('button', { name: 'Preview' }).click()
  await expect(preview).toContainText('Open Immich')
  await expect(preview.locator('output')).toHaveText('https://photos.example.com')
  await preview.getByText('Try another').click()
  const address = page.getByLabel('Example command')
  await expect(address).toBeFocused()
  await address.fill('git cats & dogs')
  await address.press('Enter')
  await expect(preview.locator('output')).toHaveText('https://github.com/search?q=cats%20%26%20dogs')
  await page.keyboard.press('Escape')

  await page.getByLabel('Window color').selectOption('Mako')
  await page.getByRole('navigation', { name: 'Main' }).getByText('Docs').click()
  await expect(page.locator('body')).toHaveAttribute('data-palette', 'Mako')
  await page.keyboard.press('/')
  await page.getByRole('searchbox').fill('Codex')
  await expect(page.locator('#matches a').first()).toContainText('Codex')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(root + 'docs/api/#codex')
  await expect(page.locator('#codex')).toBeInViewport()
  await page.setViewportSize({ width: 360, height: 740 })
  const blocks = page.locator('article pre')
  expect(await blocks.evaluateAll(items => items.every(el => el.scrollHeight <= el.clientHeight + 1))).toBe(true)
  await page.getByText('Guides', { exact: true }).click()
  await page.getByRole('navigation', { name: 'Documentation' }).getByText('Browser setup').click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Connect the address bar')
  await page.getByText('On this page', { exact: true }).filter({ visible: true }).click()
  await page.getByRole('navigation', { name: 'On this page' }).getByText('Firefox').click()
  await expect(page.locator('#firefox')).toBeInViewport()
  await expect(page.locator('.studio img')).toHaveJSProperty('naturalWidth', 500)
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  expect(unexpected).toEqual([])
})
