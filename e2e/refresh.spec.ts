import { expect, test, type Page } from '@playwright/test'
import { audit, checkReflow, contrast } from './accessibility'

const admin = { id: 'admin', username: 'Jane', admin: true, local: true, owner: true }
const member = { id: 'member', username: 'Alex', admin: false, local: true, owner: false }

async function directory(page: Page, revision?: string) {
  const state = { user: admin as typeof admin | null, provider: 'lab', empty: false, unavailable: false, revision, usageRevision: '' }
  await page.route('**/api/session', route => route.fulfill({
    json: { user: state.user, directoryRevision: state.revision, usageRevision: state.usageRevision },
  }))
  await page.route('**/api/providers', route => route.fulfill({ json: [
    { id: 'lab', key: state.provider, name: 'Lab', enabled: true, template: '', uses: 0 },
  ] }))
  await page.route('**/api/shortcuts?*', route => {
    if (state.empty) return route.fulfill({ json: [] })
    if (state.unavailable) return route.fulfill({ status: 503, json: { error: 'Directory offline' } })
    return route.fulfill({ json: [{
      id: 'photos', provider: state.provider, name: 'Photos', keyword: 'photos', url: 'https://photos.example.com',
      tags: [], aliases: [], category: '', personal: false, uses: 0,
    }] })
  })
  await page.goto('/#shortcuts')
  return state
}

function returnToTab(page: Page) {
  return page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
}

test('the dashboard loads only visible local logos and falls back when a file is missing', async ({ page, baseURL }) => {
  await directory(page, 'a')
  const photos = { provider: 'lab', name: 'Photos', keyword: 'photos', tags: [], aliases: [], category: '', personal: false, favorite: true, uses: 1 }
  await page.route('**/api/shortcuts?*', route => route.fulfill({ json: [
    { ...photos, id: 'a', url: 'https://immich.example.com', source: 'docker' },
    { ...photos, id: 'b', name: 'DNS', keyword: 'dns', url: 'https://pi-hole.example.com', source: 'kubernetes' },
  ] }))
  await page.route('**/assets/pi-hole-*.svg', route => route.abort())
  const requests = new Set<string>()
  page.on('request', request => requests.add(request.url()))
  await page.goto('/')
  await expect(page.locator('.tile [data-icon="immich"] img')).toHaveJSProperty('complete', true)
  await expect(page.locator('.tile .site-icon .lucide-globe')).toBeVisible()
  await expect(page.locator('.shortcut-row .source')).toHaveText(['Docker', 'Kubernetes'])
  await expect(page.getByRole('button', { name: 'Edit Photos' })).toHaveCount(0)
  expect([...requests].filter(url => !url.startsWith(baseURL + '/') || url.includes('/api/icons'))).toEqual([])
  expect([...requests].filter(url => /\/assets\/.*\.svg$/.test(url))).toHaveLength(2)
})

