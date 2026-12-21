import test from 'node:test'
import assert from 'node:assert/strict'
import { keywordPattern } from '../src/model.ts'
import { presets } from '../src/presets.ts'

test('provider templates have unique shortcuts and fixed HTTPS destinations', () => {
  const keys = new Set(['go'])
  const urls = new Set()
  for (const { key, template } of Object.values(presets).flat()) {
    assert.match(key, new RegExp('^' + keywordPattern + '$'))
    assert(!keys.has(key), key)
    keys.add(key)
    assert(!urls.has(template), template)
    urls.add(template)
    assert.match(template, /^https:\/\/[a-z0-9.-]+\/[^{}]*\{q\}[^{}]*$/)
  }
})
