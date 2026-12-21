import { test } from 'node:test'
import assert from 'node:assert/strict'
import { commandPath, chromePolicy, exampleShortcut, commaList, loginReturn, matches, needsInput, searchPath } from '../src/model.ts'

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
  for (const url of ['https://git.test/{1}/{2}', 'https://go.test/?q={q}']) assert.ok(needsInput({url}))
  assert.ok(!needsInput({ url: 'https://go.test/?q=static' }))
})

test('launcher recognizes explicit providers, otherwise defaults to go', () => {
  const providers = [{ key: 'git' }, { key: 'go' }]
  assert.equal(commandPath(' nas ', providers), '/s/go?q=nas')
  assert.equal(commandPath('go docs waystone', providers), '/s/go?q=docs+waystone')
  assert.equal(commandPath('GIT   Go 1.27', providers), '/s/git?q=Go+1.27')
  assert.equal(commandPath('docs go', providers), '/s/go?q=docs+go')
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
