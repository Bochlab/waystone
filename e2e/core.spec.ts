import { test, expect } from '@playwright/test'
import { createServer } from 'node:http'
import { randomUUID } from 'node:crypto'
import { once } from 'node:events'

test('sign-in returns to the alias, preserves arguments and keeps misses local', async ({ page, browserName }) => {
  const phone = browserName !== 'firefox'
  if (phone) await page.setViewportSize({ width: 375, height: 740 })
  let privateHeaders = false
  const target = createServer(({ headers, url }, response) => {
    if (url?.startsWith('/?term=')) privateHeaders ||= Boolean(headers.cookie || headers.referer)
    response.end('Destination')
  })
  target.listen(0, '127.0.0.1')
  await once(target, 'listening')
  try {
    const address = target.address()
    if (!address || typeof address === 'string') throw new Error('Missing destination port')
    // Cookies follow a host across ports. Use a different host for the destination.
    const destination = 'http://localhost:' + address.port + '/?term='
    const password = randomUUID()
    const api = page.request
    expect((await api.post('/api/setup', { data: { username: 'owner', password } })).status()).toBe(204)
    expect((await api.post('/api/shortcuts', { data: {
      name: 'Photos', keyword: 'photos', aliases: ['pics'], url: destination + '{q}',
    } })).ok()).toBe(true)
    expect((await api.post('/api/logout', { data: {} })).status()).toBe(204)

    const terms = 'café & 猫 #1 + ?/'
    const path = '/s/go?' + new URLSearchParams({ q: 'pics ' + terms })
    const expected = destination + encodeURIComponent(terms)
    await page.goto(path)
    await page.getByLabel('Username').fill('owner')
    await page.getByLabel('Password').fill(password)
    const hit = page.waitForResponse(r => r.url().includes('/s/go?') && r.status() === 302)
    await page.getByRole('button', { name: 'Sign in' }).click()
    expect((await hit).headers().location).toBe(expected)
    await expect(page).toHaveURL(expected)
    await expect(page.getByText('Destination')).toBeVisible()

    // Older browsers only support the URL constructor.
    await page.addInitScript(() => { Object.defineProperty(URL, 'parse', { value: undefined }) })
    expect((await api.post('/api/providers', { data: {
      name: 'Search', key: 'find', template: 'https://search.example.org/?q={q}', enabled: true,
    } })).ok()).toBe(true)
    for (const [theme, choice] of [['materia', 'Server'], ['light', 'Cloud']]) {
      await page.goto('/#providers')
      await page.evaluate(value => localStorage.setItem('waystone.theme', value), theme)
      await page.reload()
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      await expect(page.getByText('Unmatched searches go to search.example.org')).toBeVisible()
      await page.getByRole('button', { name: 'Edit Waystone' }).click()
      const dialog = page.getByRole('dialog')
      const icon = page.getByRole('button', { name: /Choose icon/ })
      await icon.click()
      const search = page.getByRole('searchbox', { name: 'Search icons' })
      await search.fill('pve')
      await search.press('Escape')
      await expect(icon).toBeFocused()
      for (const [query, name] of [['pve', 'Proxmox VE'], [choice, choice]]) {
        await icon.press('Enter')
        await search.fill(query)
        await search.press('Enter')
        await expect(icon).toBeFocused()
        await expect(icon).toHaveAccessibleName('Choose icon, ' + name)
      }
      const template = dialog.getByLabel('Search URL')
      await template.fill('https://')
      await expect(dialog.getByRole('status')).toContainText('Enter an HTTP or HTTPS search URL')
      await template.fill('https://search.example.org/?term={q}')
      await expect(dialog.getByRole('status')).toContainText('search.example.org')
      await expect(dialog.getByRole('status')).toContainText('typos and unavailable')
      expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
      await page.keyboard.press('Escape')
      await page.goto('/s/go?q=phots')
      await expect(page.getByText(/Photos/).first()).toBeVisible()
      const response = await page.goto(path)
      const redirect = response!.request().redirectedFrom()!
      expect(redirect.redirectedFrom()).toBe(null)
      const hop = (await redirect.response())!
      expect(hop.status()).toBe(302)
      expect(hop.headers()['cache-control']).toBe('no-store')
      expect(response!.url()).toBe(expected)
    }
    expect(privateHeaders).toBe(false)
  } finally {
    target.close()
  }
})
