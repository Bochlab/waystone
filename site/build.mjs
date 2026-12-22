import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { pin, publishedVersion } from './stable.mjs'
import { hash } from 'node:crypto'
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { basename } from 'node:path'
import icons from '@primer/octicons'
import { renderMermaidSVG } from 'beautiful-mermaid'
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
const release = `https://github.com/Bochlab/waystone/releases/download/v${version}/`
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

function diagram(text, root) {
  const alt = text.match(/^\s*accDescr:\s*(.+)$/m)?.[1]
  assert.ok(alt, 'Add an accDescr to the Mermaid diagram')
  // Keep the SVG self-contained. The renderer normally imports a remote web font.
  const svg = renderMermaidSVG(text, {
    bg: '#080f28', fg: '#f5f8ff', surface: '#193575', border: '#94baff',
    line: '#a4bfff', accent: '#78f5ea', muted: '#e7eeff',
  }).replace(/@import [^\n]+/g, '').replace('</style>', read('diagram.css') + '</style>')
  const filename = 'diagram-' + hash('sha256', svg).slice(0, 10) + '.svg'
  writeFileSync(out + '/' + filename, svg)
  return `<img class="diagram" src="${root}${filename}" alt="${escape(alt)}">`
}

const palette = `<label class="palette">Window color
  <select id="palette">
    <option>Classic</option><option>Mako</option><option>Crimson</option>
    <option>Amethyst</option><option>Midnight</option><option>Gold</option>
  </select>
</label>`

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

// Keep the pointer in the margin, aligned with the native button at any width.
const browserShots = {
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
  ...Object.keys(browserShots).map(name => `../docs/assets/${name}`),
  ...['banner', 'browser', 'dashboard', 'discovery', 'icons', 'icons-modern', 'modern', 'new-keyword', 'providers', 'proxmox',
    'shortcut', 'suggestions', 'token'].map(name => `../docs/assets/${name}.webp`),
]) copyFileSync(file, out + '/' + basename(file))
copyFileSync('node_modules/@fontsource/jersey-10/files/jersey-10-latin-400-normal.woff2', out + '/jersey.woff2')
copyFileSync('node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2', out + '/inter.woff2')
writeFileSync(out + '/licenses.txt', read('../web/public/licenses.txt') +
  '\nGitHub Octicons\n' + read('node_modules/@primer/octicons/LICENSE') +
  '\nHighlight.js\n' + read('node_modules/highlight.js/LICENSE') +
  '\nBeautiful Mermaid\n' + read('node_modules/beautiful-mermaid/LICENSE') +
  '\nProxmox Community Scripts\n' + read('../deploy/proxmox/LICENSE'))

const proxmox = readme.match(/^bash -c .+proxmox\.sh.+$/m)[0]
assert.ok(guide('../docs/proxmox.md').includes(proxmox), 'Keep the Proxmox command consistent with the README')
const docker = readme.match(/^docker run .+$/m)[0]
assert.ok(docker.endsWith('ghcr.io/bochlab/waystone:' + version), 'Check the Docker quick install version')
assert.ok(proxmox.includes('/waystone/v' + version + '/deploy/'), 'Check the Proxmox quick install version')
const home = template('home.html', {
  palette, docker: highlight(docker, 'sh'), proxmox: highlight(proxmox, 'sh'),
})
writeFileSync(out + '/index.html', template('layout.html', {
  title: 'Waystone · Self-hosted browser shortcuts',
  description: 'Open your apps and search your favorite sites from the address bar. Waystone is a self-hosted shortcut manager in a single Go binary.',
  root: './', home: '', current: '', script: 'demo', styles: '', skip: 'main', body: home,
}))

