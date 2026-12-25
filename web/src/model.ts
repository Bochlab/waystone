export interface User {
  id: string
  username: string
  local: boolean
  admin: boolean
  owner: boolean
  suspended: boolean
}

export interface Session {
  setupRequired: boolean
  setupKeyRequired: boolean
  open: boolean
  anonymous: boolean
  sessionEnded?: boolean
  oidc: boolean
  oidcRedirectURI?: string
  mcp: boolean
  user: User | null
  directoryRevision?: string
  usageRevision?: string
}

export interface Provider {
  editVersion?: number
  id: string
  key: string
  name: string
  icon?: string
  template: string
  enabled: boolean
  uses: number
}

export const sourceNames = { docker: 'Docker', kubernetes: 'Kubernetes' }

export interface Shortcut {
  editVersion?: number
  id: string
  provider: string
  keyword: string
  name: string
  icon?: string
  url: string
  aliases: string[]
  category: string
  tags: string[]
  personal: boolean
  favorite: boolean
  uses: number
  source?: keyof typeof sourceNames
  stale?: boolean
}

export interface Resolution {
  match?: Pick<Shortcut, 'name' | 'keyword' | 'personal' | 'source'> & { alias?: string }
  fallback?: boolean
  url: string
  message: string
  suggestions: (Shortcut & { alias?: string })[]
  missingKeyword?: string
}

export const keywordPattern = '[a-z0-9][a-z0-9._\\-]{0,63}'
const resolutionPath = new RegExp('^/s/' + keywordPattern + '$')

export function searchPath(provider: string, query: string) {
  return '/s/' + encodeURIComponent(provider) + '?' + new URLSearchParams({ q: query })
}

// Rebuild a local route instead of navigating to untrusted return URLs.
export function loginReturn(next: string | null) {
  if (!next) return '/'
  const [path, query] = next.split(/\?(.*)/s)
  return resolutionPath.test(path) ? searchPath(path.slice(3), new URLSearchParams(query).get('q') ?? '') : '/'
}

// What to type in the address bar for a lookup path, such as "go photos". The link can
// come from anyone, so keep a long query from filling the sign-in page.
export function lookupCommand(path: string) {
  const [route, query] = path.split(/\?(.*)/s)
  if (!resolutionPath.test(route)) return ''
  const command = (route.slice(3) + ' ' + (new URLSearchParams(query).get('q') ?? '')).trim()
  const characters = Array.from(command)
  return characters.length > 80 ? characters.slice(0, 79).join('') + '…' : command
}

export function chromePolicy(origin: string, providers: Provider[]) {
  return {
    SiteSearchSettings: providers.filter(p => p.enabled).map(p => ({
      name: p.name, shortcut: p.key, url: origin + '/s/' + p.key + '?q={searchTerms}',
    })),
  }
}

export function commaList(value: string) {
  return [...new Set(value.split(',').map(s => s.trim()).filter(Boolean))]
}

export function matches(s: Shortcut, query: string) {
  const text = [s.provider, s.keyword, s.name, s.url, s.category, s.source, ...s.aliases, ...s.tags].join(' ').toLowerCase()
  return query.toLowerCase().split(/\s+/).every(word => text.includes(word))
}

export function parseCommand(command: string, providers: Provider[]) {
  const trimmed = command.trim()
  const [key, rest] = trimmed.split(/\s+(.+)/s)
  const provider = rest && providers.find(p => p.key === key.toLowerCase())
  return provider ? { provider: provider.key, q: rest } : { provider: 'go', q: trimmed }
}

export interface Catalog {
  revision?: string
  stale: boolean
  account: string
  shortcuts: Shortcut[]
  providers: Provider[]
  admin: boolean
  open: boolean
  refresh: (notice: string) => void
}

export function shortcutAction(item: Shortcut, admin: boolean) {
  if (item.source) return admin && item.stale ? 'remove' : undefined
  if (item.personal || admin) return 'edit'
}

export function launchBlock(item: Shortcut, catalog: Catalog) {
  if (item.stale) return 'Unavailable'
  if (!catalog.providers.some(p => p.enabled && p.key === item.provider)) return 'Provider disabled'
  if (!item.personal && catalog.shortcuts.some(s => s.personal && s.provider === item.provider &&
    (s.keyword === item.keyword || s.aliases.includes(item.keyword)))) return 'Personal shortcut takes priority'
}

export function exampleShortcut(catalog: Catalog, provider?: string) {
  const available = (s: Shortcut) => (!provider || s.provider === provider) && !launchBlock(s, catalog)
  return catalog.shortcuts.find(s => !requiredArguments(s) && available(s)) ?? catalog.shortcuts.find(available)
}

export function requiredArguments(item: Shortcut) {
  return Math.max(0, ...Array.from(item.url.matchAll(/\{([1-9q])\}/g), match => Number(match[1]) || 1))
}

export function exampleQuery(item: Shortcut) {
  const count = requiredArguments(item)
  return [item.keyword, ...['sample', 'project', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine'].slice(0, count)].join(' ')
}
