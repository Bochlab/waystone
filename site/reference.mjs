// Samples use only fictional directory data. A tool and its REST counterpart
// share the fields, examples and result wherever their contracts agree.
const photo = { provider: 'go', keyword: 'photos', name: 'Immich', url: 'https://photos.example.com/', icon: 'immich', personal: true }
const shortcut = { id: 'demo-link', editVersion: 1, ...photo, aliases: [], category: '', tags: [], favorite: false, uses: 0 }
const github = { key: 'git', name: 'GitHub', template: 'https://github.com/search?q={q}', enabled: true }
const provider = { id: 'demo-provider', editVersion: 1, ...github, uses: 0 }
const transfer = { version: 2, providers: [], shortcuts: [{ ...photo, aliases: [], category: '', tags: [], favorite: false, uses: 0 }] }

const pagination = {
  limit: ['integer', '1–500 results per page. The default is 500.'],
  offset: ['integer', 'Skip this many matches. Starts at zero.'],
}
const search = ['string', 'Match all words in any order across names, URLs, aliases and other metadata.']
const query = ['string', 'Keyword followed by any arguments, up to 4,096 bytes.']
const icon = ['string', 'Bundled icon ID. Omit to keep the current choice or send "" for automatic matching.']
const editVersion = ['integer', 'Send the value from the last read to reject a stale update. Omission allows unconditional replacement.']
const name = ['string', 'Display name, 1–120 bytes.']
const shortcutFields = {
  provider: ['string', 'Existing provider key, such as go.'],
  keyword: ['string', 'Up to 64 ASCII letters, digits, dots, underscores or hyphens. Start with a letter or digit. Saved lowercase.'],
  name,
  url: ['string', 'HTTP(S) URL up to 4,096 bytes. Place {q} or {1} through {9} after the host for arguments.'],
  personal: ['boolean', 'Use true for a private link. Only administrators can write shared shortcuts.'],
  icon,
  aliases: ['string[]', 'Up to 20 other distinct keywords.'],
  tags: ['string[]', 'Up to 20 tags of at most 64 bytes each.'],
  category: ['string', 'Group name, up to 64 bytes.'],
  favorite: ['boolean', 'Pin this link for the current account.'],
}
const restShortcut = {
  fields: { ...shortcutFields, provider: ['string', 'Existing provider key. Defaults to go.'],
    personal: ['boolean', 'Defaults to true for regular users and false for administrators. Set explicitly to preserve visibility.'] },
  required: ['keyword', 'name', 'url'], body: photo,
}
const providerFields = {
  key: ['string', 'Unique browser keyword. Use the same format as a shortcut keyword. The default key go is permanent.'],
  name,
  template: ['string', 'Leave empty for local suggestions. An HTTP(S) template with {q} after the host sends unmatched searches to that site.'],
  enabled: ['boolean', 'Allow lookups through this provider.'],
  icon,
}
const restProvider = {
  admin: true, fields: { ...providerFields, enabled: ['boolean', 'Allow lookups. Defaults to true.'] },
  required: ['key', 'name'], body: github, response: provider,
}
const page = {
  title: 'List shortcuts', description: 'Find shared shortcuts and your own personal links, ordered by provider and keyword.',
  result: 'An array of visible shortcuts. For equal keywords your personal link comes first.', response: [shortcut],
}
const resolve = {
  title: 'Resolve shortcut', description: 'Preview a destination without opening it or counting a visit.',
  result: 'A URL on a hit. A local miss can include suggestions and missingKeyword for a signed-in user. Open each suggestion using its alias when present, otherwise its keyword.',
  response: { url: photo.url, match: { name: photo.name, keyword: photo.keyword, personal: true }, suggestions: [], message: '' },
}
const limit = ['integer', 'Suggestion limit, 1–50. Defaults to 5.']
const create = {
  title: 'Create shortcut', description: 'Save a shortcut with a unique keyword and aliases within the provider and scope. Omit the ID when creating it.',
  result: 'The saved shortcut with its new ID. A keyword conflict leaves the directory unchanged.', response: shortcut,
}
const editedPhoto = { ...photo, editVersion: shortcut.editVersion }
const update = {
  title: 'Update shortcut', description: 'Replace a shortcut you can edit. Include all values to keep. Omitted optional fields reset except icon.',
  result: 'The saved shortcut with the same ID and visit count.', response: { ...shortcut, editVersion: 3 },
}
const icons = {
  title: 'List icons', description: 'Find local icon IDs for shortcuts and providers. Choose an exact ID or use automatic matching.',
  result: 'An object keyed by icon ID. This example shows two entries.', response: { immich: { name: 'Immich' }, 'generic-server': { name: 'Server' } },
}
const providers = {
  title: 'List providers', description: 'Look up provider keys before creating shortcuts or resolving a query.',
  result: 'All providers, including disabled entries.', response: [{ id: 'go', editVersion: 1, key: 'go', name: 'Waystone', template: '', enabled: true, uses: 0 }],
}
const removeProvider = {
  title: 'Delete provider', description: 'Remove an empty provider. Move its shortcuts first. The default go provider cannot be deleted.', admin: true,
}
const download = {
  method: 'GET', query: { version: 2 },
  fields: { version: ['integer', 'Use 2 to keep icon choices. Defaults to version 1.'], format: ['string', 'json (default) or yaml.'],
    parts: ['boolean', 'Use true to receive an ordered JSON array of file strings. Wait for all parts.'] },
  result: 'One file or a complete set of parts. Keep exports private.', response: transfer,
}
const file = {
  fields: { data: ['string', 'Complete JSON or YAML file as text. The encoded request must fit in 1 MiB.'] },
  required: ['data'], body: { data: JSON.stringify(transfer) }, response: { providers: 0, shortcuts: 1 },
}
const lookup = { hits: 1, misses: 0, errors: 0, latency: [1, 0, 0, 0, 0, 0] }

