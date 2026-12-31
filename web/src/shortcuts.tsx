import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import {
  ArrowRight, ArrowUpRight, ChartNoAxesColumn, Link2, LockKeyhole, Monitor, Pencil,
  Plus, Radar, Search, Star, Trash2, Users,
} from 'lucide-react'
import { NameField, SiteIcon } from './icon-picker'
import { api } from './api'
import { read, save } from './preferences'
import { commaList, parseCommand, exampleQuery, exampleShortcut, launchBlock, keywordPattern, matches, requiredArguments, searchPath, shortcutAction, sourceNames,
  type Catalog, type Resolution, type Session, type Shortcut } from './model'
import { Alert, Brand, Button, Confirm, Dialog, Form, keepListFocus } from './ui'

type Draft = Pick<Shortcut, 'provider' | 'keyword'>

function ShortcutEditor({ shortcut, catalog, close, favorite, created }: {
  shortcut: Shortcut | Draft
  catalog: Catalog
  close: () => void
  favorite: boolean
  created: (id: string) => void
}) {
  const item = 'id' in shortcut ? shortcut : undefined
  const [remove, setRemove] = useState(false)
  const [provider, setProvider] = useState(shortcut.provider)
  const [keyword, setKeyword] = useState(shortcut.keyword)
  const [aliases, setAliases] = useState(item?.aliases.join(', ') ?? '')
  const [keep, setKeep] = useState(true)
  const [url, setUrl] = useState(item?.url ?? '')
  const [personal, setPersonal] = useState(item?.personal ?? !catalog.admin)
  const shared = personal && catalog.shortcuts.some(s => !s.personal && !s.stale && s.provider === provider && s.id !== item?.id &&
    (s.keyword === keyword || s.aliases.includes(keyword)))
  const previous = item && item.provider === provider && keyword && keyword !== item.keyword ? item.keyword : ''
  const aliasList = commaList(aliases.toLowerCase()).filter(alias => !previous || alias !== keyword)
  const offerAlias = previous && !aliasList.includes(previous)
  if (offerAlias && keep) aliasList.push(previous)
  const lineTags = item?.tags.some(tag => tag.includes(','))
  const path = item ? 'shortcuts/' + item.id : 'shortcuts'
  return <Dialog title={item ? 'Edit shortcut' : 'New shortcut'} close={close}>
    <Form onSave={async data => {
      const saved = await api<Shortcut>(path, item ? 'PUT' : 'POST', {
        editVersion: item?.editVersion, provider, keyword, name: String(data.get('name')).trim(), url: url.trim(),
        aliases: aliasList,
        icon: data.get('icon'),
        category: String(data.get('category')).trim(),
        tags: String(data.get('tags')).split(lineTags ? '\n' : ',').map(t => t.trim()).filter(Boolean),
        personal, favorite: data.has('favorite'),
      }, { account: catalog.account })
      if (!item) created(saved.id)
      catalog.refresh(item ? 'Shortcut updated' : 'Shortcut created')
      close()
    }}>
      <div className="fields">
        <label>Provider
          <select name="provider" value={provider} onChange={e => setProvider(e.target.value)}>
            {catalog.providers.map(p => <option value={p.key} key={p.id}>{p.key} · {p.name}{!p.enabled && ' (disabled)'}</option>)}
          </select>
        </label>
        <label>Keyword
          <input name="keyword" data-focus required pattern={keywordPattern} value={keyword} maxLength={64} autoCapitalize="none"
            onChange={e => setKeyword(e.target.value.toLowerCase())} placeholder="photos"
            title="Start with a letter or number. Use lowercase letters, numbers, dots, underscores or hyphens." />
        </label>
      </div>
      <NameField item={{ name: item?.name ?? '', icon: item?.icon, keyword, url, aliases: aliasList }} placeholder="Immich" />
      <div>
        <label>Destination URL
          <input type="url" name="url" required pattern="https?://.+" maxLength={4096} autoCapitalize="none" spellCheck={false}
            value={url} onChange={e => setUrl(e.target.value)} placeholder="https://photos.example.com" />
        </label>
        <details>
          <summary>URL parameters</summary>
          <p>Use <code>{'{q}'}</code> for all words after your keyword, or <code>{'{1}'}</code> through <code>{'{9}'}</code> for individual words.</p>
          <p><code>https://github.com/{'{1}/{2}'}</code> opens a repository with <kbd>{provider} {keyword || 'repo'} tailscale golink</kbd>.</p>
        </details>
      </div>
      <label>Aliases<input name="aliases" value={aliases} onChange={e => setAliases(e.target.value)} placeholder="pics, gallery" autoCapitalize="none" /></label>
      {offerAlias && <label className="choice">
        <input type="checkbox" checked={keep} onChange={e => setKeep(e.target.checked)} />
        <span>Keep {previous} as an alias
          {catalog.providers.find(p => p.key === provider)?.template &&
            <small>Without this alias, an unmatched {provider} {previous} command and its arguments go to the provider’s external search URL.</small>}
        </span>
      </label>}
      <div className="fields">
        <label>Category<input name="category" maxLength={64} defaultValue={item?.category} placeholder="Media" list="categories" />
          <datalist id="categories">{[...new Set(catalog.shortcuts.map(s => s.category).filter(Boolean))].map(name =>
            <option key={name} value={name} />)}</datalist>
        </label>
        <label>Tags{lineTags
          ? <><textarea name="tags" defaultValue={item?.tags.join('\n')} /><small>One tag per line</small></>
          : <input name="tags" defaultValue={item?.tags.join(', ')} placeholder="home, family" />}</label>
      </div>
      <div className="flex flex-wrap gap-x-6 gap-y-2">
        {catalog.admin ? <label className="choice"><input type="checkbox" checked={personal} onChange={e => setPersonal(e.target.checked)} />Personal</label>
          : <span className="inline-flex gap-2 items-center"><LockKeyhole /> Personal</span>}
        <label className="choice"><input type="checkbox" name="favorite" defaultChecked={item?.favorite ?? favorite} />Favorite</label>
      </div>
      {!personal && <small>This shortcut will be shared with everyone who can use Waystone.</small>}
      {personal && catalog.open && <small>Everyone shares the same account in open mode. Enable sign-in to keep personal shortcuts private.</small>}
      {shared && <small>This personal keyword takes priority over the shared shortcut for your account.</small>}
      <div className="actions">
        {item && <Button variant="ghost" className="danger mr-auto" aria-label="Delete shortcut" title="Delete shortcut" onClick={() => setRemove(true)}><Trash2 /></Button>}
        <Button variant="outline" onClick={close}>Cancel</Button>
        <Button type="submit">{item ? 'Save changes' : 'Create shortcut'}</Button>
      </div>
    </Form>
    {remove && item && <Confirm title="Delete shortcut?" close={() => setRemove(false)}
      message={'This permanently removes ' + item.provider + ' ' + item.keyword + ' and its aliases.'}
      action={async () => {
        await api(path, 'DELETE', undefined, { account: catalog.account })
        catalog.refresh('Shortcut deleted')
        close()
      }} />}
  </Dialog>
}

