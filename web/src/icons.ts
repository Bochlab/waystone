import catalog from '../../internal/catalog/icons.json' with { type: 'json' }

interface Icon {
  name: string
  aliases?: string[]
  hosts?: string[]
}

export interface IconInput {
  name: string
  icon?: string
  keyword?: string
  aliases?: string[]
  url?: string
  key?: string
  template?: string
}

export const icons: Record<string, Icon> = catalog
const names = new Map<string, string>()
const hosts = new Map<string, string>()

function normalize(text: string) {
  return text.toLowerCase().replace(/[\s_-]+/g, '')
}

for (const [id, entry] of Object.entries(icons)) {
  if (id.startsWith('generic-')) continue
  for (const name of [id, entry.name, ...(entry.aliases ?? [])]) names.set(normalize(name), id)
  for (const host of entry.hosts ?? []) hosts.set(host, id)
}

function fromHost(value: string) {
  if (!value) return
  let url: URL
  try { url = new URL(value) } catch { return }
  if (!['https:', 'http:'].includes(url.protocol)) return
  const host = url.hostname.replace(/^www\./, '').replace(/\.$/, '')
  const known = hosts.get(host.replace(/^[a-z-]+\.(?=wiki(pedia|tionary)\.org$)/, ''))
  if (known) return known
  // Self-hosted apps often use a subdomain. Ignore paths, queries and parent domains.
  const id = names.get(normalize(host.split('.')[0]))
  if (id && (!icons[id].hosts || ['docker', 'gitlab', 'plex'].includes(id))) return id
}

const generic = [
  ['code', /\b(?:github|gitlab|code|npm|source|stack overflow|pypi)\b/],
  ['photos', /\b(?:photos?|immich|images?|gallery)\b/],
  ['monitoring', /\b(?:grafana|metrics?|monitor(ing)?|status)\b/],
  ['music', /\b(?:music|audio|spotify|soundcloud)\b/],
  ['video', /\b(?:videos?|media|youtube|plex|jellyfin|imdb|netflix|twitch)\b/],
  ['containers', /\b(?:docker|kube(rnetes)?|argo|containers?|artifact hub)\b/],
  ['maps', /\b(?:maps?|openstreetmap)\b/],
  ['messages', /\b(?:reddit|news|facebook|linkedin|pinterest|chat)\b/],
  ['books', /\b(?:wiki|docs?|books?|manual|goodreads|scholar)\b/],
  ['shopping', /\b(?:amazon|ebay|etsy|walmart|aliexpress|shopping)\b/],
  ['games', /\b(?:steam|games?)\b/],
  ['mail', /\b(?:mail|email)\b/],
  ['storage', /\b(?:nas|storage|synology|drive|files?)\b/],
  ['cloud', /\bcloud\b/],
  ['keys', /\b(?:auth|login|vault|passwords?)\b/],
  ['security', /\b(?:firewall|security|shield)\b/],
  ['database', /\b(?:database|sql)\b/],
  ['server', /\b(?:lab|proxmox|servers?)\b/],
] as const

export function suggestions(item: IconInput) {
  const keyword = item.keyword ?? item.key ?? ''
  const matches = new Set<string>()
  for (const value of [item.name, keyword, ...(item.aliases ?? [])]) {
    const id = names.get(normalize(value))
    if (id && value.trim().length > 1) matches.add(id)
  }
  const host = fromHost(item.url ?? item.template ?? '')
  if (host) matches.add(host)
  const text = (keyword + ' ' + item.name).toLowerCase().replace(/[_-]/g, ' ')
  const fallback = generic.find(([, pattern]) => pattern.test(text))
  if (fallback) matches.add('generic-' + fallback[0])
  if (!matches.size) matches.add('generic-globe')
  return [...matches]
}

export function resolveIcon(item: IconInput) {
  return item.icon && Object.hasOwn(icons, item.icon) ? item.icon : suggestions(item)[0]
}

export function searchIcons(query: string) {
  const term = normalize(query)
  const ids = Object.keys(icons)
  const exact = names.get(term) ?? ids.find(id => normalize(icons[id].name) === term)
  const matches = ids.filter(id => {
    const { name, aliases = [] } = icons[id]
    return id !== exact && [name, id, ...aliases].some(value => normalize(value).includes(term))
  })
  return exact ? [exact, ...matches] : matches
}
