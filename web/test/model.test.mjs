import { test } from 'node:test'
import assert from 'node:assert/strict'
import { parseCommand, chromePolicy, exampleQuery, exampleShortcut, commaList, launchBlock, loginReturn, lookupCommand, matches, requiredArguments, searchPath, shortcutAction } from '../src/model.ts'

test('browser queries survive punctuation and Unicode', () => {
  const path = searchPath('go', 'lookup a/b?c&q=1 + ☕#page')
  assert.equal(path, '/s/go?q=lookup+a%2Fb%3Fc%26q%3D1+%2B+%E2%98%95%23page')
  assert.equal(loginReturn(path), path)
})

test('login returns only to a reconstructed search route', () => {
  for (const input of [null, '//other.test', '/s/../../other', 'https://other.test/s/go', '/s/\\evil', '/s/%2Fother']) {
    assert.equal(loginReturn(input), '/')
  }
  assert.equal(loginReturn('/s/go?q=abc&extra=42'), '/s/go?q=abc')
})

test('sign-in names the command that led there', () => {
  assert.equal(lookupCommand(loginReturn('/s/go?q=photos')), 'go photos')
  assert.equal(lookupCommand(loginReturn(searchPath('git', 'café & #1'))), 'git café & #1')
  assert.equal(lookupCommand('/s/go'), 'go')
  assert.equal(lookupCommand(loginReturn('https://other.test/s/go?q=photos')), '')
  assert.equal(Array.from(lookupCommand(searchPath('go', '☕'.repeat(500)))).length, 80)
})

test('managed Chrome syntax uses searchTerms and excludes disabled engines', () => {
  assert.deepEqual(chromePolicy('https://go.example.com', [
    { name: 'Waystone', key: 'go', enabled: true },
    { name: 'Private', key: 'test', enabled: false },
  ]), { SiteSearchSettings: [
    { name: 'Waystone', shortcut: 'go', url: 'https://go.example.com/s/go?q={searchTerms}' },
  ] })
})

test('directory searches aliases, tags and commands across fields', () => {
  const item = { provider: 'go', name: 'Storage', keyword: 'nas', category: 'Lab', tags: ['private'], aliases: ['files'] }
  assert.ok(matches(item, 'go NAS'))
  assert.ok(matches(item, 'lab files priv'))
  assert.ok(!matches(item, 'lab files git'))
  assert.deepEqual(commaList('files, disk, , files,'), ['files', 'disk'])
})

test('launching dynamic links prompts for their arguments', () => {
  assert.equal(requiredArguments({ url: 'https://git.test/{1}/{2}' }), 2)
  assert.equal(requiredArguments({ url: 'https://go.test/?q={q}' }), 1)
  assert.equal(requiredArguments({ url: 'https://go.test/?q=static' }), 0)
})

test('launcher recognizes explicit providers, otherwise defaults to go', () => {
  const providers = [{ key: 'git' }, { key: 'go' }]
  assert.deepEqual(parseCommand(' nas ', providers), { provider: 'go', q: 'nas' })
  assert.deepEqual(parseCommand('go docs waystone', providers), { provider: 'go', q: 'docs waystone' })
  assert.deepEqual(parseCommand('GIT   Go 1.27', providers), { provider: 'git', q: 'Go 1.27' })
  assert.deepEqual(parseCommand('docs go', providers), { provider: 'go', q: 'docs go' })
})

test('address bar hints skip keywords shadowed by personal templates', () => {
  const catalog = {
    providers: [{ key: 'go', enabled: true }],
    shortcuts: [
      { provider: 'go', keyword: 'nas', url: 'https://nas.test', personal: false },
      { provider: 'go', keyword: 'files', aliases: ['nas'], url: 'https://mine.test/{1}', personal: true },
      { provider: 'go', keyword: 'photos', url: 'https://photos.test', personal: false },
    ],
  }
  assert.equal(exampleShortcut(catalog)?.keyword, 'photos')
  assert.equal(exampleShortcut(catalog, 'go')?.keyword, 'photos')
  assert.equal(exampleShortcut(catalog, 'yt'), undefined)
})

test('discovered shortcuts respect personal overrides and unavailable links never become hints', () => {
  const discovered = { provider: 'go', keyword: 'photos', aliases: [], tags: [], url: 'https://photos.test', source: 'kubernetes' }
  const stale = { ...discovered, source: 'docker', stale: true }
  const catalog = { providers: [{ key: 'go', enabled: true }], shortcuts: [stale, discovered] }
  assert.ok(matches(discovered, 'Kubernetes photos'))
  assert.equal(launchBlock(stale, catalog), 'Unavailable')
  assert.equal(launchBlock(discovered, catalog), undefined)
  assert.equal(exampleShortcut(catalog), discovered)
  catalog.shortcuts.push({ provider: 'go', keyword: 'pics', aliases: ['photos'], personal: true })
  assert.equal(launchBlock(discovered, catalog), 'Personal shortcut takes priority')
})

test('only admins can remove unavailable discoveries and nobody can edit a managed link', () => {
  for (const admin of [true, false]) {
    assert.equal(shortcutAction({ source: 'docker' }, admin), undefined)
    assert.equal(shortcutAction({ source: 'kubernetes', stale: true }, admin), admin ? 'remove' : undefined)
    assert.equal(shortcutAction({ personal: true }, admin), 'edit')
    assert.equal(shortcutAction({ personal: false }, admin), admin ? 'edit' : undefined)
  }
})

test('a directory with only templates still has a complete address-bar example', () => {
  const repo = { provider: 'lab', keyword: 'repo', url: 'https://git.example.org/{1}/{2}' }
  const catalog = { providers: [{ key: 'lab', enabled: true }], shortcuts: [repo] }
  assert.equal(exampleQuery(exampleShortcut(catalog)), 'repo sample project')
})