function Launch({ item, keyword = item.keyword, children, className = '', reason, args = '' }: {
  item: Shortcut
  keyword?: string
  children: ReactNode
  className?: string
  reason?: string
  args?: string
}) {
  const [asking, setAsking] = useState(false)
  return <>
    <button type="button" className={'launch ' + className} title={reason || item.url}
      disabled={!!reason || item.stale} onClick={() => {
        if (requiredArguments(item)) setAsking(true)
        else location.assign(searchPath(item.provider, keyword))
      }}>{children}</button>
    {asking && <Dialog title={'Open ' + item.name} close={() => setAsking(false)} className="compact">
      <Form onSave={data => {
        location.assign(searchPath(item.provider, keyword + ' ' + String(data.get('arguments')).trim()))
      }}>
        <code>{item.url}</code>
        <label>Arguments<input required name="arguments" data-focus defaultValue={args}
          onFocus={e => e.target.setSelectionRange(e.target.value.length, e.target.value.length)}
          placeholder="Enter your search or parameters" aria-describedby={args ? 'remaining' : undefined} /></label>
        {args && <small id="remaining">Separate arguments with a space.</small>}
        <div className="actions"><Button type="submit">Open <ArrowUpRight /></Button></div>
      </Form>
    </Dialog>}
  </>
}

function destinationHost(url: string) {
  try { return new URL(url).host } catch { return '' }
}