export const rest = {
  Shortcuts: [
    { ...page, method: 'GET', path: '/api/shortcuts', query: { q: 'photos', limit: 10 },
      fields: { q: search, ...pagination, after: ['string', 'Last ID from an unfiltered page. Omit q and offset. Restart on 409.'] } },
    { ...resolve, method: 'GET', path: '/api/resolve', query: { provider: 'go', q: 'photos' },
      fields: { provider: shortcutFields.provider, q: query, limit }, required: ['provider'] },
    { ...create, method: 'POST', path: '/api/shortcuts', ...restShortcut },
    { ...update, method: 'PUT', path: '/api/shortcuts/{id}', ...restShortcut,
      fields: { ...restShortcut.fields, editVersion }, body: editedPhoto },
    { title: 'Set favorite', method: 'PUT', path: '/api/shortcuts/{id}/favorite',
      description: 'Pin or unpin a visible shortcut for your account, including a shared or discovered link.',
      fields: { favorite: ['boolean', 'Send true to pin. False or an omitted field unpins the link.'] }, body: { favorite: true }, result: 'Favorite updated. No response body.' },
    { title: 'Delete shortcut', method: 'DELETE', path: '/api/shortcuts/{id}',
      description: 'Delete a personal link you own. Administrators can also delete shared and stale discovered links.',
      result: 'Shortcut removed. No response body.' },
    { title: 'Get usage', method: 'GET', path: '/api/usage',
      description: 'Refresh visit counts when only usageRevision changes. Recheck the account and directoryRevision afterward.',
      result: 'Nonzero counts by visible shortcut and provider ID. Missing IDs have zero uses.',
      response: { providers: { go: 8 }, shortcuts: { 'demo-link': 3 } } },
    { ...icons, method: 'GET', path: '/api/icons' },
  ],
  Providers: [
    { ...providers, method: 'GET', path: '/api/providers' },
    { title: 'Create provider', method: 'POST', path: '/api/providers', ...restProvider,
      description: 'Add a search provider. Register its key in the browser to start using it.',
      result: 'The new provider and its ID.' },
    { title: 'Update provider', method: 'PUT', path: '/api/providers/{id}', ...restProvider,
      fields: { ...restProvider.fields, editVersion }, body: { ...github, editVersion: 1 }, response: { ...provider, editVersion: 2 },
      description: 'Replace a provider. Include the template and enabled state to keep them. A renamed key needs a new browser setup.',
      result: 'The saved provider with its existing ID.' },
    { ...removeProvider, method: 'DELETE', path: '/api/providers/{id}', result: 'Provider removed. No response body.' },
  ],
  'Import and export': [
    { ...download, title: 'Export directory', path: '/api/export',
      description: 'Download your personal links. Administrators also receive providers and shared shortcuts. Discovered links stay with their source.' },
    { ...download, title: 'Export personal shortcuts', path: '/api/export/personal',
      description: 'Download only your personal shortcuts, even as an administrator. Create target providers before importing.' },
    { ...file, title: 'Preview import', method: 'POST', path: '/api/import/preview',
      description: 'Check one file without saving it. Always use this dedicated path for previews.',
      result: 'Counts of providers and shortcuts or the first conflict.' },
    { ...file, title: 'Import directory', method: 'POST', path: '/api/import',
      description: 'Write one file after a successful preview. Each file commits separately. Import split files in order.',
      result: 'Counts of imported entries. If a check fails, the whole file is rejected.' },
  ],
  Server: [
    { title: 'Get session', method: 'GET', path: '/api/session', description: 'Check the current account and available features. Account and token management require a browser session.',
      result: 'Session flags and user details. Signed-out visitors receive a null user.',
      response: { setupRequired: false, setupKeyRequired: false, open: false, anonymous: false, oidc: false, mcp: true,
        user: { id: 'demo-user', username: 'alex', admin: false, owner: false, local: true, suspended: false },
        directoryRevision: 'example-directory', usageRevision: 'example-usage' } },
    { title: 'Check discovery', method: 'GET', path: '/api/discovery', admin: true,
      description: 'Check the last Docker or Kubernetes sync. Failed polls preserve the last complete snapshot.',
      result: 'One status per configured source or an empty array if disabled.',
      response: [{ source: 'docker', status: 'ok', count: 3, skipped: 1, details: [{ identifier: 'photos-1', reason: 'Missing or invalid destination' }], lastSync: '2026-04-15T12:00:00Z' }] },
    { title: 'Sync discovery', method: 'POST', path: '/api/discovery/sync', admin: true, body: {}, fields: {},
      description: 'Check Docker and Kubernetes now instead of waiting for the next minute. Requires a read/write token.',
      result: 'The same list as Check discovery, after the sync. A failed source has the status error. Returns 409 if another sync does not finish within ten seconds.',
      response: [{ source: 'docker', status: 'ok', count: 3, skipped: 0, lastSync: '2026-04-15T12:00:00Z' }] },
    { title: 'Get diagnostics', method: 'GET', path: '/api/diagnostics', admin: true,
      description: 'Collect a support summary without directory contents or account names. Unavailable in open mode.',
      result: 'A short summary of version, database readiness, sign-in and integrations.',
      response: { summary: 'Waystone dev\nDatabase SQLite (ready)\nLocal sign-in true\nOpenID Connect false\nAnonymous resolution false\nMCP true\nDiscovery disabled' } },
    { title: 'Get metrics', method: 'GET', path: '/api/metrics', admin: true,
      description: 'Set WAYSTONE_METRICS=true and restart to enable this endpoint. Disabled servers return 404. Open mode is excluded.',
      result: 'Process totals since startup. Each latency bucket has an inclusive upper bound except the last.',
      response: { navigation: lookup, preview: lookup, boundsMs: [5, 15, 25, 30, 100], counterFailures: 0,
        database: { limit: 5, open: 2, inUse: 0, waits: 0, waitMs: 0 }, discovery: [] } },
    { title: 'Check health', method: 'GET', path: '/healthz', public: true,
      description: 'Check whether the Waystone process responds.', result: 'Plain text on success.', response: 'ok' },
    { title: 'Check readiness', method: 'GET', path: '/readyz', public: true,
      description: 'Check whether Waystone can reach the database.', result: 'Plain text on success, or 503 if the database is unavailable.', response: 'ok' },
  ],
}