// Only the listed guides and sample files belong in the public site.
const groups = {
  'Getting started': [
    ['', 'Quick start', 'rocket'],
    ['browser', 'Browser setup', 'browser'],
    ['shortcuts', 'Shortcuts & providers', 'link'],
    ['downloads', 'Downloads', 'download'],
    ['support', 'Release support', 'shield'],
  ],
  Hosting: [
    ['deployment', 'Install and upgrade', 'package'],
    ['proxmox', 'Proxmox VE', 'server'],
    ['kubernetes', 'Kubernetes', 'stack'],
    ['discovery', 'Automatic discovery', 'broadcast'],
    ['sso', 'Single sign-on', 'lock'],
    ['backup', 'Backup and restore', 'database'],
    ['performance', 'Redirect performance', 'pulse'],
  ],
  Reference: [
    ['api', 'API and MCP', 'terminal'],
    ['compatibility', 'Compatibility', 'versions'],
    ['roadmap', 'Principles and roadmap', 'milestone'],
    ['authentik', 'Authentik setup', 'key'],
    ['examples', 'Example files', 'file-code'],
    ['license', 'License and credits', 'law'],
  ],
}
const guides = Object.values(groups).flat()
const files = [
  'compose.yaml', 'deploy/proxmox.sh', 'deploy/install.sh', 'deploy/update.sh', 'deploy/systemd/waystone.service',
  ...['ingress.values', 'keycloak.values', 'authentik.values', 'authentik-blueprint', 'authentik-provider.values',
    'argocd', 'cilium', 'cilium.values', 'cloudnativepg',
    'cloudnativepg.values', 'discovery.values', 'docker-discovery', 'infisical', 'longhorn.values', 'talos'].map(name => `deploy/examples/${name}.yaml`),
  'go.mod',
]
const helperFiles = ['ct/waystone.sh', 'install/waystone-install.sh', 'json/waystone.json']
for (const file of [...files, ...helperFiles.map(path => 'deploy/proxmox/' + path)]) {
  const content = stable
    ? execFileSync('git', ['show', `refs/tags/v${version}:${file}`])
    : read('../' + file)
  writeFileSync(out + '/files/' + basename(file), content)
}

assert.ok(read(out + '/files/compose.yaml').includes('ghcr.io/bochlab/waystone:' + version + '}'), 'Check the Compose image version')

const pages = {
  '': '# Waystone docs\n\n' + readme.slice(readme.indexOf('## Quick start'), readme.indexOf('## Add links from scripts'))
    .replaceAll('](docs/', ']('),
  downloads: template('downloads.md.in', { release, version }),
  license: `# License and credits

## MIT license

${read('../LICENSE').replaceAll(/([^\n])\n(?=[^\n])/g, '$1 ')}

## Credits

Waystone uses window styling adapted from Materia UI and a button adapted from shadcn/ui. The interface uses Jersey 10 and Inter. The documentation site uses GitHub Octicons, Highlight.js and Beautiful Mermaid.

The [icon picker](shortcuts.md#choose-an-icon) includes application logos from Dashboard Icons, Simple Icons, Community Scripts, Walmart and Wikimedia Commons, and generic icons from Lucide. Trademarks belong to their respective owners.

The [browser guide](browser.md) includes instructional screenshots of Google Chrome, Microsoft Edge and Mozilla Firefox. These belong to their respective owners.

[Download the full license notices](../../licenses.txt) for these projects, bundled dependencies and the Proxmox VE helper.`,
  examples: `# Example files

Copy a sample or save it with its original filename. Replace the example domains, identifiers and Secret names before use. See the [installation guide](deployment.md), [Kubernetes examples](kubernetes.md) and [Debian instructions](proxmox.md).

${files.map(file => `## ${basename(file)}

[Download ${basename(file)}](../../files/${basename(file)})

~~~${file.split('.').pop()}
${read(out + '/files/' + basename(file)).trimEnd()}
~~~`).join('\n\n')}

## Community Scripts

The [Proxmox launcher](#proxmox-sh) runs the Community Scripts wizard using these files from Bochlab. Start with the [host command](proxmox.md#quick-install).

${helperFiles.map(file => `[${file}](../../files/${basename(file)})`).join(' · ')} · [License](license.md#credits)`,
}