// Keep the result in one text node. Some screen readers announce only
// the first fragment when the shortcut, alias and URL arrive separately.
function previewText({ match, fallback, url, message }: Resolution, provider: string) {
  const lines = []
  if (match) {
    const scope = match.personal ? 'Personal' : 'Shared'
    const source = match.source ? ' · ' + sourceNames[match.source] : ''
    const alias = match.alias ? ' via alias ' + match.alias : ''
    lines.push(match.name + ' · ' + scope + source + ' · ' + provider + ' ' + match.keyword + alias)
  }
  if (fallback) {
    const host = destinationHost(url) || 'the search provider'
    lines.push('External search · The full query goes to ' + host + '.')
  }
  if (message) lines.push(message + (!match && !fallback ? ' This stays in Waystone.' : ''))
  if (url) lines.push(url)
  return lines.join('\n')
}

function useResolution(command: Record<string, string> | undefined, account?: string, revision?: string) {
  const [reply, setReply] = useState<{ command?: typeof command, account?: string, result?: Resolution, error?: string }>({})
  useEffect(() => {
    if (!command) return
    const controller = new AbortController()
    const { signal } = controller
    api<Resolution>('resolve?' + new URLSearchParams(command), 'GET', undefined, { signal, account })
      .then(result => { if (!signal.aborted) setReply({ command, account, result }) })
      .catch(err => { if (!signal.aborted) setReply({ command, account, error: err.message }) })
    return () => controller.abort()
  }, [command, account, revision])
  // Revalidating the same lookup must keep an open argument prompt mounted.
  return reply.command === command && reply.account === account ? reply : {}
}

function Launcher({ catalog }: { catalog: Catalog }) {
  const input = useRef<HTMLInputElement>(null)
  const [preview, setPreview] = useState<{ query: ReturnType<typeof parseCommand>, revision?: string }>()
  // A new provider can change how the same words parse. Counts alone cannot.
  const command = !catalog.stale && preview?.revision === catalog.revision ? preview?.query : undefined
  const { result, error } = useResolution(command, catalog.account)
  useEffect(() => {
    function focus(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' && !document.querySelector('dialog[open]')) {
        e.preventDefault()
        input.current?.focus()
      }
    }
    window.addEventListener('keydown', focus)
    return () => window.removeEventListener('keydown', focus)
  }, [])
  return <section className="panel hero">
    <h2>Quick launch</h2>
    <form className="launcher" role="search" onSubmit={event => {
      event.preventDefault()
      if (catalog.stale || !input.current?.value.trim()) return
      const query = parseCommand(input.current.value, catalog.providers)
      if ((event.nativeEvent as SubmitEvent).submitter?.getAttribute('name') === 'preview') setPreview({ query, revision: catalog.revision })
      else location.assign(searchPath(query.provider, query.q))
    }}>
      <Search />
      <input name="q" type="text" autoComplete="off" aria-label="Quick launch" ref={input}
        placeholder="Try a shortcut" onInput={() => setPreview(undefined)} required />
      <kbd>Ctrl K</kbd>
      <Button type="submit" aria-label="Launch" disabled={catalog.stale}><ArrowRight /></Button>
      <Button type="submit" name="preview" variant="ghost" disabled={catalog.stale}>Preview</Button>
    </form>
    <div role="status" aria-atomic="false" className="max-w-full empty:sr-only">
      {preview && !command && 'The directory changed. Preview again after it reloads.'}
      {command && (error ? <Alert>{error}</Alert> : result
        ? <div className="inset whitespace-pre-line wrap-anywhere leading-relaxed first-line:font-semibold">{previewText(result, command.provider)}</div>
        : <span aria-hidden="true">Checking…</span>)}
    </div>
  </section>
}

interface ListProps {
  catalog: Catalog
  items: Shortcut[]
  edit: (item: Shortcut) => void
}

