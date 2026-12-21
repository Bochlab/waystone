import { test } from 'node:test'
import assert from 'node:assert/strict'
import { loadShortcuts } from '../src/api.ts'

test('the directory includes later pages without duplicates when entries shift', async t => {
  const first = Array.from({ length: 500 }, (_, i) => ({ id: String(i) }))
  const controller = new AbortController()
  const paths = []
  t.mock.method(globalThis, 'fetch', (path, { signal, headers }) => {
    assert.equal(headers['X-Waystone-Account'], 'reader')
    assert.equal(signal, controller.signal)
    paths.push(path)
    return Response.json(paths.length === 1 ? first : [{ id: '499' }, { id: '500', favorite: true }])
  })
  const items = await loadShortcuts({ signal: controller.signal, account: 'reader' })
  assert.deepEqual(paths, ['/api/shortcuts?limit=500&offset=0', '/api/shortcuts?limit=500&after=499'])
  assert.equal(items.length, 501)
  assert.equal(items.at(-1).favorite, true)
})
