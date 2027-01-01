import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import test from 'node:test'
import { icons, resolveIcon, searchIcons, suggestions } from '../src/icons.ts'
import { presets } from '../src/presets.ts'

test('manual choices take precedence over name, keyword, aliases, host and generic hints', () => {
  const item = { name: 'Pi-hole', keyword: 'pve', aliases: ['pihole', 'k8s'], url: 'https://grafana.example.org' }
  assert.deepEqual(suggestions(item), ['pi-hole', 'proxmox', 'kubernetes', 'grafana'])
  for (const icon of ['immich', 'generic-server']) {
    assert.equal(resolveIcon({ ...item, icon }), icon)
    assert.equal(resolveIcon({ name: 'GitHub', icon }), icon)
  }
  for (const icon of ['', 'missing', 'constructor', 'https://example.org']) {
    assert.equal(resolveIcon({ ...item, icon }), 'pi-hole')
  }
  assert.equal(resolveIcon({ name: 'Media', key: 'pbs', template: 'https://github.com/?q={q}' }), 'proxmox-backup-server')
  assert.equal(resolveIcon({ name: 'Cloud', aliases: ['proxmox-ve'] }), 'proxmox')
  assert.equal(resolveIcon({ name: 'Music', url: 'https://music.youtube.com' }), 'youtube-music')
})

test('discovery uses the same exact names, aliases and host labels as manual entries', () => {
  assert.equal(resolveIcon({ source: 'kubernetes', name: 'Home Assistant' }), 'home-assistant')
  for (const label of ['pi-hole', 'piHole', 'pi_hole']) {
    assert.equal(resolveIcon({ source: 'docker', name: 'DNS', url: 'https://' + label + '.example.org:8443/path' }), 'pi-hole')
  }
  for (const [name, id] of [['Hubble', 'cilium'], ['Flux', 'flux-cd'], ['FluxCD', 'flux-cd'], ['Kasm', 'kasm-workspaces'], ['MeshCentral', 'meshcentral'], ['ExcaliDash', 'excalidash'], ['Backblaze B2', 'backblaze'], ['Infisical', 'infisical'], ['Ludus', 'ludus'], ['Sidero Omni', 'talos'], ['Technitium DNS', 'technitium'], ['agentgateway', 'agentgateway'], ['Coder', 'coder'], ['Claude console', 'claude'], ['Claude Code', 'claude-code'], ['Codex', 'codex'], ['OpenAI console', 'openai'], ['OpenCode', 'opencode']]) {
    assert.equal(resolveIcon({ name }), id)
  }
  assert.equal(resolveIcon({ name: 'Index', url: 'https://de.wikipedia.org/wiki/{q}' }), 'wikipedia')
  for (const url of ['https://', 'file://grafana', 'https://github.com.example.org', 'https://notgithub.com',
    'https://site.grafana.example.org', 'https://example.org/immich?site=github.com', 'https://192.0.2.1']) {
    assert.equal(resolveIcon({ name: 'Complex', keyword: 'collaboration', url }), 'generic-globe')
  }
  assert.equal(resolveIcon({ name: 'Photos' }), 'generic-photos')
  assert.equal(resolveIcon({ name: 'File server' }), 'generic-storage')
  assert.equal(resolveIcon({ name: 'GitHub mirror' }), 'generic-code')
  assert.equal(resolveIcon({ name: 'Unknown', keyword: 'x' }), 'generic-globe')
  assert.equal(resolveIcon({ name: 'Twitter' }), 'x')
  assert.equal(resolveIcon({ name: 'Waystone', key: 'go' }), 'waystone')
  assert.equal(resolveIcon({ name: 'Local', key: 'go' }), 'generic-globe')
})

test('search handles brand names and aliases, exact matches first', () => {
  assert.deepEqual(searchIcons(' pVe '), ['proxmox', 'community-scripts'])
  assert.equal(resolveIcon({ name: 'Lab', key: 'pves' }), 'community-scripts')
  assert.equal(searchIcons('proxmox')[0], 'proxmox')
  assert.deepEqual(searchIcons('PiHole'), ['pi-hole'])
  assert.ok(searchIcons('home ass').includes('home-assistant'))
  for (const [id, icon] of Object.entries(icons)) {
    if (id.startsWith('generic-')) assert.equal(searchIcons(icon.name)[0], id)
  }
  assert.deepEqual(searchIcons('unknown-app'), [])
})

test('all 50 provider templates resolve to a bundled app', () => {
  const templates = Object.values(presets).flat()
  assert.equal(templates.length, 50)
  for (const preset of templates) {
    const id = resolveIcon(preset)
    assert.ok(icons[id] && !id.startsWith('generic-'), preset.name)
    assert.ok([icons[id].name, ...icons[id].aliases ?? []].includes(preset.name), preset.name)
  }
})

test('only static, catalogued SVGs with local fragment references ship', () => {
  const dir = new URL('../src/icons/', import.meta.url)
  const files = new Map(readdirSync(dir).map(file => [file, new URL(file, dir)]))
  files.set('waystone.svg', new URL('../public/waystone.svg', import.meta.url))
  for (const id of Object.keys(icons)) {
    assert.match(id, /^[a-z0-9-]+$/)
    if (!id.startsWith('generic-')) assert.ok(files.has(id + '.svg'), id)
  }
  for (const [file, path] of files) {
    assert.ok(icons[file.replace(/(-light)?\.svg$/, '')], file)
    const svg = readFileSync(path, 'utf8')
    assert.match(svg, /<svg [^>]*viewBox="/, file)
    assert.doesNotMatch(svg, /<\?|<!(?!--)|&|\b(?:on\w+|style)\s*=|(?:href|src)\s*=(?!["']#)|url\s*\((?!#)|data:|javascript:/i, file)
    for (const [, tag] of svg.matchAll(/<([\w:-]+)/g)) {
      assert.match(tag, /^(svg|g|path|defs|use|symbol|circle|ellipse|rect|clipPath|mask|linearGradient|radialGradient|stop|filter|feGaussianBlur)$/, file)
    }
  }
})