function ShortcutList({ catalog, items, edit }: ListProps) {
  const [error, setError] = useState('')
  const [remove, setRemove] = useState<Shortcut | null>(null)
  async function toggle(s: Shortcut) {
    setError('')
    try {
      await api('shortcuts/' + s.id + '/favorite', 'PUT', { favorite: !s.favorite }, { account: catalog.account })
      catalog.refresh(s.favorite ? 'Removed from favorites' : 'Added to favorites')
    } catch (err) {
      setError((err as Error).message)
    }
  }
  const plain = !catalog.shortcuts.some(s => s.category || s.tags.length)
  return <>
    {error && <Alert>{error}</Alert>}
    <ul className={'shortcuts' + (plain ? ' plain' : '')}>
      {items.map(s => {
        const blocked = launchBlock(s, catalog)
        const action = shortcutAction(s, catalog.admin)
        return <li key={s.id} className="shortcut-row" ref={keepListFocus}>
          <Launch item={s} reason={blocked} className="shortcut-label">
            <SiteIcon item={s} />
            <span className="min-w-0">
              <strong className="truncate block">{s.name}</strong>
              <small className="truncate block">{blocked || s.url}</small>
            </span>
          </Launch>
          <div className="command">
            <kbd>{s.provider} {s.keyword}</kbd>
            {s.source && <span className="source" title={'Managed by ' + sourceNames[s.source]}><Radar />{sourceNames[s.source]}</span>}
            {!!s.aliases.length && <small className="truncate block" title={s.aliases.join(', ')}>{s.aliases.join(', ')}</small>}
          </div>
          {!plain && <div className="metadata min-w-0">
            <span className="truncate block">{s.category || '—'}</span>
            <small className="truncate block">{s.tags.join(' · ')}</small>
          </div>}
          <span className="audience" title={s.personal ? 'Personal' : 'Shared'}>{s.personal ? <LockKeyhole aria-label="Personal" /> : <Users aria-label="Shared" />}</span>
          <span className="uses">{s.uses.toLocaleString()} <small>{s.uses === 1 ? 'use' : 'uses'}</small></span>
          <div className="flex justify-end row-actions">
            <Button variant="ghost" className="icon favorite" onClick={() => toggle(s)}
              aria-label={'Favorite ' + s.name} aria-pressed={s.favorite} title={s.favorite ? 'Remove from favorites' : 'Add to favorites'}>
              <Star fill={s.favorite ? 'currentColor' : 'none'} />
            </Button>
            {action === 'edit' && <Button variant="ghost" className="icon" onClick={() => edit(s)} aria-label={'Edit ' + s.name} title="Edit shortcut"><Pencil /></Button>}
            {action === 'remove' && <Button variant="ghost" className="icon danger" onClick={() => setRemove(s)}
              aria-label={'Remove ' + s.name} title="Remove unavailable shortcut"><Trash2 /></Button>}
          </div>
        </li>
      })}
    </ul>
    {remove && <Confirm title="Remove unavailable shortcut?" submit="Remove" close={() => setRemove(null)}
      message={'Remove ' + remove.name + ' (' + remove.provider + ' ' + remove.keyword + ') for everyone? Its favorites and usage count will be lost.'}
      action={async () => {
        await api('shortcuts/' + remove.id, 'DELETE', undefined, { account: catalog.account })
        setRemove(null)
        catalog.refresh('Shortcut removed')
      }} />}
  </>
}

function Dashboard({ catalog, edit, create }: Omit<ListProps, 'items'> & { create: () => void }) {
  const favorites = catalog.shortcuts.filter(s => s.favorite)
  const top = [...catalog.shortcuts].sort((a, b) => b.uses - a.uses).slice(0, 5)
  const active = catalog.providers.filter(p => p.enabled)
  return <>
    {!top.length ? <section className="panel stack">
      <h2>Get started</h2>
      <div className="steps">
        <button onClick={create}><Link2 /><strong>Create a shortcut</strong><span>Give a destination a keyword, like photos.</span></button>
        <a href="#browser"><Monitor /><strong>Set up your browser</strong><span>Add Waystone as a site search with the shortcut go.</span></a>
        <a href="#providers"><Search /><strong>Explore providers</strong><span>Search sites like GitHub directly from your address bar.</span></a>
      </div>
    </section> : <>
      <div className="dashboard-grid">
        <section className="panel">
          <div className="section-top">
            <h2><Star className="gold" fill="currentColor" />Favorites</h2>
            <a href="#favorites">View all <ArrowRight /></a>
          </div>
          {favorites.length > 0 ? <div className="favorite-grid">
            {favorites.slice(0, 6).map(s =>
              <Launch item={s} key={s.id} className="tile" reason={launchBlock(s, catalog)}>
                <SiteIcon item={s} />
                <span className="min-w-0">
                  <strong className="truncate block">{s.name}</strong>
                  <small className="truncate block">{launchBlock(s, catalog) || s.provider + ' ' + s.keyword}</small>
                </span>
              </Launch>)}
          </div> : <div className="placeholder">Use the star beside a shortcut to pin it here.</div>}
        </section>
        <section className="panel">
          <div className="section-top">
            <h2><Search />Providers</h2>
            <a href="#providers">{catalog.admin ? 'Manage' : 'View all'} <ArrowRight /></a>
          </div>
          <ul className="provider-list">
            {active.slice(0, 4).map(p => <li key={p.id}><a href={'#browser/' + p.key}>
              <SiteIcon item={p} /><span className="truncate">{p.name}</span><kbd>{p.key}</kbd>
            </a></li>)}
            {!active.length && <li className="placeholder">No active providers.</li>}
          </ul>
          {active.length < 3 && <a href="#browser" className="inline-flex items-center gap-2 mt-4"><Monitor />Browser setup</a>}
        </section>
      </div>
      <section className="panel">
        <div className="section-top">
          <h2><ChartNoAxesColumn />{top[0].uses ? 'Most used' : 'Shortcuts'}</h2>
          <a href="#shortcuts">View all <ArrowRight /></a>
        </div>
        <ShortcutList catalog={catalog} items={top} edit={edit} />
      </section>
    </>}
  </>
}

