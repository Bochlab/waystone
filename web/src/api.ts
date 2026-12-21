import type { Shortcut } from './model'

export async function api<T = void>(path: string, method = 'GET', body?: unknown, signal?: AbortSignal): Promise<T> {
  const response = await fetch('/api/' + path, {
    method, signal,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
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
export async function loadShortcuts(signal: AbortSignal): Promise<Shortcut[]> {
  const limit = 500
  const items = new Map<string, Shortcut>()
  for (let offset = 0; ; offset += limit) {
    const page = await api<Shortcut[]>(`shortcuts?limit=${limit}&offset=${offset}`, 'GET', undefined, signal)
    for (const item of page) items.set(item.id, item)
    if (page.length < limit) return Array.from(items.values())
  }
}
