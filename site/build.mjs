import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { pin, publishedVersion } from './stable.mjs'
import { curl, idVariable, mcp, rest, toolCall } from './reference.mjs'
import { hash } from 'node:crypto'
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { basename } from 'node:path'
import icons from '@primer/octicons'
import hljs from 'highlight.js'
import bash from 'highlight.js/lib/languages/bash'
import { Marked } from 'marked'

process.chdir(import.meta.dirname)
const read = path => readFileSync(path, 'utf8')
const out = '../dist/pages'
const stable = process.argv.includes('--stable')
const version = stable ? publishedVersion() : read('../charts/waystone/Chart.yaml').match(/^appVersion: "([\d.]+)"$/m)[1]
const guide = path => stable ? pin(read(path), version) : read(path)
const readme = guide('../README.md')
const escape = text => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;')
const slug = text => text.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
const icon = name => icons[name].toSVG({ width: name === 'mark-github' ? 21 : 18 })
const asset = file => file + '?v=' + hash('sha256', read(file)).slice(0, 10)

hljs.registerLanguage('bash', instance => {
  const shell = bash(instance)
  shell.keywords.built_in.push('bash', 'curl', 'docker', 'helm', 'kubectl', 'systemctl', 'git', 'ssh')
  return shell
})
const languages = {
  sh: 'Shell', powershell: 'PowerShell', service: 'systemd', dotenv: 'Environment',
  yaml: 'YAML', toml: 'TOML', json: 'JSON', mod: 'go.mod', text: 'Text',
}
function highlight(text, lang) {
  const language = { dotenv: 'ini', service: 'ini', mod: 'go' }[lang] || lang
  return hljs.getLanguage(language) ? hljs.highlight(text, { language }).value : escape(text)
}

function code(text, lang, label = languages[lang] || lang, copy = 'Copy') {
  const glyph = lang === 'sh' || lang === 'powershell' ? 'terminal' : 'file-code'
  return `<div class="code"><div><span>${icon(glyph)}${escape(label)}</span><button data-copy aria-live="polite">${copy}</button></div><pre><code>${highlight(text, lang)}</code></pre></div>`
}

function template(name, values) {
  return read(name).replace(/\{\{([\w:-]+)\}\}/g, (_, key) => {
    if (key.startsWith('icon:')) return icon(key.slice(5))
    if (key === 'scriptFile') return asset(values.script + '.js')
    if (key === 'stylesheet') return asset('style.css')
    if (key === 'common') return asset('common.js')
    assert.ok(Object.hasOwn(values, key), `Unknown placeholder ${key} in ${name}`)
    return values[key]
  })
}

// Reserve space above deep links. Browser settings also have a pointer in the margin.
const screenshots = {
  'sso.webp': [1448, 546],
  'transfer.webp': [1512, 1444],
  'address-bar.webp': [1040, 290],
  'browser.webp': [1728, 1244],
  'discovery.webp': [1448, 562],
  'icons.webp': [1300, 1340],
  'providers.webp': [1728, 970],
  'proxmox.webp': [988, 575],
  'shortcut.webp': [1060, 1324],
  'suggestions.webp': [1520, 672],
  'token.webp': [1448, 894],
  'chrome-search.png': [1300, 1024, 'left', 20.7],
  'chrome-add.png': [1300, 1024, 'up', 81.8],
  'edge-search.png': [1488, 808, 'left', 69.1],
  'edge-add.png': [1488, 808, 'up', 74.8],
  'firefox-search.png': [1206, 756, 'up', 36.8],
  'firefox-add.png': [1206, 832, 'up', 85.9],
}

