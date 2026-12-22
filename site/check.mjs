import assert from 'node:assert/strict'
import { existsSync, globSync, readFileSync } from 'node:fs'

process.chdir(import.meta.dirname + '/../dist/pages')
const root = 'https://waystone.bochlab.dev/'
const read = path => readFileSync(path, 'utf8')
const pages = new Map()
for (const path of globSync('**/index.html')) {
  const html = read(path)
  const ids = [...html.matchAll(/\sid="([^"]+)"/g)].map(match => match[1])
  assert.equal(ids.length, new Set(ids).size, `Duplicate id in ${path}`)
  pages.set(path.replaceAll('\\', '/'), { html, ids })
}

function check(from, href) {
  const url = new URL(href, root + from)
  if (url.hostname === 'github.com') {
    assert.match(href, /^https:\/\/github\.com\/Bochlab\/waystone(?:$|\/security\/advisories\/new$|\/issues\/[1-9]\d*$|\/releases\/download\/v[\d.]+\/[\w.-]+$)/)
  }
  if (url.hostname !== new URL(root).hostname) return
  assert.ok(url.href.startsWith(root), `Link outside the Pages site in ${from}: ${href}`)
  const path = url.pathname.slice(1) + (url.pathname.endsWith('/') ? 'index.html' : '')
  assert.ok(existsSync(path), `Broken link in ${from}: ${href}`)
  if (url.hash) assert.ok(pages.get(path)?.ids.includes(url.hash.slice(1)), `Missing anchor in ${from}: ${href}`)
}

for (const [from, { html }] of pages) {
  assert.ok(html.includes(`property="og:image" content="${root}banner.webp"`), `Check the preview image in ${from}`)
  for (const [, href] of html.matchAll(/\s(?:href|src)="([^"]+)"/g)) check(from, href)
}
check('index.html', 'banner.webp')
for (const path of globSync('diagram-*.svg')) {
  assert.doesNotMatch(read(path), /@import|<script\b|(?:href|src)="https?:/, 'Diagrams must work offline')
}
const entries = JSON.parse(read('search.json'))
assert.equal(new Set(entries.map(item => item.url)).size, entries.length, 'Search result URLs must be unique')
for (const item of entries) check('index.html', item.url)
console.log(`Verified links in ${pages.size} pages and ${entries.length} search results.`)