test('an unchanged tab rechecks the account without downloading the directory', async ({ page }) => {
  const state = await directory(page, 'a')
  await expect(page.getByRole('button', { name: 'Edit Photos' })).toBeVisible()
  const calls: string[] = []
  page.on('request', r => { if (r.url().includes('/api/')) calls.push(new URL(r.url()).pathname) })
  state.user = { ...admin, username: 'Updated' }
  await returnToTab(page)
  await expect(page.getByText('Updated', { exact: true })).toBeVisible()
  expect(calls).toEqual(['/api/session'])
  state.revision = 'b'
  state.provider = 'home'
  await returnToTab(page)
  await expect(page.getByText('home photos')).toBeVisible()
  state.user = member
  await returnToTab(page)
  await expect(page.getByText('Alex', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Edit Photos' })).toHaveCount(0)
})

test('a moved cursor restarts once, while new visit counts never interrupt a walk', async ({ page }) => {
  const state = await directory(page, 'initial')
  await expect(page.getByText('1 shortcut', { exact: true })).toBeVisible()
  const rows = Array.from({ length: 1200 }, (_, i) => ({
    id: String(i), provider: 'lab', keyword: 'item' + i, name: 'Item ' + i, url: 'https://example.org/',
    tags: [], aliases: [], category: '', personal: false, uses: 0,
  }))
  let starts = 0
  let renames = 1
  await page.route('**/api/shortcuts?*', route => {
    const after = new URL(route.request().url()).searchParams.get('after')
    state.usageRevision += 'v'
    if (!after) starts++
    if (after && renames > 0) {
      state.revision = 'rename-' + starts
      renames--
      return route.fulfill({ json: [] }) // A rename moved the cursor to the very end.
    }
    const start = after ? Number(after) + 1 : 0
    return route.fulfill({ json: rows.slice(start, start + 500) })
  })
  state.revision = 'new'
  await returnToTab(page)
  await expect(page.getByText('1200 shortcuts', { exact: true })).toBeVisible()
  expect(starts).toBe(2)
  state.revision = 'another-edit'
  renames = 2
  await returnToTab(page)
  await expect(page.getByRole('alert')).toContainText('Directory changed')
  await expect(page.getByText('1200 shortcuts', { exact: true })).toBeVisible()
  expect(starts).toBe(4)
})

test('changing accounts in another tab closes editors and drops administrator controls even during a directory outage', async ({ page }) => {
  const state = await directory(page)
  const edit = page.getByRole('button', { name: 'Edit Photos' })
  await edit.click()
  await expect(page.getByRole('dialog')).toBeVisible()
  state.user = member
  state.unavailable = true
  await returnToTab(page)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByText('Alex', { exact: true })).toBeVisible()
  await expect(page.getByText('Directory offline')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Authentication' })).toHaveCount(0)
  state.unavailable = false
  await returnToTab(page)
  await expect(page.getByRole('button', { name: 'Favorite Photos' })).toBeVisible()
  await expect(edit).toHaveCount(0)
})

test('a refresh keeps a draft for its author and discards it on sign-out', async ({ page }) => {
  const state = await directory(page)
  await page.getByRole('button', { name: 'Edit Photos' }).click()
  const name = page.getByRole('dialog').getByLabel('Name', { exact: true })
  await name.fill('Draft name')
  const refreshed = page.waitForResponse(response => response.url().includes('/api/shortcuts?'))
  await returnToTab(page)
  await refreshed
  await expect(name).toHaveValue('Draft name')
  state.user = null
  await returnToTab(page)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

for (const change of ['return to tab', 'page reload']) {
  test(`an account switch during ${change} cannot show the directory under the old name`, async ({ page }) => {
    const state = await directory(page)
    await page.getByRole('button', { name: 'Edit Photos' }).click()
    await page.route('**/api/shortcuts?*', route => {
      state.user = member
      return route.fallback()
    }, { times: 1 })
    if (change === 'page reload') await page.reload()
    else await returnToTab(page)
    await expect(page.getByText('Alex', { exact: true })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Favorite Photos' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Edit Photos' })).toHaveCount(0)
    await expect(page.getByRole('dialog')).toHaveCount(0)
  })
}

test('a provider rename clears the obsolete filter when the tab refreshes', async ({ page }) => {
  const state = await directory(page)
  const provider = page.getByLabel('Filter by provider')
  await provider.selectOption('lab')
  await expect(page.getByText('lab photos')).toBeVisible()
  state.provider = 'home'
  await returnToTab(page)
  await expect(provider).toHaveValue('')
  await expect(page.getByText('home photos')).toBeVisible()
})

test('keyboard navigation, reduced motion and reflow at phone and desktop widths', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await directory(page, 'same')
  const create = page.getByRole('button', { name: 'New shortcut' })
  const edit = page.getByRole('button', { name: 'Edit Photos' })
  const menu = page.getByRole('button', { name: 'Open navigation' })
  const dialog = page.getByRole('dialog')
  const key = (name: string) => page.keyboard.press(name)
  await expect(edit).toBeVisible()
  await audit(page, 'Desktop directory')
  await expect(create).toHaveCSS('transition-duration', '0s')
  await create.press('Enter')
  await expect(dialog.getByLabel('Keyword')).toBeFocused()
  await key('Tab')
  await expect(dialog.getByLabel('Name', { exact: true })).toBeFocused()
  await key('Enter')
  await expect(dialog.getByLabel('Keyword')).toBeFocused()
  await key('Escape')
  await expect(create).toBeFocused()
  // 1280 CSS pixels at 400% zoom reflows into a 320 CSS pixel viewport.
  await page.setViewportSize({ width: 320, height: 640 })
  await audit(page, 'Phone directory')
  await edit.press('Enter')
  await expect(dialog.getByLabel('Keyword')).toBeFocused()
  await checkReflow(page, 'Phone editor')
  const trigger = page.getByRole('button', { name: /Choose icon/ })
  await trigger.press('Space')
  const picker = page.getByRole('dialog', { name: 'Choose icon' })
  await expect(picker.getByRole('searchbox')).toBeFocused()
  await audit(page, 'Phone icon picker')
  await page.emulateMedia({ forcedColors: 'active' })
  await page.evaluate(() => { document.documentElement.style.fontSize = '28px' })
  await checkReflow(page, 'Phone picker at 200% text size and forced colors')
  await page.evaluate(() => { document.documentElement.style.fontSize = '' })
  await page.emulateMedia({ forcedColors: 'none' })
  await key('ArrowDown')
  await expect(picker.getByRole('option', { name: 'Photos', exact: true })).toBeFocused()
  await key('ArrowDown')
  await expect(picker.getByRole('option', { name: 'Actual Budget' })).toBeFocused()
  await key('ArrowUp')
  await key('ArrowUp')
  await expect(picker.getByRole('searchbox')).toBeFocused()
  await key('ArrowDown')
  await key('ArrowDown')
  await key('End')
  await expect(picker.getByRole('option', { name: 'Video' })).toBeFocused()
  await key('Home')
  await key('ArrowRight')
  await expect(picker.getByRole('option', { name: 'AdGuard Home' })).toBeFocused()
  await key('Escape')
  await expect(trigger).toBeFocused()
  await key('Escape')
  await expect(edit).toBeFocused()
  await menu.press('Enter')
  await expect(dialog.getByRole('button', { name: 'Close' })).toBeFocused()
  await audit(page, 'Phone navigation')
  await key('Escape')
  await expect(menu).toBeFocused()
  await key('Enter')
  await key('Tab')
  await expect(dialog.getByRole('link', { name: 'Dashboard' })).toBeFocused()
  await key('Enter')
  await expect(page.getByRole('main', { name: 'Dashboard' })).toBeFocused()
  await checkReflow(page, 'Phone dashboard')
})

test('desktop navigation stays in place as the directory scrolls', async ({ page }) => {
  await directory(page, 'same')
  const sidebar = page.getByRole('complementary')
  await page.setViewportSize({ width: 1920, height: 1080 })
  const left = await sidebar.evaluate(el => el.getBoundingClientRect().left)
  await sidebar.getByRole('link', { name: 'Providers' }).click()
  await page.getByRole('button', { name: /^All \(/ }).click()
  expect(await sidebar.evaluate(el => el.getBoundingClientRect().left)).toBe(left)
  await page.setViewportSize({ width: 1280, height: 630 })
  expect(await sidebar.evaluate(el => el.scrollHeight - el.clientHeight)).toBe(0)
  const top = await sidebar.evaluate(el => el.getBoundingClientRect().top)
  await sidebar.hover()
  await page.mouse.wheel(0, 320)
  await expect.poll(() => page.evaluate(() => scrollY)).toBeGreaterThan(0)
  await page.evaluate(() => scrollTo(0, document.documentElement.scrollHeight))
  expect(await sidebar.evaluate(el => el.getBoundingClientRect().top)).toBe(top)
  await expect(sidebar.getByRole('link', { name: 'Waystone' })).toBeInViewport()
  await expect(sidebar.getByRole('button', { name: 'Sign out' })).toBeInViewport()
})

test('navigation and provider categories fit at 200% text size', async ({ page }) => {
  const state = await directory(page, 'same')
  state.user = { ...admin, username: 'w'.repeat(32) }
  await page.goto('/#providers')
  for (const theme of ['materia', 'light', 'dark']) {
    await page.setViewportSize({ width: 540, height: 800 })
    await page.evaluate(value => localStorage.setItem('waystone.theme', value), theme)
    await page.reload()
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
    const categories = page.getByRole('group', { name: 'Template categories' })
    await expect(categories).toBeVisible()
    await page.evaluate(async () => {
      document.documentElement.style.fontSize = '28px'
      await document.fonts.ready
    })
    const clipped = await categories.getByRole('button').evaluateAll(buttons =>
      buttons.filter(b => b.scrollWidth > b.clientWidth).map(b => b.textContent))
    expect.soft(clipped, theme).toEqual([])
    await checkReflow(page, theme + ' provider templates')
    await page.setViewportSize({ width: 1280, height: 800 })
    const sidebar = page.getByRole('complementary')
    expect(await sidebar.evaluate(el => el.scrollWidth - el.clientWidth), theme).toBeLessThanOrEqual(1)
    await expect(sidebar.getByRole('button', { name: 'Sound effects' })).toBeInViewport()
    await checkReflow(page, theme + ' desktop navigation')
  }
})

test('contrast in every palette and both Modern themes', async ({ page }) => {
  await page.route('**/api/discovery', route => route.fulfill({ json: [] }))
  await directory(page, 'same')
  await page.getByRole('navigation').getByRole('link', { name: 'Settings' }).click()
  await audit(page, 'Settings')
  const palettes = page.getByRole('group', { name: 'Window color' }).getByRole('button')
  await expect(palettes.first()).toBeVisible()
  for (const button of await palettes.all()) {
    await button.click()
    await expect(button).toHaveAttribute('aria-pressed', 'true')
    await contrast(page, await button.innerText())
  }
  for (const theme of ['Modern light', 'Modern dark']) {
    await page.getByRole('button', { name: theme }).click()
    await contrast(page, theme)
    await audit(page, theme)
    await page.setViewportSize({ width: 320, height: 640 })
    await checkReflow(page, theme + ' phone')
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.evaluate(() => { document.documentElement.style.zoom = '2' })
    await checkReflow(page, theme + ' 200%')
    await page.evaluate(() => { document.documentElement.style.zoom = '' })
  }
})

test('browser setup after saving and when joining a directory', async ({ page }) => {
  const state = await directory(page, 'start')
  await page.route('**/api/shortcuts', route => {
    expect(route.request().postDataJSON()).toMatchObject({ provider: 'lab', keyword: 'photos', personal: false })
    state.empty = false
    state.revision += 'a'
    return route.fulfill({ json: { id: 'photos' } })
  })
  const tip = page.getByRole('region', { name: 'Address bar tip' })
  const setup = tip.getByRole('link', { name: 'Set up lab in your browser' })
  for (const theme of ['materia', 'light']) {
    for (const width of [320, 1280]) {
      state.user = admin
      state.empty = true
      await page.setViewportSize({ width, height: 800 })
      await page.evaluate(t => { localStorage.clear(); localStorage.setItem('waystone.theme', t) }, theme)
      await page.reload()
      await expect(page.getByText('0 shortcuts', { exact: true })).toBeVisible()
      await page.getByRole('button', { name: 'New shortcut' }).press('Enter')
      const dialog = page.getByRole('dialog')
      await dialog.getByLabel('Provider').selectOption('lab')
      await dialog.getByLabel('Keyword').fill('photos')
      await dialog.getByLabel('Name', { exact: true }).fill('Photos')
      await dialog.getByLabel('Destination URL').fill('https://photos.example.org/')
      await dialog.getByRole('button', { name: 'Create shortcut' }).press('Enter')
      await expect(setup).toHaveAttribute('href', '#browser/lab')
      await checkReflow(page, 'After save')
      await setup.press('Enter')
      await expect(page.getByRole('combobox', { name: 'Provider' })).toHaveValue('lab')
      await page.getByText('Troubleshoot a shortcut').press('Enter')
      await expect(page.getByLabel('Test URL', { exact: true })).toHaveValue(/\/s\/lab\?q=photos$/)
      await expect(page.getByText(/Only typing the command/)).toBeVisible()
      state.user = member
      await page.goto('/#dashboard')
      await expect(page.getByText('Alex', { exact: true })).toBeAttached()
      await expect(page.getByRole('button', { name: 'Edit Photos' })).toHaveCount(0)
      await expect(tip).toContainText('lab photos')
      await audit(page, theme + ' joining a directory at ' + width)
      await setup.press('Enter')
      await expect(page.getByRole('combobox', { name: 'Provider' })).toHaveValue('lab')
      await page.goto('/#dashboard')
      await tip.getByRole('button', { name: 'Dismiss' }).press('Space')
      await expect(tip).toHaveCount(0)
      await page.reload()
      await expect(page.getByRole('button', { name: 'Favorite Photos' })).toBeVisible()
      await expect(tip).toHaveCount(0)
      await page.goto('/#shortcuts')
    }
  }
})

test('a new provider invalidates an explicit preview but a visit does not', async ({ page }) => {
  const state = await directory(page, 'initial')
  let requests = 0
  await page.route('**/api/resolve?*', route => {
    requests++
    const { searchParams } = new URL(route.request().url())
    return route.fulfill({ json: { message: searchParams.get('provider') + '/' + searchParams.get('q') } })
  })
  await page.route('**/api/usage', route => route.fulfill({ json: { shortcuts: { photos: 1 }, providers: { lab: 1 } } }))
  await page.goto('/#dashboard')
  const command = page.getByRole('textbox', { name: 'Quick launch' })
  const launch = page.getByRole('button', { name: 'Launch', exact: true })
  const preview = page.getByRole('button', { name: 'Preview' })
  const status = page.locator('.hero').getByRole('status')
  await command.fill('home photos')
  await preview.press('Enter')
  await expect(status).toContainText('go/home photos')
  state.usageRevision = 'visit'
  await returnToTab(page)
  await expect(page.getByRole('heading', { name: 'Most used' })).toBeVisible()
  await expect(status).toContainText('go/home photos')
  state.revision = 'renamed'
  state.provider = 'home'
  state.unavailable = true
  await returnToTab(page)
  await expect(page.getByRole('alert')).toContainText('Directory offline')
  await expect(status).not.toContainText('This stays in Waystone')
  await expect(status).toContainText('The directory changed')
  await expect(preview).toBeDisabled()
  await expect(launch).toBeDisabled()
  await command.press('Enter')
  await expect(command).toHaveValue('home photos')
  state.unavailable = false
  await returnToTab(page)
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(status).toContainText('Preview again')
  await expect(preview).toBeEnabled()
  await expect(launch).toBeEnabled()
  expect(requests).toBe(1)
  await preview.press('Enter')
  await expect(status).toContainText('home/photos')

  // A saved edit also invalidates the preview if the first session check fails.
  await page.route('**/api/shortcuts/photos', route => route.fulfill({ json: { id: 'photos' } }))
  await page.route('**/api/session', route => route.fulfill({ status: 503, json: { error: 'Session offline' } }), { times: 1 })
  await page.getByRole('button', { name: 'Edit Photos' }).click()
  await page.getByLabel('Destination URL').fill('https://changed.example.org/')
  await page.getByRole('button', { name: 'Save changes' }).click()
  await expect(page.getByRole('alert')).toContainText('Session offline')
  await expect(status).toContainText('The directory changed')
})

test('visits refresh rankings and filters, while edits and account switches invalidate counts', async ({ page }) => {
  const state = await directory(page, 'first')
  let loads = 0
  await page.route('**/api/shortcuts?*', route => {
    loads++
    return route.fulfill({ json: ['alpha', 'beta'].map(id => ({
      id, provider: 'lab', keyword: id, name: id + state.revision, url: 'https://example.org/',
      aliases: [], tags: [], category: 'Lab', favorite: true, personal: false, uses: 0,
    })) })
  })
  let uses = 1
  await page.route('**/api/usage', route => {
    expect(route.request().headers()['x-waystone-account']).toBe('admin')
    if (uses === 3) state.revision = 'edited'
    if (uses === 4) state.user = member
    return route.fulfill({ json: { providers: { lab: uses }, shortcuts: { beta: uses } } })
  })
  await page.goto('/')
  await expect(page.locator('.shortcut-row').first()).toContainText('alphafirst')
  const initial = loads
  state.usageRevision = '1'
  await returnToTab(page)
  await expect(page.locator('.shortcut-row').first()).toContainText('betafirst')
  await page.goto('/#favorites')
  const filter = page.getByLabel('Filter by category')
  await filter.selectOption('Lab')
  await page.getByLabel('Search shortcuts').fill('beta')
  for (uses = 2; uses <= 4; uses++) {
    state.usageRevision = String(uses)
    await returnToTab(page)
    if (uses === 2) {
      await expect(page.locator('.shortcut-row')).toContainText('2 uses')
      await expect(filter).toHaveValue('Lab')
      expect(loads).toBe(initial)
    } else if (uses === 3) {
      await expect(page.locator('.shortcut-row')).toContainText('betaedited')
      expect(loads).toBe(initial + 1)
    } else {
      await expect(page.getByText('Alex', { exact: true })).toBeVisible()
      await expect(page.getByRole('button', { name: 'Edit betaedited' })).toHaveCount(0)
      await expect(page.getByText('4 uses')).toHaveCount(0)
    }
  }
})

test('categories show only when a shortcut has one', async ({ page }) => {
  await directory(page)
  await expect(page.locator('.shortcut-row')).toHaveCount(1)
  await expect(page.getByLabel('Filter by category')).toHaveCount(0)
  await expect(page.locator('.metadata')).toHaveCount(0)
  await checkReflow(page, 'without categories')
  await page.route('**/api/shortcuts?*', route => route.fulfill({ json: ['Media', ''].map((category, i) => ({
    id: String(i), provider: 'lab', name: 'Photos ' + i, keyword: 'photos' + i, url: 'https://photos.example.com',
    tags: [], aliases: [], category, personal: false, uses: 0,
  })) }))
  await page.reload()
  await page.getByLabel('Filter by category').selectOption('Media')
  await expect(page.locator('.metadata')).toHaveText('Media')
})