function Directory({ catalog, favorites, edit }: Omit<ListProps, 'items'> & { favorites: boolean }) {
  const [query, setQuery] = useState('')
  const [provider, setProvider] = useState('')
  const [category, setCategory] = useState('')
  const [order, setOrder] = useState('keyword')
  const [limit, setLimit] = useState(50)
  const list = catalog.shortcuts.filter(s => !favorites || s.favorite)
  const categories = [...new Set(list.map(s => s.category).filter(Boolean))].sort()
  const selectedProvider = catalog.providers.some(p => p.key === provider) ? provider : ''
  const selectedCategory = categories.includes(category) ? category : ''
  const visible = list.filter(s => (!selectedProvider || selectedProvider === s.provider) &&
    (!selectedCategory || selectedCategory === s.category) && (!query || matches(s, query)))
  visible.sort((a, b) => order === 'uses' ? b.uses - a.uses :
    order === 'name' ? a.name.localeCompare(b.name) : a.keyword.localeCompare(b.keyword))
  return <section className="panel">
    <div className="filters">
      <div className="input-icon">
        <Search />
        <input aria-label="Search shortcuts" type="search" placeholder="Search shortcuts, tags, aliases…" value={query} onChange={e => setQuery(e.target.value)} />
      </div>
      <select aria-label="Filter by provider" value={selectedProvider} onChange={e => setProvider(e.target.value)}>
        <option value="">All providers</option>
        {catalog.providers.map(p => <option value={p.key} key={p.id}>{p.name}</option>)}
      </select>
      {!!categories.length && <select aria-label="Filter by category" value={selectedCategory} onChange={e => setCategory(e.target.value)}>
        <option value="">All categories</option>
        {categories.map(c => <option key={c}>{c}</option>)}
      </select>}
      <select aria-label="Sort shortcuts" value={order} onChange={e => setOrder(e.target.value)}>
        <option value="keyword">Keyword</option><option value="name">Name</option><option value="uses">Most used</option>
      </select>
    </div>
    <p role="status" className="count">{visible.length} {visible.length === 1 ? 'shortcut' : 'shortcuts'}</p>
    {visible.length ? <ShortcutList items={visible.slice(0, limit)} catalog={catalog} edit={edit} /> :
      <div className="placeholder">{list.length ? 'No shortcuts match these filters.' :
        favorites ? 'Star a shortcut in the directory to make it a favorite.' : 'Create your first shortcut to get started.'}</div>}
    {visible.length > limit && <Button className="mt-4" variant="outline" onClick={() => setLimit(limit + 50)}>Show more</Button>}
  </section>
}

const newShortcutPath = new RegExp('^#shortcuts/new/(' + keywordPattern + ')/(' + keywordPattern + ')$')

