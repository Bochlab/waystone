import assert from 'node:assert/strict'
import { existsSync, globSync, readFileSync } from 'node:fs'

process.chdir(import.meta.dirname + '/../dist/pages')
const root = 'https://waystone.bochlab.dev/'
const read = path => readFileSync(path, 'utf8')
const pages = new Map()
for (const path of globSync('**/index.html')) {
  const html = read(path)
  if (html.includes('name="robots" content="noindex"')) {
    const [, target, file] = html.match(/http-equiv="refresh" content="0;url=(https:\/\/github\.com\/Bochlab\/waystone\/blob\/main\/([^"#]+)[^"]*)"/) ?? []
    assert.ok(file && existsSync('../../' + file), `Missing repository destination for ${path}`)
    assert.ok(html.includes(`href="${target}"`), `Missing redirect link in ${path}`)
    continue
  }
  const ids = [...html.matchAll(/\sid="([^"]+)"/g)].map(match => match[1])
  assert.equal(ids.length, new Set(ids).size, `Duplicate id in ${path}`)
  assert.equal(ids.includes('palette'), path === 'index.html', 'Only the home demo can change color')
  pages.set(path.replaceAll('\\', '/'), { html, ids })
}

function check(from, href) {
  const url = new URL(href, root + from)
  if (url.hostname === 'github.com') {
    assert.match(href, /^https:\/\/github\.com\/Bochlab\/waystone(?:$|\/security\/advisories\/new$|\/issues\/[1-9]\d*$|\/releases\/latest$|\/blob\/main\/SECURITY\.md#verify-a-release$|\/blob\/v\d+\.\d+\.\d+\/[\w./-]+(?:#[\w-]+)?$)/)
  }
  if (url.hostname !== new URL(root).hostname) return
  assert.ok(url.href.startsWith(root), `Link outside the Pages site in ${from}: ${href}`)
  const path = url.pathname.slice(1) + (url.pathname.endsWith('/') ? 'index.html' : '')
  assert.ok(existsSync(path), `Broken link in ${from}: ${href}`)
  if (path.endsWith('/index.html')) assert.ok(pages.has(path), `Link to retired page in ${from}: ${href}`)
  if (url.hash) assert.ok(pages.get(path)?.ids.includes(url.hash.slice(1)), `Missing anchor in ${from}: ${href}`)
}

for (const [from, { html }] of pages) {
  assert.ok(html.includes(`property="og:image" content="${root}banner.webp"`), `Check the preview image in ${from}`)
  for (const [, href] of html.matchAll(/\s(?:href|src)="([^"]+)"/g)) check(from, href)
  const moved = JSON.parse(html.match(/data-moved="([^"]*)"/)?.[1].replaceAll('&quot;', '"') ?? '{}')
  for (const [id, target] of Object.entries(moved)) {
    assert.ok(!pages.get(from).ids.includes(id), `${from} still has the section ${id}, so it did not move`)
    check(from, target)
  }
}
check('index.html', 'banner.webp')
const entries = JSON.parse(read('search.json'))
assert.equal(new Set(entries.map(item => item.url)).size, entries.length, 'Search result URLs must be unique')
for (const item of entries) check('index.html', item.url)
console.log(`Verified links in ${pages.size} pages and ${entries.length} search results.`)
