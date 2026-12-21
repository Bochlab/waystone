import assert from 'node:assert/strict'
import { hash } from 'node:crypto'
import { pin, verifyRelease } from './stable.mjs'

const image = { manifests: ['amd64', 'arm64'].map(architecture => ({ platform: { os: 'linux', architecture } })) }
const names = ['compose.yaml', 'waystone-1.2.3.tgz', 'waystone_linux_amd64.tar.gz', 'waystone_linux_arm64.tar.gz',
  'waystone_darwin_amd64.tar.gz', 'waystone_darwin_arm64.tar.gz', 'waystone_windows_amd64.zip', 'waystone_windows_arm64.zip']
const asset = (name, data) => ({ name, state: 'uploaded', size: data.length, digest: 'sha256:' + hash('sha256', data) })
const sums = names.map(name => hash('sha256', name) + '  ' + name + '\n').join('')
const release = { tag_name: 'v1.2.3', assets: [...names.map(name => asset(name, name)), asset('checksums.txt', sums)] }

const candidate = 'ghcr.io/bochlab/waystone:1.2.4 /waystone/v1.2.4/deploy/ VERSION=1.2.4 waystone.git#v1.2.4 releases/download/v1.2.4/waystone-1.2.4.tgz'
const stable = verifyRelease(release, sums, image)
assert.equal(pin(candidate, stable), candidate.replaceAll('1.2.4', stable))
assert.equal(pin(candidate, '1.2.4'), candidate)
assert.equal(pin('Since v1.2.4', stable), 'Since v1.2.4')
assert.throws(() => verifyRelease({ ...release, draft: true }, sums, image))
assert.throws(() => verifyRelease({ ...release, assets: release.assets.slice(1) }, sums, image))
assert.throws(() => verifyRelease(release, sums.slice(1), image))
assert.throws(() => verifyRelease(release, sums, { manifests: image.manifests.slice(1) }))
