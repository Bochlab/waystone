import type { Shortcut } from './model'

interface Options { signal?: AbortSignal, account?: string }

export async function api<T = void>(path: string, method = 'GET', body?: unknown, { signal, account }: Options = {}): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (account) headers['X-Waystone-Account'] = account
  const response = await fetch('/api/' + path, {
    method, signal, headers,
    body: JSON.stringify(body),
  })
  if (!response.ok) {
    if (response.status === 401 && !['session', 'login', 'setup', 'password'].includes(path)) {
      window.location.replace('/')
    }
    const detail = await response.json().catch(() => ({}))
    throw new Error(detail.error || 'Request failed (' + response.status + ')')
  }
  return response.status === 204 ? undefined as T : response.json()
}

// The dashboard, filters and favorites share a local index across pages.
export async function loadShortcuts(options: Required<Options>): Promise<Shortcut[]> {
  const limit = 500
  const items = new Map<string, Shortcut>()
  let after = ''
  for (;;) {
    const cursor = after ? 'after=' + encodeURIComponent(after) : 'offset=0'
    const page = await api<Shortcut[]>(`shortcuts?limit=${limit}&${cursor}`, 'GET', undefined, options)
    for (const item of page) items.set(item.id, item)
    if (page.length < limit) return Array.from(items.values())
    if (page.at(-1)!.id === after) throw new Error('Directory changed. Reload the page.')
    after = page.at(-1)!.id
  }
}
