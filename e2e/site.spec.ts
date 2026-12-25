import { expect, test, type Page } from '@playwright/test'
import { audit, checkReflow } from './accessibility'

const root = 'https://example.org/waystone/'

async function serveSite(page: Page) {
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

  return unexpected
}

test('preview commands and search the public docs under a project path', async ({ page }) => {
  const unexpected = await serveSite(page)
  await page.goto(root)
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Your apps,')
  const search = page.getByRole('searchbox', { name: 'Search docs' })
  const results = page.getByRole('navigation', { name: 'Search results' })
  await expect(search).toBeInViewport()
  const address = page.getByLabel('Example command')
  const destination = page.locator('#destination')
  await expect(destination).toHaveText('https://photos.example.com')
  await expect(page.getByRole('button', { name: 'Preview' })).toHaveCount(0)
  await page.getByRole('button', { name: 'go nas' }).click()
  await expect(address).toHaveValue('go nas')
  await expect(destination).toHaveText('https://nas.example.com')
  await page.getByRole('button', { name: 'go repo bochlab waystone' }).press('Enter')
  await expect(destination).toHaveText('https://github.com/bochlab/waystone')
  await address.fill('GO pics')
  await expect(destination).toHaveText('https://photos.example.com')
  await address.fill('git cats & dogs')
  await expect(destination).toHaveText('https://github.com/search?q=cats%20%26%20dogs')
  await address.press('Enter')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page).toHaveURL(root)
  await address.fill('go unknown')
  await expect(destination).not.toContainText('https://')

  await page.getByRole('link', { name: 'Features' }).click()
  const features = page.locator('#features')
  await expect(features.getByRole('heading', { name: 'Single sign-on' })).toBeInViewport()
  await expect(search).toBeInViewport()
  await page.getByRole('link', { name: 'Features' }).focus()
  await page.keyboard.press('Control+k')
  await expect(search).toBeFocused()
  const first = results.getByRole('link').first()
  await search.fill('docker')
  await expect(first).toHaveAttribute('href', './docs/#docker')
  await search.fill('kubernets')
  await expect(first).toHaveAttribute('href', './docs/kubernetes/')
  await search.press('ArrowDown')
  await expect(first).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(results).toBeHidden()
  await expect(page.getByRole('link', { name: 'Features' })).toBeFocused()
  await expect(features.getByRole('link', { name: 'Kubernetes route' })).toHaveAttribute('href', 'docs/discovery/#kubernetes')
  await page.getByRole('link', { name: 'Install', exact: true }).click()
  const install = page.locator('#install')
  const version = (await install.locator('#docker').innerText()).match(/ghcr\.io\/bochlab\/waystone:(\d+\.\d+\.\d+)$/)![1]
  await expect(install.locator('#docker')).toBeInViewport()
  await expect(install.getByRole('heading', { name: 'Proxmox VE' })).toBeInViewport()
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: root })
  const helper = `bash -c "$(curl -fsSL https://raw.githubusercontent.com/Bochlab/waystone/v${version}/deploy/proxmox.sh)"`
  await expect(install.locator('#install-proxmox code')).toHaveText(helper)
  await install.getByRole('button', { name: 'Copy Docker command' }).click()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(await install.locator('#docker').textContent())
  const copy = install.getByRole('button', { name: 'Copy Proxmox command' })
  await copy.click()
  await expect(copy).toHaveText('Copied')
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(helper)
  // The label must stay on one line beside a long command.
  for (const width of [768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    for (const button of await install.locator('[data-copy]').all()) {
      await expect(button).toHaveText('Copy')
      expect(await button.evaluate(el => {
        const label = document.createRange()
        label.selectNodeContents(el)
        return label.getClientRects().length
      }), `Copy label at ${width}px`).toBe(1)
    }
  }
  await page.setViewportSize({ width: 1280, height: 720 })
  await install.getByRole('link', { name: 'read about the helper' }).click()
  await expect(page).toHaveURL(root + 'docs/proxmox/#quick-install')
  await expect(page.locator('pre code').first()).toHaveText(helper)
  await expect(page.locator('pre .hljs-attr').first()).toHaveText('-c')
  await page.goBack()

  await page.getByLabel('Window color').selectOption('Mako')
  await expect(page.locator('[data-palette="Mako"]')).toHaveId('demo')
  await page.getByRole('navigation', { name: 'Main' }).getByText('Docs').click()
  await expect(page.locator('#palette, [data-palette]')).toHaveCount(0)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.keyboard.press('/')
  await page.getByRole('searchbox').fill('Codex')
  await expect(page.locator('#matches a').first()).toContainText('Codex')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(root + 'docs/api/#codex')
  await expect(page.locator('#codex')).toBeInViewport()
  await page.evaluate(() => document.fonts.ready)
  expect(await page.evaluate(() => document.querySelector('#codex')!.getBoundingClientRect().top >=
    document.querySelector('.masthead')!.getBoundingClientRect().bottom)).toBe(true)
  await expect(page.locator('#codex + p + .code .hljs-section').first()).toContainText('mcp_servers')
  await page.setViewportSize({ width: 360, height: 740 })
  await expect(search).toBeInViewport()
  await search.fill('dokcer compose')
  await expect(first).toContainText('Docker Compose')
  await search.press('Escape')
  await expect(results).toBeHidden()
  const config = page.locator('#codex + p + .code')
  await page.evaluate(() => {
    navigator.clipboard.writeText = async () => { throw new DOMException('Blocked', 'NotAllowedError') }
  })
  await config.getByRole('button', { name: 'Copy' }).click()
  await expect(config.getByRole('button')).toHaveText('Copied')
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(await config.locator('code').textContent())
  await page.evaluate(() => { document.execCommand = () => { throw new Error('Blocked') } })
  await config.getByRole('button').click()
  await expect(config.getByRole('button')).toHaveText('Copy manually')
  expect(await page.evaluate(() => window.getSelection()?.toString())).toBe(await config.locator('code').textContent())
  const blocks = page.locator('article pre')
  expect(await blocks.evaluateAll(items => items.every(el => el.scrollHeight <= el.clientHeight + 1))).toBe(true)
  await page.getByText('Guides', { exact: true }).click()
  const guides = page.getByRole('navigation', { name: 'Documentation' })
  await guides.getByText('Browser setup').click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Connect your browser')
  await page.getByText('On this page', { exact: true }).filter({ visible: true }).click()
  await page.getByRole('navigation', { name: 'On this page' }).getByText('Firefox').click()
  await expect(page.locator('#firefox')).toBeInViewport()
  const shots = page.locator('article .browser-shot img')
  await expect(shots).toHaveCount(6)
  for (const shot of await shots.all()) {
    await shot.scrollIntoViewIfNeeded()
    await expect(shot).toHaveJSProperty('naturalWidth', Number(await shot.getAttribute('width')))
    await expect(shot).toHaveJSProperty('naturalHeight', Number(await shot.getAttribute('height')))
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await expect(page.locator('.studio img')).toHaveJSProperty('naturalWidth', 500)
  await page.goto(root + 'docs/sso/')
  await expect(page.getByRole('heading', { name: 'Keycloak' })).toBeVisible()
  await page.getByRole('link', { name: 'Authentik guide' }).click()
  await expect(page.locator('#use-a-helm-blueprint')).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  expect(unexpected).toEqual([])
})