const id = ['string', 'Existing ID from the list response.']
const write = { fields: shortcutFields, required: ['provider', 'keyword', 'name', 'url', 'personal'], args: photo }
export const mcp = {
  Shortcuts: [
    { ...page, tool: 'list_shortcuts', fields: pagination, args: { limit: 10 } },
    { ...page, title: 'Search shortcuts', tool: 'search_shortcuts', description: 'Search the shortcuts visible to this account.',
      fields: { query: search, ...pagination }, required: ['query'], args: { query: 'photos' } },
    { ...resolve, tool: 'resolve_shortcut', fields: { provider: shortcutFields.provider, query, limit }, required: ['provider', 'query'], args: { provider: 'go', query: 'photos' } },
    { ...create, ...write, tool: 'create_shortcut' },
    { ...update, tool: 'update_shortcut', fields: { id, editVersion, ...shortcutFields }, required: ['id', ...write.required], args: { id: shortcut.id, ...editedPhoto } },
    { ...icons, tool: 'list_icons' },
  ],
  Providers: [
    { ...providers, tool: 'list_providers' },
    { title: 'Save provider', tool: 'save_provider', admin: true, description: 'Create a provider or replace an existing one by ID.',
      fields: { id: ['string', 'Omit to create. Supply the existing ID to update.'], editVersion, ...providerFields },
      required: ['key', 'name', 'template', 'enabled'], args: github, result: 'The saved provider and its ID.', response: provider },
    { ...removeProvider, tool: 'delete_provider', fields: { id }, required: ['id'], args: { id: provider.id }, result: 'Confirms removal.', response: 'Deleted' },
  ],
}

export const idVariable = group => group === 'Providers' ? 'PROVIDER_ID' : 'SHORTCUT_ID'

// The site shows these requests and e2e/reference.spec.ts runs them, so a published
// example cannot drift from the server.
export function curl(op, variable) {
  const lines = ['curl -fsS ' + (op.query ? '-G ' : '') + '"$WAYSTONE_URL' + op.path.replace('{id}', '$' + variable) + '"']
  if (!op.public) lines.push('-H "Authorization: Bearer $WAYSTONE_TOKEN"')
  for (const [key, value] of Object.entries(op.query ?? {})) lines.push(`--data-urlencode '${key}=${value}'`)
  if (op.method === 'DELETE' || op.method === 'PUT') lines.push('-X ' + op.method)
  if (op.body) lines.push("--json '" + JSON.stringify(op.body, null, 2) + "'")
  return lines.join(' \\\n  ')
}

export function toolCall(op) {
  return { jsonrpc: '2.0', id: 1, method: 'tools/call', params: { name: op.tool, arguments: op.args ?? {} } }
}
