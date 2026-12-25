// Registers `go` in a fresh profile of each installed desktop browser, restarts the browser
// and types into its real address bar. Playwright's own browsers have no search settings.
// scripts/test-address-bar.sh runs this on a virtual display, so it never touches your desktop.
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { createServer, request as httpRequest } from 'node:http'
import { connect } from 'node:net'
import { tmpdir } from 'node:os'
import { delimiter, join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'
import { chromium } from '@playwright/test'

const browsers = {
  chrome: { commands: ['google-chrome-stable', 'google-chrome'], settings: 'chrome://settings/searchEngines' },
  edge: { commands: ['microsoft-edge-stable', 'microsoft-edge'], settings: 'edge://settings/privacy/services/search/searchEngines' },
  brave: { commands: ['brave-browser'], settings: 'brave://settings/searchEngines' },
  firefox: { commands: ['firefox'] },
}
const wanted = process.argv.slice(2).length ? process.argv.slice(2) : Object.keys(browsers)
const work = mkdtempSync(join(tmpdir(), 'waystone-address-bar-'))
const credentials = { username: 'owner', password: 'test-only-passphrase' }
const children = new Set()
process.on('exit', () => {
  for (const child of children) try { process.kill(-child.pid, 'SIGKILL') } catch { /* already gone */ }
  rmSync(work, { recursive: true, force: true, maxRetries: 5 })
})

function start(command, args, options = {}) {
  const child = spawn(command, args, { detached: true, stdio: 'ignore', ...options })
  children.add(child)
  child.exited = once(child, 'exit').then(() => children.delete(child))
  return child
}

async function stop(child) {
  try { process.kill(-child.pid, 'SIGTERM') } catch { return }
  await Promise.race([child.exited, sleep(10_000, undefined, { ref: false })])
}

async function until(check, what, timeout = 20_000) {
  const end = Date.now() + timeout
  for (;;) {
    const value = await check()
    if (value) return value
    if (Date.now() > end) throw new Error('Timed out waiting for ' + what)
    await sleep(100)
  }
}

async function listen(handler) {
  const server = createServer(handler)
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  return { server, port: server.address().port }
}

// The destination and a proxy in front of Waystone record what the browser really requested.
const visits = []
const lookups = []
const destination = await listen((request, response) => {
  if (!request.url.startsWith('/favicon')) visits.push(request.url)
  response.setHeader('Content-Type', 'text/html')
  response.end('<title>Destination</title>Destination')
})
const free = await listen(() => {})
free.server.close()
const proxy = await listen((request, response) => {
  const upstream = httpRequest({ port: free.port, host: '127.0.0.1', path: request.url, method: request.method, headers: request.headers }, answer => {
    if (request.url.startsWith('/s/')) lookups.push({ url: request.url, status: answer.statusCode, cache: answer.headers['cache-control'] })
    response.writeHead(answer.statusCode, answer.headers)
    answer.pipe(response)
  })
  upstream.on('error', () => response.writeHead(502).end())
  request.pipe(upstream)
})
const origin = 'http://127.0.0.1:' + proxy.port
const target = 'http://127.0.0.1:' + destination.port

const waystone = start('../waystone', [], { cwd: import.meta.dirname,
  env: { PATH: process.env.PATH, WAYSTONE_ADDR: '127.0.0.1:' + free.port, WAYSTONE_DATA: join(work, 'data') } })
await until(() => fetch(origin + '/readyz').then(r => r.ok, () => false), 'Waystone')

let cookie
async function api(path, method, body) {
  const response = await fetch(origin + '/api/' + path, { method, body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json', ...(cookie && { Cookie: cookie }) } })
  if (!response.ok) throw new Error(`${method} ${path}: ${response.status} ${await response.text()}`)
  cookie ??= response.headers.getSetCookie()[0]?.split(';')[0]
  return response.status === 204 ? undefined : response.json()
}
await api('setup', 'POST', credentials)
const save = (keyword, path, personal = false) =>
  api('shortcuts', 'POST', { provider: 'go', keyword, name: keyword, url: target + path, personal })
await save('photos', '/shared')
await save('notes', '/shared-notes')
await save('notes', '/personal-notes', true)
await save('find', '/find?q={q}')
const editable = await save('wiki', '/old')

const signIn = async credentials => (await fetch('/api/login', {
  method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(credentials),
})).status

async function registerChromium(executablePath, profile, settings) {
  const context = await chromium.launchPersistentContext(profile, { executablePath, headless: false, chromiumSandbox: false,
    args: ['--password-store=basic'] })
  const page = context.pages()[0] ?? await context.newPage()
  page.setDefaultTimeout(10_000)
  try {
    await page.goto(settings)
    await page.locator('#addSearchEngine').or(page.getByRole('button', { name: /^Add search engine/ })).first().click()
    // The dialog holds the last three text fields on the page: name, shortcut and URL.
    const fields = page.getByRole('textbox')
    await until(async () => await fields.count() >= 3, 'the search engine dialog')
    const first = await fields.count() - 3
    for (const [i, value] of ['Waystone', 'go', origin + '/s/go?q=%s'].entries()) await fields.nth(first + i).fill(value)
    await page.locator('#actionButton:visible, #dialog-confirm:visible').click()
    await page.getByText('Waystone', { exact: true }).first().waitFor()
    await page.goto(origin)
    if (await page.evaluate(signIn, credentials) !== 204) throw new Error('Could not sign in')
  } finally { await context.close() }
}

// Firefox: Marionette is its built-in remote control. The chrome context can open the settings dialog.
async function registerFirefox(command, profile) {
  mkdirSync(profile)
  // Skip the welcome window that covers the address bar on a first start.
  writeFileSync(join(profile, 'user.js'), 'user_pref("browser.preonboarding.enabled", false);\nuser_pref("datareporting.policy.dataSubmissionPolicyBypassNotification", true);\n')
  const child = start(command, ['--profile', profile, '--no-remote', '--marionette'],
    { env: { ...process.env, MOZ_REMOTE_ALLOW_SYSTEM_ACCESS: '1' } })
  const socket = await until(() => new Promise(resolve => {
    const s = connect(2828, '127.0.0.1', () => resolve(s))
    s.on('error', () => resolve(undefined))
  }), 'Firefox')
  let buffer = Buffer.alloc(0)
  const messages = []
  socket.on('data', data => {
    buffer = Buffer.concat([buffer, data])
    for (;;) {
      const colon = buffer.indexOf(':')
      const size = Number(buffer.subarray(0, colon))
      if (colon < 0 || buffer.length < colon + 1 + size) return
      messages.push(JSON.parse(buffer.subarray(colon + 1, colon + 1 + size)))
      buffer = buffer.subarray(colon + 1 + size)
    }
  })
  let id = 0
  const send = async (name, parameters = {}) => {
    const text = JSON.stringify([0, ++id, name, parameters])
    socket.write(Buffer.byteLength(text) + ':' + text)
    const [, , error, result] = await until(() => messages.find(m => Array.isArray(m) && m[1] === id), name)
    if (error) throw new Error(name + ': ' + error.message)
    return result?.value
  }
  const script = (fn, ...args) => send('WebDriver:ExecuteScript', { script: `return (${fn})(...arguments)`, args })
  await send('WebDriver:NewSession')
  await send('Marionette:SetContext', { value: 'chrome' })
  await script(async url => {
    const window = Services.wm.getMostRecentWindow('navigator:browser')
    const dialog = window.openDialog('chrome://browser/content/search/addEngine.xhtml', '', 'chrome,dialog=no', { mode: 'NEW', title: true })
    await new Promise(resolve => dialog.addEventListener('load', () => dialog.setTimeout(resolve, 500), { once: true }))
    const { document } = dialog
    for (const [id, value] of [['engineName', 'Waystone'], ['engineUrl', url], ['engineAlias', 'go']]) {
      const field = document.getElementById(id)
      field.focus()
      field.value = value
      field.dispatchEvent(new dialog.Event('input', { bubbles: true }))
    }
    await new Promise(resolve => dialog.setTimeout(resolve, 300))
    document.querySelector('dialog').getButton('accept').click()
    for (let i = 0; !dialog.closed; i++) {
      if (i === 50) throw new Error('Firefox did not accept the search engine')
      await new Promise(resolve => window.setTimeout(resolve, 100))
    }
  }, origin + '/s/go?q=%s')
  await send('Marionette:SetContext', { value: 'content' })
  await send('WebDriver:Navigate', { url: origin })
  if (await script(signIn, credentials) !== 204) throw new Error('Could not sign in')
  await send('Marionette:Quit', { flags: ['eAttemptQuit'] }).catch(() => {})
  await child.exited
}

const xdotool = (...args) => execFileSync('xdotool', args)

async function type(text, activate) {
  xdotool('key', 'ctrl+t')
  await sleep(700)
  xdotool('type', '--delay', '40', 'go')
  xdotool('key', activate)
  await sleep(300)
  xdotool('type', '--delay', '40', text)
  await sleep(300)
  xdotool('key', 'Return')
}

async function check(name, { settings }, command) {
  const profile = join(work, name)
  if (settings) await registerChromium(command, profile, settings)
  else await registerFirefox(command, profile)
  await api('shortcuts/' + editable.id, 'PUT', { ...editable, url: target + '/old', editVersion: undefined })

  const child = start(command, settings
    ? ['--user-data-dir=' + profile, '--no-first-run', '--no-default-browser-check', '--password-store=basic', '--no-sandbox', 'about:blank']
    : ['--profile', profile, '--no-remote', 'about:blank'])
  try {
    await until(() => { try { return xdotool('search', '--onlyvisible', '--class', name).length } catch { return false } }, 'the browser window')
    await sleep(3000)
    const expectVisit = async (label, text, path, activate = 'space') => {
      visits.length = lookups.length = 0
      await type(text, activate)
      await until(() => visits.length, `${label} to open`, 10_000)
      await sleep(300)
      if (visits.join() !== path) throw new Error(`${label} opened ${visits}, expected ${path}`)
      if (lookups.length !== 1 || lookups[0].status !== 302 || lookups[0].cache !== 'no-store') {
        throw new Error(`${label} took ${JSON.stringify(lookups)}, expected one uncached 302`)
      }
    }
    await expectVisit('Shared link', 'photos', '/shared')
    if (settings) await expectVisit('Shared link after Tab', 'photos', '/shared', 'Tab')
    await expectVisit('Personal override', 'notes', '/personal-notes')
    await expectVisit('Arguments', 'find café & #1', '/find?q=caf%C3%A9%20%26%20%231')
    await expectVisit('Link before the edit', 'wiki', '/old')
    await api('shortcuts/' + editable.id, 'PUT', { ...editable, url: target + '/new', editVersion: undefined })
    await expectVisit('Edited link', 'wiki', '/new')
    visits.length = lookups.length = 0
    await type('phots', 'space')
    await until(() => lookups.length, 'the typo to reach Waystone', 10_000)
    await sleep(500)
    if (visits.length || lookups.some(l => l.status !== 200)) throw new Error('A typo left Waystone: ' + JSON.stringify([visits, lookups]))
  } finally { await stop(child) }
}

let failed = false
for (const name of wanted) {
  const browser = browsers[name]
  const command = browser?.commands.flatMap(c => process.env.PATH.split(delimiter).map(dir => join(dir, c))).find(existsSync)
  if (!command) {
    console.log(`${name}: NOT AVAILABLE`)
    failed = true
    continue
  }
  const version = execFileSync(command, ['--version', '--no-sandbox'], { stdio: ['ignore', 'pipe', 'ignore'] }).toString().trim()
  try {
    await check(name, browser, command)
    console.log(`${name}: pass (${version})`)
  } catch (error) {
    console.log(`${name}: FAIL (${version}) ${error.message}`)
    failed = true
  }
}
await stop(waystone)
process.exit(failed ? 1 : 0)
