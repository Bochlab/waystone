// Invoked only by TestRedirectProfile with disposable loopback servers.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { performance } from 'node:perf_hooks'
import { chromium } from '@playwright/test'

const [origin, proxy, destination] = process.argv.slice(2)
const local = url => url.replace('127.0.0.1', 'localhost')
const cookie = { name: 'waystone', value: readFileSync(0, 'utf8'), url: local(origin) }
// The test proxy uses httptest's self-signed loopback certificate.
const browser = await chromium.launch({ args: ['--ignore-certificate-errors'] })

function report(label, samples) {
  const result = {}
  for (const key of Object.keys(samples[0])) {
    const values = samples.map(s => s[key]).filter(v => v != null).sort((a,b) => a-b)
    if (values.length) result[key] = [50,95,99].map(p => +values[Math.ceil(p * values.length / 100) - 1].toFixed(3))
  }
  console.log(label, samples.length, JSON.stringify(result))
}

async function navigation(base, cold) {
  const samples = []
  let context, page
  for (let i = cold ? 0 : -1; i < (cold ? 10 : 40); i++) {
    if (!page || cold) {
      await context?.close()
      context = await browser.newContext({ javaScriptEnabled: false })
      await context.addCookies([cookie])
      page = await context.newPage()
    }
    const start = performance.now()
    const response = await page.goto(base ? local(base) + '/s/go?q=photos' : destination)
    const end = performance.now()
    assert.equal(response.url(), destination)
    assert.equal(response.status(), 200)
    const last = response.request()
    const redirect = last.redirectedFrom()
    if (base) {
      assert.equal((await redirect.response()).status(), 302)
      assert.equal(redirect.redirectedFrom(), null)
    } else assert.equal(redirect, null)
    const first = (redirect ?? last).timing()
    const dest = last.timing()
    const delta = (a,b) => a >= 0 && b >= a ? b-a : undefined
    if (i < 0) continue
    samples.push({
      dispatch: first.startTime - performance.timeOrigin - start,
      dns: delta(first.domainLookupStart, first.domainLookupEnd),
      tcp: delta(first.connectStart, first.secureConnectionStart >= 0 ? first.secureConnectionStart : first.connectEnd),
      tls: delta(first.secureConnectionStart, first.connectEnd),
      wait: delta(first.requestStart, first.responseStart),
      ttfb: first.responseStart, handoff: base ? dest.startTime - first.startTime : undefined,
      destinationTCP: delta(dest.connectStart, dest.connectEnd),
      destinationTTFB: dest.responseStart, destinationLoad: performance.timeOrigin + end - dest.startTime,
      total: end - start,
    })
  }
  await context.close()
  report([!base ? 'direct' : base === proxy ? 'proxy' : 'redirect', cold ? 'cold' : 'warm'].join('-'), samples)
}

async function responseSizes() {
  const context = await browser.newContext()
  await context.addCookies([cookie])
  for (const [name, path, status] of [
    ['hit', '/s/go?q=photos', 302], ['miss', '/s/go?q=phots', 200], ['suggest', '/api/resolve?provider=go&q=phots', 200],
  ]) {
    const res = await context.request.get(local(origin) + path, { maxRedirects: 0 })
    assert.equal(res.status(), status)
    console.log('body', name, (await res.body()).length)
  }
  await context.close()
}

async function dashboard() {
  const context = await browser.newContext()
  await context.addCookies([cookie])
  const page = await context.newPage()
  const loads = []
  for (let i = 0; i < 3; i++) {
    await page.goto(local(origin))
    await page.getByRole('heading', { name: 'Quick launch' }).waitFor({ timeout: 60000 })
    loads.push(await page.evaluate(() => {
      const api = performance.getEntriesByType('resource').filter(r => r.name.includes('/api/'))
      return {
        requests: api.length,
        bytes: api.reduce((n,r) => n + r.encodedBodySize, 0),
        elapsed: api.at(-1).responseEnd - api[0].startTime,
      }
    }))
  }
  report('initial-dashboard', loads)
  async function refresh(visited) {
    return page.evaluate(async visited => {
      performance.clearResourceTimings()
      const start = performance.now()
      document.dispatchEvent(new Event('visibilitychange'))
      while (performance.now() - start < 30000) {
        const api = performance.getEntriesByType('resource').filter(r => r.name.includes('/api/'))
        if ((!visited || api.length > 1) && api.at(-1)?.name.endsWith('/api/session')) {
          // A changed directory also starts with a session request.
          await new Promise(resolve => setTimeout(resolve, 20))
          if (performance.getEntriesByType('resource').filter(r => r.name.includes('/api/')).length !== api.length) continue
          return {
            requests: api.length,
            bytes: api.reduce((n,r) => n + r.encodedBodySize, 0),
            elapsed: api.at(-1).responseEnd - start,
          }
        }
        await new Promise(resolve => setTimeout(resolve, 5))
      }
      throw new Error('Dashboard refresh timed out')
    }, visited)
  }
  const unchanged = [], visited = []
  const photos = page.locator('.shortcut-row').filter({ hasText: 'go photos' }).locator('.uses')
  const revision = async () => (await (await context.request.get(local(origin) + '/api/session')).json()).usageRevision
  let usage = await revision()
  const [initial] = await (await context.request.get(local(origin) + '/api/shortcuts?q=photos')).json()
  for (let i = 0; i < 10; i++) {
    unchanged.push(await refresh(false))
    const hit = await context.request.get(local(origin) + '/s/go?q=photos', { maxRedirects: 0 })
    assert.equal(hit.status(), 302)
    const deadline = performance.now() + 5000
    while (await revision() === usage && performance.now() < deadline) await new Promise(resolve => setTimeout(resolve, 10))
    const next = await revision()
    assert.notEqual(next, usage)
    usage = next
    visited.push(await refresh(true))
    await photos.filter({ hasText: new RegExp('^' + (initial.uses + i + 1) + ' uses?$') }).waitFor()
  }
  report('dashboard', unchanged)
  report('dashboard-after-visit', visited)
  await context.close()
}

try {
  if (!process.env.WAYSTONE_DASHBOARD_ONLY) for (const base of [null, origin, proxy]) {
    for (const cold of [true, false]) await navigation(base, cold)
  }
  await dashboard()
  await responseSizes()
} finally {
  await browser.close()
}
