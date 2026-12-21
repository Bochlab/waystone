import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { hash } from 'node:crypto'

export function verifyRelease(release, checksums, image) {
  assert.match(release.tag_name, /^v\d+\.\d+\.\d+$/)
  assert.ok(!release.draft && !release.prerelease, 'Expected a published stable release')
  const version = release.tag_name.slice(1)
  const files = ['compose.yaml', `waystone-${version}.tgz`]
  for (const arch of ['amd64', 'arm64']) {
    assert.ok(image.manifests.some(({ platform }) => platform?.os === 'linux' && platform.architecture === arch),
      'Missing Linux image for ' + arch)
    for (const os of ['darwin', 'linux', 'windows']) {
      files.push(`waystone_${os}_${arch}.${os === 'windows' ? 'zip' : 'tar.gz'}`)
    }
  }
  const lines = checksums.trimEnd().split('\n')
  for (const name of [...files, 'checksums.txt']) {
    const asset = release.assets.find(a => a.name === name)
    assert.ok(asset?.state === 'uploaded' && asset.size > 0, 'Missing release asset ' + name)
    assert.match(asset.digest, /^sha256:[0-9a-f]{64}$/)
    const digest = asset.digest.slice(7)
    if (name === 'checksums.txt') assert.equal(hash('sha256', checksums), digest)
    else assert.ok(lines.includes(digest + '  ' + name), 'Checksum mismatch for ' + name)
  }
  return version
}

export function publishedVersion() {
  const run = (cmd, ...args) => execFileSync(cmd, args, { encoding: 'utf8' })
  const release = JSON.parse(run('gh', 'api', 'repos/Bochlab/waystone/releases/latest'))
  assert.match(release.tag_name, /^v\d+\.\d+\.\d+$/)
  const checksums = run('curl', '-fsSL', '--retry', '3',
    `https://github.com/Bochlab/waystone/releases/download/${release.tag_name}/checksums.txt`)
  const image = run('docker', 'buildx', 'imagetools', 'inspect', '--raw',
    'ghcr.io/bochlab/waystone:' + release.tag_name.slice(1))
  return verifyRelease(release, checksums, JSON.parse(image))
}

// Keep historical migration notes intact when pinning install commands in current guides.
export function pin(text, version) {
  return text.replaceAll(/(waystone:|VERSION=|waystone\.git#v|\/waystone\/v|releases\/download\/v|waystone-)\d+\.\d+\.\d+/gi,
    (_, prefix) => prefix + version)
    .replaceAll('releases/latest/download/compose.yaml', `releases/download/v${version}/compose.yaml`)
}
