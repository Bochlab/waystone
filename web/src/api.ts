export async function api<T = void>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const response = await fetch('/api/' + path, {
    method,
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
