import assert from 'node:assert/strict'
import { hash } from 'node:crypto'
import { pin, verifyRelease } from './stable.mjs'

const image = { manifests: ['amd64', 'arm64'].map(architecture => ({ platform: { os: 'linux', architecture } })) }
function fixture(version) {
  const names = ['compose.yaml', `waystone-${version}.tgz`, 'waystone_linux_amd64.tar.gz', 'waystone_linux_arm64.tar.gz',
    'waystone_darwin_amd64.tar.gz', 'waystone_darwin_arm64.tar.gz', 'waystone_windows_amd64.zip', 'waystone_windows_arm64.zip']
  const asset = (name, data) => ({ name, state: 'uploaded', size: data.length, digest: 'sha256:' + hash('sha256', data) })
  const sums = names.map(name => hash('sha256', name) + '  ' + name + '\n').join('')
  const assets = [...names.map(name => asset(name, name)), asset('checksums.txt', sums)]
  return { release: { tag_name: 'v' + version, assets }, sums }
}

const candidate = 'ghcr.io/bochlab/waystone:1.2.4 /waystone/v1.2.4/deploy/ /waystone/blob/v1.2.4/charts/ tag: v1.2.4 releases/download/v1.2.4/waystone-1.2.4.tgz'
const { release, sums } = fixture('1.2.3')
const stable = verifyRelease(release, sums, image)
assert.equal(pin(candidate, stable), candidate.replaceAll('1.2.4', stable))
assert.equal(pin('releases/latest/download/compose.yaml', stable), 'releases/download/v1.2.3/compose.yaml')
assert.equal(pin('Since v1.2.4', stable), 'Since v1.2.4')
assert.throws(() => verifyRelease({ ...release, draft: true }, sums, image))
assert.throws(() => verifyRelease({ ...release, prerelease: true }, sums, image))
assert.throws(() => verifyRelease({ ...release, assets: release.assets.slice(1) }, sums, image))
assert.throws(() => verifyRelease(release, sums.slice(1), image))
assert.throws(() => verifyRelease(release, sums, { manifests: image.manifests.slice(1) }))

const next = fixture('1.2.4')
assert.equal(pin(candidate, verifyRelease(next.release, next.sums, image)), candidate)