rmSync(out, { recursive: true, force: true })
mkdirSync(out + '/files', { recursive: true })
for (const file of [
  'style.css', 'common.js', 'demo.js', 'docs.js', 'docs.css', 'bochlab.webp',
  '../web/public/waystone.svg', '../web/src/scenery.webp', '../web/src/clipboard.js',
  ...Object.keys(screenshots).map(name => `../docs/assets/${name}`),
  ...['banner', 'dashboard', 'modern'].map(name => `../docs/assets/${name}.webp`),
]) copyFileSync(file, out + '/' + basename(file))
writeFileSync(out + '/minisearch.js', read('node_modules/minisearch/dist/es/index.js').replace(/\/\/# sourceMappingURL=.*/, ''))
copyFileSync('node_modules/@fontsource/jersey-10/files/jersey-10-latin-400-normal.woff2', out + '/jersey.woff2')
copyFileSync('node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2', out + '/inter.woff2')
writeFileSync(out + '/licenses.txt', read('../web/public/licenses.txt') +
  '\nMiniSearch\n' + read('node_modules/minisearch/LICENSE.txt') +
  '\nGitHub Octicons\n' + read('node_modules/@primer/octicons/LICENSE') +
  '\nHighlight.js\n' + read('node_modules/highlight.js/LICENSE') +
  '\nProxmox Community Scripts\n' + read('../deploy/proxmox/LICENSE'))

const proxmox = readme.match(/^bash -c .+proxmox\.sh.+$/m)[0]
assert.ok(guide('../docs/proxmox.md').includes(proxmox), 'Keep the Proxmox command consistent with the README')
const docker = readme.match(/^docker run .+$/m)[0]
assert.ok(docker.endsWith('ghcr.io/bochlab/waystone:' + version), 'Check the Docker quick install version')
assert.ok(proxmox.includes('/waystone/v' + version + '/deploy/'), 'Check the Proxmox quick install version')
const home = template('home.html', {
  docker: highlight(docker, 'sh'), proxmox: highlight(proxmox, 'sh'),
})
writeFileSync(out + '/index.html', template('layout.html', {
  title: 'Waystone · Self-hosted browser shortcuts',
  description: 'Type go photos in the address bar to open your own apps. Waystone is a self-hosted shortcut manager for Chrome, Edge, Firefox and Brave.',
  root: './', home: '', current: '', apiCurrent: '', script: 'demo', styles: '', skip: 'main', body: home,
}))

// Only the listed guides and sample files belong in the public site.
const groups = {
  'Getting started': [
    ['', 'Quick start', 'zap'],
    ['browser', 'Browser setup', 'browser'],
    ['shortcuts', 'Shortcuts and searches', 'link'],
  ],
  Installation: [
    ['deployment', 'Install and upgrade', 'download'],
    ['proxmox', 'Proxmox VE', 'server'],
    ['kubernetes', 'Kubernetes', 'stack'],
  ],
  Administration: [
    ['backup', 'Backup and restore', 'database'],
    ['accounts', 'Users and passwords', 'people'],
    ['sso', 'Single sign-on', 'lock'],
    ['authentik', 'Authentik setup', 'key'],
    ['discovery', 'Automatic discovery', 'broadcast'],
  ],
  Reference: [
    ['api', 'API and MCP', 'terminal'],
    ['examples', 'Example files', 'file-code'],
    ['license', 'License and credits', 'law'],
  ],
}
const guides = Object.values(groups).flat()
const files = {
  'compose.yaml': 'Waystone with Docker Compose',
  'deploy/examples/docker-discovery.yaml': 'Extra Compose file for [Docker discovery](discovery.md#docker-compose)',
  'deploy/examples/ingress.values.yaml': 'Helm values for an Ingress with TLS',
  'deploy/examples/cilium.yaml': 'Cilium Gateway with HTTPS',
  'deploy/examples/cilium.values.yaml': 'Helm values that attach Waystone to that Gateway',
  'deploy/examples/argocd.yaml': '[Argo CD](kubernetes.md#argo-cd) Application',
  'deploy/examples/discovery.values.yaml': 'Helm values for [Kubernetes discovery](discovery.md#kubernetes)',
  'deploy/examples/keycloak.values.yaml': 'Helm values for sign-in with [Keycloak](sso.md#keycloak)',
  'deploy/examples/authentik.values.yaml': 'Helm values for sign-in with [Authentik](authentik.md)',
  'deploy/examples/authentik-blueprint.yaml': '[Blueprint](authentik.md#use-a-helm-blueprint) that creates the client in Authentik',
  'deploy/examples/authentik-provider.values.yaml': 'Authentik Helm values that load the blueprint',
  'deploy/examples/cloudnativepg.yaml': 'PostgreSQL cluster with CloudNativePG',
  'deploy/examples/cloudnativepg.values.yaml': 'Helm values that use that database',
  'deploy/examples/infisical.yaml': 'Secrets from Infisical',
  'deploy/examples/longhorn.values.yaml': 'Helm values for storage on Longhorn',
  'deploy/examples/talos.yaml': 'Namespace for Talos and other clusters with strict pod security',
  'deploy/proxmox.sh': 'The [Proxmox](proxmox.md) command',
  'deploy/install.sh': 'Installer for [Debian](proxmox.md#install-on-debian)',
  'deploy/update.sh': 'Updater for Debian, installed as `waystone-update`',
  'deploy/systemd/waystone.service': 'The Debian service',
}
const helperFiles = ['ct/waystone.sh', 'install/waystone-install.sh', 'json/waystone.json']
// go.mod was a published example until v0.12.0.
for (const file of [...Object.keys(files), 'go.mod', ...helperFiles.map(path => 'deploy/proxmox/' + path)]) {
  const content = stable
    ? execFileSync('git', ['show', `refs/tags/v${version}:${file}`])
    : read('../' + file)
  writeFileSync(out + '/files/' + basename(file), content)
}

assert.ok(read(out + '/files/compose.yaml').includes('ghcr.io/bochlab/waystone:' + version + '}'), 'Check the Compose image version')

const source = file => `https://github.com/Bochlab/waystone/blob/v${version}/${file}`
const pages = {
  '': '# Get started\n\n' + readme.slice(readme.indexOf('## Quick start'), readme.indexOf('## What can I type?'))
    .replaceAll('](docs/', ']('),
  license: `# License and credits

## MIT license

${read('../LICENSE').replaceAll(/([^\n])\n(?=[^\n])/g, '$1 ')}

## Credits

Waystone uses window styling adapted from Materia UI and a button adapted from shadcn/ui. The interface uses Jersey 10 and Inter. The documentation site uses GitHub Octicons, Highlight.js and MiniSearch.

The [icon picker](shortcuts.md#choose-an-icon) includes application logos from Dashboard Icons, selfh.st, Simple Icons, Community Scripts, Walmart and Wikimedia Commons, and generic icons from Lucide. Trademarks belong to their respective owners.

The [browser guide](browser.md) includes instructional screenshots of Google Chrome, Microsoft Edge and Mozilla Firefox. These belong to their respective owners.

[Download the full license notices](../../licenses.txt) for these projects, bundled dependencies and the Proxmox VE helper.`,
  examples: `# Example files

Replace the example domains and names before you use a file.

${Object.entries(files).map(([file, use]) => `- [${basename(file)}](${source(file)}) · ${use} · [Download](../../files/${basename(file)})`).join('\n')}

## Community Scripts

The Proxmox command runs these files from Bochlab in the Community Scripts wizard.

${helperFiles.map(file => `- [${file}](${source('deploy/proxmox/' + file)}) · [Download](../../files/${basename(file)})`).join('\n')}`,
}

// Old section addresses that people may have saved or that a release links to.
// A target is a section on the same page, another page of the site or a file on GitHub.
const moved = {
  '': { 'what-can-i-type': 'docs/shortcuts/', 'let-services-add-their-own-shortcuts': 'docs/discovery/' },
  browser: { 'check-your-setup': '#if-it-does-not-work', 'how-resolution-works': 'docs/shortcuts/' },
  shortcuts: { 'managed-shortcuts': '#discovered-shortcuts' },
  deployment: {
    'build-the-docker-image': source('CONTRIBUTING.md') + '#build-the-docker-image',
    'build-from-source': source('CONTRIBUTING.md') + '#local-development',
    configuration: '#settings', 'network-access': '#use-it-from-other-computers', 'health-and-upgrades': '#upgrade',
  },
  proxmox: { 'update-a-helper-installation': '#update', 'install-waystone': '#install-on-debian', 'updates-and-data': '#update' },
  kubernetes: {
    'try-it-privately': '#install', 'compose-a-configuration': '#install', 'secrets-and-sso': '#install',
    'ingress-or-gateway-api': '#gateway-api', 'discover-shortcuts-from-routes': 'docs/discovery/#kubernetes',
    'storage-and-postgresql': '#more-options', 'check-and-upgrade': '#upgrade', 'optional-integrations': 'docs/examples/',
  },
  backup: {
    sqlite: '#back-up', 'restore-a-copy': '#restore', 'copy-the-files-yourself': '#back-up',
    'standalone-systemd-and-kubernetes': '#restore', 'upgrades-and-changing-engines': '#switch-between-sqlite-and-postgresql',
    'portable-directory-files': '#import-and-export', 'recover-the-local-owner': 'docs/accounts/#forgot-your-password',
    'local-username-conflicts': 'https://github.com/Bochlab/waystone/blob/v0.11.0/docs/backup.md#local-username-conflicts',
  },
  sso: {
    'other-oidc-providers': '#other-providers', 'verify-sign-in': '#try-it', troubleshooting: '#if-something-goes-wrong',
    'accounts-and-sessions': 'docs/accounts/#how-long-you-stay-signed-in',
    'suspend-or-offboard-a-user': 'docs/accounts/#block-or-remove-someone',
  },
  authentik: { 'use-the-wizard': '#create-the-application', 'optional-upstream-identity-source': '#sign-in-with-google' },
  discovery: { 'reuse-existing-metadata': '#labels-and-annotations' },
  api: {
    endpoints: 'api/', 'conditional-edits': 'api/update-shortcut/', 'shortcut-previews': 'api/resolve-shortcut/',
    icons: 'api/list-icons/', 'personal-exports': 'api/export-personal-shortcuts/',
    'limits-and-pagination': '#errors-and-limits', 'discovered-shortcuts': 'api/check-discovery/',
  },
  examples: Object.fromEntries([...Object.keys(files), 'go.mod'].map(file => [slug(basename(file)), source(file)])),
}

const route = key => key ? `docs/${key}/` : 'docs/'
function link(href, root) {
  const [path, hash = ''] = href.split('#')
  if (path.startsWith('https://waystone.bochlab.dev/')) return root + href.slice('https://waystone.bochlab.dev/'.length)
  if (!path || /^https?:\/\//.test(path)) return href
  if (path.startsWith('../../files/') || path === '../../licenses.txt') return href
  let target
  if (path === '../README.md') target = 'docs/'
  else if (path.endsWith('.md')) target = route(path.slice(0, -3))
  else if (path === '../deploy/proxmox/') target = route('examples') + '#community-scripts'
  else if (Object.hasOwn(files, path.slice(3))) return source(path.slice(3))
  else throw new Error('Unmapped guide link ' + href)
  return root + target + (hash ? '#' + hash : '')
}

// Keep old bookmarks and verification links in published releases working.
for (const key of ['downloads', 'performance', 'compatibility', 'roadmap', 'support']) {
  const file = { downloads: 'SECURITY.md#verify-a-release', roadmap: 'CONTRIBUTING.md', support: 'docs/compatibility.md' }[key] ?? `docs/${key}.md`
  const url = 'https://github.com/Bochlab/waystone/blob/main/' + file
  mkdirSync(out + '/' + route(key), { recursive: true })
  writeFileSync(out + '/' + route(key) + 'index.html', `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="robots" content="noindex">
<meta http-equiv="refresh" content="0;url=${url}">
<title>Waystone on GitHub</title><a href="${url}">Continue to GitHub</a></html>`)
}

const movedLinks = (key, root) => Object.fromEntries(Object.entries(moved[key] ?? {})
  .map(([id, target]) => [id, /^(#|https:)/.test(target) ? target : root + target]))

const current = 'aria-current="page"'
function writePage(url, root, heading, description, body) {
  const api = url.startsWith('api/')
  mkdirSync(out + '/' + url, { recursive: true })
  writeFileSync(out + '/' + url + 'index.html', template('layout.html', {
    root, home: root, body, current: api ? '' : current, apiCurrent: api ? current : '', script: 'docs', skip: 'article',
    styles: `<link rel="stylesheet" href="${root}${asset('docs.css')}">`,
    title: escape(heading) + ' · Waystone', description: escape(description),
  }))
}

const groupIcons = {
  'Getting started': 'rocket', Installation: 'package', Administration: 'gear', Reference: 'book',
  Shortcuts: 'link', Providers: 'globe', 'Import and export': 'arrow-switch', Server: 'server',
}

function groupLinks(catalog, render) {
  return Object.entries(catalog).map(([name, entries]) => {
    const heading = icon(groupIcons[name]) + escape(name)
    const links = entries.map(render).join('')
    if (catalog !== groups) return `<section><h2>${heading}</h2>${links}</section>`
    return `<details data-group="${slug(name)}" open><summary>${heading}${icon('chevron-down')}</summary>${links}</details>`
  }).join('')
}

const search = []
for (const [index, [key, label]] of guides.entries()) {
  const root = key ? '../../' : '../'
  const url = route(key)
  const group = Object.keys(groups).find(name => groups[name].includes(guides[index]))
  const text = pages[key] ?? guide(`../docs/${key}.md`)
  const heading = text.match(/^# (.+)$/m)[1]
  const contents = []
  const markdown = new Marked({
    renderer: {
      html({ text }) { return escape(text) },
      heading({ depth, text, tokens }) {
        if (depth === 1) return ''
        const id = slug(text)
        contents.push(`<a href="#${id}" class="depth-${depth}">${escape(text)}</a>`)
        return `<h${depth} id="${id}"><a href="#${id}">${this.parser.parseInline(tokens)}</a></h${depth}>`
      },
      // Let long names wrap between their words instead of anywhere.
      codespan({ text }) { return `<code>${escape(text).replace(/(?<=\w)([_/])(?=\w|\{)/g, '$1<wbr>')}</code>` },
      code({ text, lang = 'text' }) {
        return code(text, lang)
      },
      link({ href, tokens }) {
        const dest = link(href, root)
        const download = dest.startsWith('../../files/') || dest === '../../licenses.txt'
        return `<a href="${escape(dest)}"${download ? ' download' : ''}>${this.parser.parseInline(tokens)}</a>`
      },
      image({ href, text }) {
        const name = basename(href)
        assert.ok(screenshots[name], 'Add screenshot dimensions for ' + name)
        const [width, height, direction, position] = screenshots[name]
        const src = root + name
        const image = `<img loading="lazy" width="${width}" height="${height}" src="${src}" alt="${escape(text)}">`
        if (!direction) return image
        return `<a class="browser-shot point-${direction}" style="--target:${position}%" href="${src}" target="_blank" rel="noreferrer" title="Open full-size screenshot in a new tab">${image}<span aria-hidden="true">${icon('arrow-' + direction)}</span></a>`
      },
    },
  })
  const tokens = markdown.lexer(text)
  for (const token of tokens) {
    if (token.type === 'heading') {
      search.push({ page: label, heading: token.text, url: url + (token.depth === 1 ? '' : '#' + slug(token.text)), text: '' })
    } else if (token.type !== 'space') {
      search.at(-1).text += token.raw.replace(/!?\[([^\]]*)\]\([^)]+\)/g, '$1').replace(/[\s*`|]+/g, ' ').trim() + ' '
    }
  }
  const content = markdown.parser(tokens)
    .replaceAll('<table>', '<div class="table"><table>').replaceAll('</table>', '</table></div>')
  const links = groupLinks(groups, ([id, text, glyph]) =>
    `<a href="${root}${route(id)}" ${id === key ? current : ''}>${icon(glyph)}${escape(text)}</a>`)
  const pager = [-1, 1].map(direction => {
    const other = guides[index + direction]
    if (!other) return ''
    return `<a href="${root}${route(other[0])}"><small>${direction < 0 ? '← Previous' : 'Next →'}</small>${other[1]}</a>`
  }).join('')
  const jump = contents.length < 4 ? '' : `<details class="jump">
    <summary>On this page</summary><nav aria-label="On this page">${contents.join('')}</nav>
  </details>`
  const body = template('guide.html', {
    links, group, heading: escape(heading), banner: key ? '' : 'landscape',
    content, pager, jump, contents: contents.join(''), moved: escape(JSON.stringify(movedLinks(key, root))),
  })
  writePage(url, root, heading, heading + ' · ' + label + ' for Waystone, a self-hosted browser shortcut manager.', body)
}

function method(verb) {
  return '<span class="method ' + verb + '">' + verb + '</span>'
}

function samples(op, variable) {
  const json = value => JSON.stringify(value, null, 2)
  const input = op.args ?? op.query ?? op.body ?? {}
  for (const key of op.required ?? []) assert.ok(key in input, `${op.title} example is missing ${key}`)
  for (const key of Object.keys(input)) assert.ok(op.fields[key], `${op.title} does not document ${key}`)
  if (op.tool) {
    return code(json(toolCall(op)), 'json', 'Request · JSON-RPC', 'Copy request') +
      code(json(op.response), 'json', 'Decoded result', 'Copy result')
  }
  const request = code(curl(op, variable), 'sh', 'Request · curl', 'Copy request')
  if (!op.response) return request
  return request + (op.public ? code(op.response, 'text', '200 · Text', 'Copy result')
    : code(json(op.response), 'json', '200 · JSON', 'Copy result'))
}

const definitions = entries => '<dl>' + entries.map(([name, text]) =>
  `<dt><code>${name}</code></dt><dd>${escape(text)}</dd>`).join('') + '</dl>'

function parameters(op, variable) {
  let html = ''
  if (op.path?.includes('{id}')) {
    html += `<h2>Path parameter</h2><p>Set <code>${variable}</code> to the <code>id</code> from the list response.</p>`
  }
  if (!Object.keys(op.fields ?? {}).length) return html
  const label = op.tool ? 'Arguments' : op.body ? 'JSON body' : 'Query parameters'
  const fields = Object.entries(op.fields).map(([name, [type, description]]) =>
    `<dt><code>${name}</code>${escape(type)}${op.required?.includes(name) ? '<strong>required</strong>' : ''}</dt><dd>${escape(description)}</dd>`)
  return html + `<h2>${label}</h2><dl>${fields.join('')}</dl>`
}

for (const catalog of [rest, mcp]) {
  const tools = catalog === mcp
  const section = tools ? 'MCP' : 'REST API'
  const base = tools ? 'api/mcp/' : 'api/'
  const route = op => op === catalog.Shortcuts[0] ? base : base + slug(op.title) + '/'
  for (const [group, entries] of Object.entries(catalog)) {
    for (const op of entries) {
      const url = route(op)
      const root = '../'.repeat(url.split('/').length - 1)
      const links = groupLinks(catalog, item =>
        `<a href="${root}${route(item)}" ${op === item ? current : ''}>${escape(item.title)}${method(item.method ?? 'MCP')}</a>`)
      const variable = idVariable(group)
      const setup = tools ? '#optional-mcp-server' : ''
      const [details, more] = tools ? ['#tools', 'Read MCP results'] :
        op.path === '/api/session' ? ['#browser-sessions', 'Browser sessions'] : ['#errors-and-limits', 'Errors and limits']
      const writes = tools ? /^(create|update|save|delete)_/.test(op.tool) : op.method !== 'GET' && op.path !== '/api/import/preview'
      const access = op.public ? 'No authentication required' :
        `<a href="${root}docs/api/${setup}">${tools ? 'Connect an MCP client' : 'Set up a token'}</a> · ${op.admin ? 'Administrator' : 'Any account'} · ${writes ? 'Read/write required' : 'Read-only allowed'}`
      const endpoint = `${method(op.method ?? 'MCP')}<code>${escape(op.tool ?? op.path)}</code>`
      const body = template('reference.html', {
        root, links, section, group, menu: tools ? 'Tools' : 'Endpoints',
        restCurrent: tools ? '' : current, mcpCurrent: tools ? current : '',
        heading: escape(op.title), endpoint, description: escape(op.description), access,
        parameters: parameters(op, variable), samples: samples(op, variable),
        resultLabel: tools ? 'Result' : op.response ? '200 OK' : '204 No Content', result: escape(op.result),
        returns: op.returns ? definitions(Object.entries(op.returns)) : '',
        details, more,
      })
      writePage(url, root, op.title + ' · ' + section, op.description, body)
      search.push({ url, page: tools ? 'MCP · ' + op.tool : op.method + ' ' + op.path, heading: op.title,
        text: [section, group, op.description, op.result, ...Object.keys(op.fields ?? {})].join(' ') })
    }
  }
}
writeFileSync(out + '/search.json', JSON.stringify(search))