test('old section addresses lead to the new place', async ({ page }) => {
  const unexpected = await serveSite(page)
  for (const [from, to] of [
    ['docs/backup/#sqlite', 'docs/backup/#back-up'],
    ['docs/backup/#recover-the-local-owner', 'docs/accounts/#forgot-your-password'],
    ['docs/sso/#accounts-and-sessions', 'docs/accounts/#how-long-you-stay-signed-in'],
    ['docs/api/#endpoints', 'api/'],
  ]) {
    await page.goto(root + from)
    await expect(page).toHaveURL(root + to)
    if (to.includes('#')) await expect(page.locator('#' + to.split('#')[1])).toBeInViewport()
  }
  expect(unexpected).toEqual([])
})

test('the search finds what people look for', async ({ page }) => {
  await serveSite(page)
  await page.goto(root)
  const first = page.getByRole('navigation', { name: 'Search results' }).getByRole('link').first()
  for (const [words, target] of [
    ['backup', './docs/backup/'],
    ['restore', './docs/backup/#restore'],
    ['forgot password', './docs/accounts/#forgot-your-password'],
    ['upgrade', './docs/deployment/#upgrade'],
  ]) {
    await page.getByRole('searchbox').fill(words)
    await expect(first, words).toHaveAttribute('href', target)
  }
})

test('guide groups scroll independently and remember their open state', async ({ page }) => {
  const unexpected = await serveSite(page)
  await page.setViewportSize({ width: 1366, height: 500 })
  await page.goto(root + 'docs/')
  const guides = page.getByRole('navigation', { name: 'Documentation' })
  const open = guides.locator('details[open]')
  await expect(open).toHaveCount(4)
  await expect(guides.locator('summary > svg:first-child')).toHaveCount(4)
  await guides.getByText('License and credits').scrollIntoViewIfNeeded()
  expect(await page.locator('#chapters').evaluate(el => el.scrollTop)).toBeGreaterThan(0)
  expect(await page.evaluate(() => scrollY)).toBe(0)
  await guides.getByText('Installation', { exact: true }).click()
  await guides.getByText('Browser setup').click()
  await expect(open).toHaveCount(3)
  await expect(guides.getByText('Install and upgrade')).toBeHidden()
  await guides.getByText('Getting started').click()
  await page.reload()
  await expect(open).toHaveCount(2)
  await guides.getByText('Getting started').click()
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByText('Guides', { exact: true }).click()
  await expect(open).toHaveCount(3)
  await guides.getByText('Installation', { exact: true }).press('Enter')
  await expect(open).toHaveCount(4)
  await page.setViewportSize({ width: 1366, height: 920 })
  await page.reload()
  await expect(open).toHaveCount(4)
  expect(unexpected).toEqual([])
})