const route = key => key ? `docs/${key}/` : 'docs/'
function link(href, root) {
  const [path, hash = ''] = href.split('#')
  if (path === 'https://github.com/Bochlab/waystone/releases/latest') return root + route('downloads')
  if (!path || /^https?:\/\//.test(path)) return href
  if (path.startsWith('../../files/') || path === '../../licenses.txt') return href
  let target
  if (path === '../README.md') target = 'docs/'
  else if (path.endsWith('.md')) target = route(path.slice(0, -3))
  else if (path === '../deploy/examples') target = route('examples')
  else if (path === '../deploy/proxmox/') target = route('examples') + '#community-scripts'
  else if (path.startsWith('../') && files.includes(path.slice(3))) target = route('examples') + '#' + slug(basename(path))
  else throw new Error('Unmapped guide link ' + href)
  return root + target + (hash ? '#' + hash : '')
}

const search = []
for (const [index, [key, label]] of guides.entries()) {
  const root = key ? '../../' : '../'
  const url = route(key)
  const group = Object.keys(groups).find(name => groups[name].includes(guides[index]))
  const source = pages[key] ?? guide(`../docs/${key}.md`)
  const heading = source.match(/^# (.+)$/m)[1]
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
      code({ text, lang = 'text' }) {
        if (lang === 'mermaid') return diagram(text, root)
        const glyph = lang === 'sh' || lang === 'powershell' ? 'terminal' : 'file-code'
        return `<div class="code"><div><span>${icon(glyph)}${escape(languages[lang] || lang)}</span><button data-copy aria-live="polite">Copy</button></div><pre><code>${highlight(text, lang)}</code></pre></div>`
      },
      link({ href, tokens }) {
        const dest = link(href, root)
        const download = dest.startsWith(release) || dest.startsWith('../../files/') || dest === '../../licenses.txt'
        return `<a href="${escape(dest)}"${download ? ' download' : ''}>${this.parser.parseInline(tokens)}</a>`
      },
      image({ href, text }) {
        const shot = browserShots[basename(href)]
        if (shot) {
          const [width, height, direction, position] = shot
          const src = root + basename(href)
          return `<a class="browser-shot point-${direction}" style="--target:${position}%" href="${src}" target="_blank" rel="noreferrer" title="Open full-size screenshot in a new tab"><img loading="lazy" width="${width}" height="${height}" src="${src}" alt="${escape(text)}"><span aria-hidden="true">${icon('arrow-' + direction)}</span></a>`
        }
        assert.match(href, /^assets\/[\w-]+\.webp$/)
        return `<img loading="lazy" src="${root}${basename(href)}" alt="${escape(text)}">`
      },
    },
  })
  const tokens = markdown.lexer(source)
  for (const token of tokens) {
    if (token.type === 'heading') {
      search.push({ page: label, heading: token.text, url: url + (token.depth === 1 ? '' : '#' + slug(token.text)), text: '' })
    } else if (token.type !== 'space' && key !== 'examples') {
      if (token.lang === 'mermaid') continue
      search.at(-1).text += token.raw.replace(/!?\[([^\]]*)\]\([^)]+\)/g, '$1').replace(/[\s*`|]+/g, ' ').trim() + ' '
    }
  }
  const content = markdown.parser(tokens)
    .replaceAll('<table>', '<div class="table"><table>').replaceAll('</table>', '</table></div>')
  const links = Object.entries(groups).map(([name, entries]) => `<p class="kicker">${name}</p>` +
    entries.map(([id, text, glyph]) =>
      `<a href="${root}${route(id)}"${id === key ? ' aria-current="page"' : ''}>${icon(glyph)}${escape(text)}</a>`).join('')).join('')
  const pager = [-1, 1].map(direction => {
    const other = guides[index + direction]
    if (!other) return ''
    return `<a href="${root}${route(other[0])}"><small>${direction < 0 ? '← Previous' : 'Next →'}</small>${other[1]}</a>`
  }).join('')
  const jump = contents.length < 4 ? '' : `<details class="jump">
    <summary>On this page</summary><nav aria-label="On this page">${contents.join('')}</nav>
  </details>`
  const body = template('guide.html', {
    palette, links, group, heading: escape(heading), banner: key ? '' : 'landscape',
    content, pager, jump, contents: contents.join(''),
  })
  mkdirSync(out + '/' + url, { recursive: true })
  writeFileSync(out + '/' + url + 'index.html', template('layout.html', {
    root, home: root, body, current: 'aria-current="page"', script: 'docs', skip: 'article',
    styles: `<link rel="stylesheet" href="${root}${asset('docs.css')}">`,
    title: escape(heading) + ' · Waystone', description: escape(heading + ' · ' + label + ' for Waystone, a self-hosted browser shortcut manager.'),
  }))
}
writeFileSync(out + '/search.json', JSON.stringify(search))