export function Library({ catalog, page, title }: { catalog: Catalog, page: string, title: string }) {
  const [editing, setEditing] = useState<Shortcut | Draft | null>(() => {
    const match = newShortcutPath.exec(location.hash)
    if (!match || !catalog.providers.some(p => p.enabled && p.key === match[1])) return null
    return { provider: match[1], keyword: match[2] }
  })
  useEffect(() => {
    // Consume the draft once so reloads and account changes don't reopen it.
    if (newShortcutPath.test(location.hash)) history.replaceState(null, '', '#shortcuts')
  }, [])
  const preference = 'browserHint.' + catalog.account
  const [dismissed, setDismissed] = useState(() => read(preference) === 'off')
  const [created, setCreated] = useState('')
  const saved = created && catalog.shortcuts.find(s => s.id === created)
  const example = !dismissed && (saved && !launchBlock(saved, catalog) ? saved : page === 'dashboard' && exampleShortcut(catalog))
  const create = () => setEditing({ provider: 'go', keyword: '' })
  return <>
    <header className="page-top">
      <h1>{title}</h1>
      <Button onClick={create} autoFocus={!!editing}><Plus />New shortcut</Button>
    </header>
    {page === 'dashboard' && <Launcher catalog={catalog} />}
    {example && <section className="panel flex items-center gap-4 flex-wrap" aria-label="Address bar tip" ref={keepListFocus}>
      <Monitor className="hidden sm:block" />
      <div className="flex-1 min-w-0">
        <p><a className="underline underline-offset-4" href={'#browser/' + example.provider}>Set up {example.provider} in your browser</a> to type <kbd>{example.provider} {exampleQuery(example)}</kbd> in a new tab.</p>
        <small>Optional. Quick launch works here without browser setup.</small>
      </div>
      <Button variant="ghost" onClick={() => { save(preference, 'off'); setDismissed(true) }}>Dismiss</Button>
    </section>}
    {page === 'dashboard' ? <Dashboard catalog={catalog} edit={setEditing} create={create} />
      : <Directory catalog={catalog} favorites={page === 'favorites'} edit={setEditing} />}
    {editing && <ShortcutEditor shortcut={editing} catalog={catalog}
      created={setCreated} favorite={page === 'favorites'} close={() => setEditing(null)} />}
  </>
}

function Suggestion({ item, args, match }: { item: Resolution['suggestions'][number], args: string, match: Resolution['match'] }) {
  const exact = match?.keyword === item.keyword && match.personal === item.personal
  const keyword = (exact && match.alias) || item.alias || item.keyword
  const label = <>
    <SiteIcon item={item} />
    <strong>{item.name}</strong>
    <kbd>{item.provider} {keyword}</kbd>
    <small>{destinationHost(item.url)}</small>
    <ArrowUpRight />
  </>
  const required = requiredArguments(item)
  if (exact || required > (args ? args.split(/\s+/).length : 0)) {
    return <Launch key={keyword + ' ' + item.url} item={item} keyword={keyword} args={args} className="suggestion">{label}</Launch>
  }
  return <a className="suggestion" href={searchPath(item.provider, keyword + (required ? ' ' + args : ''))}>{label}</a>
}

const suggestionLimit = 50

export function Missing({ session }: { session: Session }) {
  const provider = location.pathname.slice(3).toLowerCase()
  const query = new URLSearchParams(location.search).get('q') ?? ''
  const command = useMemo(() => ({ provider, q: query, limit: String(suggestionLimit) }), [provider, query])
  const { result, error } = useResolution(command, session.user?.id, session.directoryRevision)
  const suggestions = result?.suggestions ?? []
  const title = result?.missingKeyword && suggestions.length ? 'Did you mean?'
    : result?.message || (result?.url ? 'Shortcut found' : 'Find a shortcut')
  const args = query.trim().replace(/^\S+\s*/, '')
  return <main className="lookup">
    <header>
      <Brand />
      <form role="search" onSubmit={e => {
        e.preventDefault()
        location.assign(searchPath(provider, String(new FormData(e.currentTarget).get('q'))))
      }}>
        <label><kbd>{provider}</kbd>
          <input aria-label="Keyword or search terms" name="q" defaultValue={query} required autoComplete="off" />
        </label>
        <Button type="submit">Try again</Button>
      </form>
      {session.user ? <a href="/">Back to dashboard</a> :
        <a href={'/?next=' + encodeURIComponent(searchPath(provider, query))}>Sign in</a>}
    </header>
    <div className="lookup-title" aria-live="polite">
      <div>
        <h1>{title}</h1>
        {suggestions.length > 1 && <p>{suggestions.length === suggestionLimit ? 'Top ' : ''}{suggestions.length} matches</p>}
      </div>
      {session.user && result?.missingKeyword && <a className="outline-link" href={'/#shortcuts/new/' + provider + '/' + result.missingKeyword}>
        <Plus /><span className="wrap-anywhere">Add “{result.missingKeyword}” as a new shortcut</span>
      </a>}
    </div>
    {error && <Alert>{error}</Alert>}
    {!!suggestions.length && <ul className="suggestions" aria-label="Suggested shortcuts">
      {suggestions.map(s => <li key={s.id}><Suggestion item={s} args={args} match={result?.match} /></li>)}
    </ul>}
    {result?.url && <a href={searchPath(provider, query)}>Open shortcut</a>}
  </main>
}