test('browse REST and MCP examples without contacting an instance', async ({ page }) => {
  const unexpected = await serveSite(page)
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: root })
  await page.setViewportSize({ width: 1366, height: 650 })
  await page.goto(root + 'docs/')
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'API' }).click()
  await expect(page).toHaveURL(root + 'api/')
  await audit(page, 'REST reference')
  await expect(page.getByLabel('Window color')).toHaveCount(0)
  const endpoints = page.getByRole('navigation', { name: 'Endpoints' })
  await expect(endpoints.locator('summary')).toHaveCount(0)
  await expect(endpoints.getByRole('link')).toHaveCount(23)
  await expect(endpoints.locator('a > .method')).toHaveCount(23)
  const title = page.getByRole('heading', { level: 1 })
  await expect(title).toHaveText('List shortcuts')
  await endpoints.getByText('Check readiness').scrollIntoViewIfNeeded()
  const diagnostics = endpoints.getByText('Get diagnostics')
  const linkTop = () => diagnostics.evaluate(el => el.getBoundingClientRect().top)
  const top = await linkTop()
  await diagnostics.click()
  await expect(title).toHaveText('Get diagnostics')
  expect(Math.abs(await linkTop() - top)).toBeLessThan(2)
  await endpoints.getByText('Check readiness').click()
  await expect(title).toHaveText('Check readiness')
  const current = endpoints.locator('[aria-current]')
  await expect(current).toBeInViewport({ ratio: 1 })
  await page.evaluate(() => { document.documentElement.style.fontSize = '200%' })
  await expect(current).toBeInViewport({ ratio: 1 })
  await page.getByRole('link', { name: /Resolve shortcut/ }).click()
  await expect(page).toHaveURL(root + 'api/resolve-shortcut/')
  await expect(page.locator('article')).toContainText('/api/resolve')
  await page.getByRole('button', { name: 'Copy request' }).click()
  const curl = await page.evaluate(() => navigator.clipboard.readText())
  expect(curl).toContain('$WAYSTONE_URL/api/resolve')
  expect(curl).toContain('Bearer $WAYSTONE_TOKEN')
  await page.getByRole('link', { name: 'MCP tools' }).click()
  await expect(page).toHaveURL(root + 'api/mcp/')
  const search = page.getByRole('searchbox')
  await search.fill('GET /api/shortcuts')
  await expect(page.locator('#matches a').first()).toContainText('GET /api/shortcuts')
  await search.fill('resolve_shortcut')
  await expect(page.locator('#matches a').first()).toContainText('resolve_shortcut')
  await search.press('Enter')
  await expect(page).toHaveURL(root + 'api/mcp/resolve-shortcut/')
  await expect(title).toHaveText('Resolve shortcut')
  const example = page.locator('.samples code')
  const request = JSON.parse(await example.first().innerText())
  expect(request.method).toBe('tools/call')
  expect(request.params.name).toBe('resolve_shortcut')
  expect(JSON.parse(await example.last().innerText()).url).toContain('photos.example.com')
  await page.setViewportSize({ width: 320, height: 640 })
  await page.getByText('Tools', { exact: true }).click()
  const tools = page.getByRole('navigation', { name: 'Tools' })
  await expect(tools.locator('summary')).toHaveCount(0)
  await expect(tools.getByRole('link')).toHaveCount(9)
  await expect(tools.locator('a > .method.MCP')).toHaveText(Array(9).fill('MCP'))
  await page.getByRole('link', { name: 'Create shortcut' }).click()
  await expect(title).toHaveText('Create shortcut')
  await page.getByRole('link', { name: 'Jump to examples' }).click()
  await expect(page.locator('.samples')).toBeInViewport()
  await expect(search).toBeInViewport()
  await checkReflow(page, 'Mobile MCP reference')
  await page.evaluate(() => { document.documentElement.style.fontSize = '200%' })
  await checkReflow(page, 'Mobile MCP reference with large text')

  // The first query can be submitted before the search index is available.
  const { promise, resolve } = Promise.withResolvers<void>()
  await page.route('**/search.json', async route => {
    await promise
    await route.fallback()
  })
  await search.fill('docker')
  await search.press('Enter')
  resolve()
  await expect(page).toHaveURL(root + 'docs/#docker')
  expect(unexpected).toEqual([])
})
