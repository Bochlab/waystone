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
    await expect(page.getByText('Sign in to open go pics ' + terms + '.')).toBeVisible()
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
    const launch = page.getByRole('textbox', { name: 'Quick launch' })
    const preview = async (q: string) => {
      await launch.fill(q)
      await page.getByRole('button', { name: 'Preview', exact: true }).press('Enter')
      return page.locator('.hero').getByRole('status')
    }
    const outgoing: string[] = []
    page.on('request', request => {
      if (request.url().startsWith(destination) || request.url().startsWith('https://search.example.org')) outgoing.push(request.url())
    })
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
      await page.goto('/')
      const result = await preview('go pics ' + terms)
      await expect(result).toHaveText('Photos · Shared · go photos via alias pics\n' + expected)
      // Exercise native form submission in every engine, and the remaining messages once.
      if (browserName === 'chromium' && theme === 'materia') {
        await expect(await preview('pics')).toContainText('Enter a search term')
        await expect(await preview('potos')).toContainText('stays in Waystone')
        await expect(await preview('find photo album')).toContainText('full query goes to search.example.org')
        await expect(result).toContainText('https://search.example.org/?q=photo%20album')
      }
      expect(outgoing).toHaveLength(0)
      await launch.fill('go potos ' + terms)
      await expect(result).toBeEmpty()
      await launch.press('Enter')
      const suggested = page.getByRole('link', { name: /Photos go photos/ })
      await expect(suggested).toHaveAttribute('href', '/s/go?' + new URLSearchParams({ q: 'photos ' + terms }))
      const loaded = page.waitForResponse(expected)
      await suggested.press('Enter')
      const redirect = (await loaded).request().redirectedFrom()!
      expect(redirect.redirectedFrom()).toBe(null)
      const hop = (await redirect.response())!
      expect(hop.status()).toBe(302)
      expect(hop.headers()['cache-control']).toBe('no-store')
      await expect(page).toHaveURL(expected)
      outgoing.length = 0
    }
    const shortcuts = async (query: string) => (await api.get('/api/shortcuts?q=' + query)).json()
    await expect.poll(() => shortcuts('photos')).toMatchObject([{ uses: 3 }])

    expect((await api.post('/api/providers', { data: { name: 'Lab', key: 'lab', enabled: true } })).ok()).toBe(true)
    const member = { username: 'reader', password: randomUUID() }
    expect((await api.post('/api/users', { data: member })).ok()).toBe(true)
    await api.post('/api/logout', { data: {} })
    expect((await api.post('/api/login', { data: member })).ok()).toBe(true)
    await page.goto('/')
    const tip = page.getByRole('region', { name: 'Address bar tip' })
    await expect(tip).toContainText('go photos sample')
    const miss = '/s/lab?q=Backup+other+words'
    const add = page.getByRole('link', { name: 'Add “backup” as a new shortcut' })
    const editor = page.getByRole('dialog', { name: 'New shortcut' })
    await page.goto(miss)
    await expect(add).toBeVisible()
    await add.press('Enter')
    await expect(page).toHaveURL(/\/#shortcuts$/)
    await expect(editor.getByLabel('Provider')).toHaveValue('lab')
    await expect(editor.getByLabel('Keyword')).toHaveValue('backup')
    await expect(editor.getByLabel('Destination URL')).toHaveValue('')
    await expect(editor.getByRole('checkbox', { name: 'Personal' })).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(page.getByRole('button', { name: 'New shortcut' })).toBeFocused()
    await expect(page.getByText('1 shortcut', { exact: true })).toBeVisible()
    await page.goto(miss)
    await add.click()
    await editor.getByLabel('Name', { exact: true }).fill('Backups')
    await editor.getByLabel('Destination URL').fill(destination + 'snapshots')
    await editor.getByRole('button', { name: 'Create shortcut' }).click()
    await expect(page.getByRole('button', { name: 'Edit Backups' })).toBeVisible()
    await expect(tip.getByRole('link')).toHaveAttribute('href', '#browser/lab')
    await expect(tip).toContainText('lab backup')
    expect(await shortcuts('backup')).toMatchObject([{ provider: 'lab', keyword: 'backup', personal: true, uses: 0 }])
    await page.goto('/')
    await expect(await preview('lab backup')).toContainText('Personal')
    expect(await shortcuts('backup')).toMatchObject([{ uses: 0 }])
    const personal = page.getByRole('link', { name: /Backups lab backup/ })
    await page.goto('/s/lab?q=backp')
    await personal.click()
    await expect(page).toHaveURL(destination + 'snapshots')
    await expect.poll(() => shortcuts('backup')).toMatchObject([{ uses: 1 }])

    expect((await api.post('/api/shortcuts', { data: {
      name: 'Repository', keyword: 'repo', aliases: ['code'], url: destination + '{1}/{2}', personal: true,
    } })).ok()).toBe(true)
    const repo = page.getByRole('button', { name: /Repository go (repo|code)/ })
    const args = page.getByRole('textbox', { name: 'Arguments' })
    const commands = browserName === 'chromium' ? ['repo', 'reop', 'repo!', 'code', 'cod'] : ['code']
    for (const word of commands) {
      await page.goto('/s/go?q=' + word + '+bochlab')
      await repo.press('Enter')
      await expect(args).toHaveValue('bochlab')
      await args.press('Escape')
      await expect(repo).toBeFocused()
    }
    await expect(repo).toContainText('go code')
    await repo.press('Enter')
    await expect(args).toBeFocused()
    expect(await shortcuts('repo')).toMatchObject([{ uses: 0 }])
    await page.keyboard.insertText(' café/#1')
    const returnToTab = () => page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
    if (browserName === 'chromium') {
      const [other] = await shortcuts('backup')
      expect((await api.put('/api/shortcuts/' + other.id + '/favorite', { data: { favorite: true } })).ok()).toBe(true)
      const refreshed = page.waitForResponse('**/api/resolve?*')
      await returnToTab()
      await refreshed
      await expect(args).toHaveValue('bochlab café/#1')
      await expect(args).toBeFocused()
    }
    await args.press('Enter')
    await expect(page).toHaveURL(destination + 'bochlab/caf%C3%A9%2F%231')
    await expect.poll(() => shortcuts('repo')).toMatchObject([{ uses: 1 }])

    // Another tab switches accounts, then saves the missing keyword.
    await page.goto('/s/lab?q=backp')
    await expect(personal).toBeVisible()
    await api.post('/api/logout', { data: {} })
    expect((await api.post('/api/login', { data: { username: 'owner', password } })).ok()).toBe(true)
    await returnToTab()
    await expect(personal).toHaveCount(0)
    const create = page.getByRole('link', { name: 'Add “backp” as a new shortcut' })
    await expect(create).toBeVisible()
    const retry = page.getByLabel('Keyword or search terms')
    await retry.fill('another search')
    expect((await api.post('/api/shortcuts', { data: {
      provider: 'lab', name: 'Snapshots', keyword: 'backp', url: destination + 'daily',
    } })).ok()).toBe(true)
    await returnToTab()
    await expect(page.getByRole('link', { name: 'Open shortcut' })).toBeVisible()
    await expect(create).toHaveCount(0)
    await expect(retry).toHaveValue('another search')
    expect(privateHeaders).toBe(false)
  } finally {
    target.close()
  }
})
