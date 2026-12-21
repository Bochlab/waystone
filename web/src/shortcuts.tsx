import { useEffect, useRef, useState, type ReactNode } from 'react'
import {
  ArrowRight, ArrowUpRight, BookOpen, Box, ChartNoAxesColumn, Clapperboard, Cloud, CodeXml,
  Database, Gamepad2, Globe, HardDrive, Image, KeyRound, Link2, LockKeyhole, Mail, MapPin, MessageSquare,
  Monitor, Music2, Pencil, Plus, Radar, Search, Server, Shield, ShoppingCart, Star, Trash2, Users,
} from 'lucide-react'
import { api } from './api'
import { commaList, commandPath, exampleShortcut, launchBlock, keywordPattern, matches, needsInput, searchPath, shortcutAction, sourceNames,
  type Catalog, type Resolution, type Shortcut } from './model'
import { Alert, Button, Confirm, Dialog, Form } from './ui'
import { Welcome } from './access'

export function SiteIcon({ name }: { name: string }) {
  const icon = [
    [/github|gitlab|code|npm|source|stack overflow|pypi/i, CodeXml, 'violet'],
    [/photo|immich|image|gallery/i, Image, 'pink'],
    [/grafana|metric|monitor|status/i, ChartNoAxesColumn, 'orange'],
    [/music|audio|spotify|soundcloud/i, Music2, 'violet'],
    [/video|media|youtube|plex|jellyfin|imdb|netflix|twitch/i, Clapperboard, 'pink'],
    [/docker|kube|argo|container|artifact hub/i, Box, 'blue'],
    [/maps|openstreetmap/i, MapPin, 'green'],
    [/reddit|news|facebook|linkedin|pinterest|^x$/i, MessageSquare, 'orange'],
    [/wiki|doc|book|manual|goodreads|scholar/i, BookOpen, 'green'],
    [/amazon|ebay|etsy|walmart|aliexpress/i, ShoppingCart, 'orange'],
    [/steam|games/i, Gamepad2, 'violet'],
    [/mail/i, Mail, 'pink'],
    [/nas|storage|synology|drive|file/i, HardDrive, 'blue'],
    [/cloud/i, Cloud, 'blue'],
    [/auth|login|vault|password/i, KeyRound, 'orange'],
    [/firewall|security|shield/i, Shield, 'green'],
    [/database|sql/i, Database, 'violet'],
    [/lab|proxmox|server/i, Server, 'green'],
  ] as const
  const [, Icon, color] = icon.find(([pattern]) => pattern.test(name)) ?? [null, Globe, 'blue']
  return <span className={'site-icon ' + color}><Icon /></span>
}

function ShortcutEditor({ item, catalog, close, favorite }: {
  item?: Shortcut
  catalog: Catalog
  close: () => void
  favorite: boolean
}) {
  const [remove, setRemove] = useState(false)
  const [provider, setProvider] = useState(item?.provider ?? 'go')
  const [keyword, setKeyword] = useState(item?.keyword ?? '')
  const [url, setUrl] = useState(item?.url ?? '')
  const [personal, setPersonal] = useState(item?.personal ?? !catalog.admin)
  const shared = personal && catalog.shortcuts.some(s => !s.personal && !s.stale && s.provider === provider && s.id !== item?.id &&
    (s.keyword === keyword || s.aliases.includes(keyword)))
  const lineTags = item?.tags.some(tag => tag.includes(','))
  const path = item ? 'shortcuts/' + item.id : 'shortcuts'
  return <Dialog title={item ? 'Edit shortcut' : 'New shortcut'} close={close}>
    <Form onSave={async data => {
      await api(path, item ? 'PUT' : 'POST', {
        provider, keyword, name: String(data.get('name')).trim(), url: url.trim(),
        aliases: commaList(String(data.get('aliases')).toLowerCase()),
        category: String(data.get('category')).trim(),
        tags: String(data.get('tags')).split(lineTags ? '\n' : ',').map(t => t.trim()).filter(Boolean),
        personal, favorite: data.has('favorite'),
      }, { account: catalog.account })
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
      <label>Name<input name="name" required maxLength={120} defaultValue={item?.name} placeholder="Immich" /></label>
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
      <label>Aliases<input name="aliases" defaultValue={item?.aliases.join(', ')} placeholder="pics, gallery" autoCapitalize="none" /></label>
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

function Launch({ item, children, className = '', reason }: {
  item: Shortcut
  children: ReactNode
  className?: string
  reason?: string
}) {
  const [asking, setAsking] = useState(false)
  return <>
    <button type="button" className={'launch ' + className} title={reason || item.url}
      disabled={!!reason || item.stale} onClick={() => {
        if (needsInput(item)) setAsking(true)
        else location.assign(searchPath(item.provider, item.keyword))
      }}>{children}</button>
    {asking && <Dialog title={'Open ' + item.name} close={() => setAsking(false)} className="compact">
      <Form onSave={data => {
        location.assign(searchPath(item.provider, item.keyword + ' ' + String(data.get('arguments')).trim()))
      }}>
        <code>{item.url}</code>
        <label>Arguments<input required name="arguments" data-focus placeholder="Enter your search or parameters" /></label>
        <div className="actions"><Button type="submit">Open <ArrowUpRight /></Button></div>
      </Form>
    </Dialog>}
  </>
}

function Launcher({ catalog }: { catalog: Catalog }) {
  const input = useRef<HTMLInputElement>(null)
  const example = exampleShortcut(catalog)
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
      if (input.current?.value.trim()) location.assign(commandPath(input.current.value, catalog.providers))
    }}>
      <Search />
      <input name="q" type="text" autoComplete="off" aria-label="Quick launch" ref={input}
        placeholder="Enter a shortcut or search…" required />
      <kbd>Ctrl K</kbd>
      <Button type="submit" aria-label="Launch"><ArrowRight /></Button>
    </form>
    <div className="flex flex-wrap items-center gap-2 hint">
      {example ? <>Try <kbd>{example.provider}</kbd><kbd>Space</kbd><kbd>{example.keyword}</kbd><kbd>Enter</kbd></>
        : <>Add <kbd>go</kbd> to your browser to launch from any tab.</>}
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
  return <>
    {error && <Alert>{error}</Alert>}
    <ul className="shortcuts">
      {items.map(s => {
        const blocked = launchBlock(s, catalog)
        const action = shortcutAction(s, catalog.admin)
        return <li key={s.id} className="shortcut-row">
          <Launch item={s} reason={blocked} className="shortcut-label">
            <SiteIcon name={s.keyword + ' ' + s.name} />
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
          <div className="metadata min-w-0">
            <span className="truncate block">{s.category || '—'}</span>
            <small className="truncate block">{s.tags.join(' · ')}</small>
          </div>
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
    <Launcher catalog={catalog} />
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
                <SiteIcon name={s.keyword + ' ' + s.name} />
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
              <SiteIcon name={p.name} /><span className="truncate">{p.name}</span><kbd>{p.key}</kbd>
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
      <select aria-label="Filter by category" value={selectedCategory} onChange={e => setCategory(e.target.value)}>
        <option value="">All categories</option>
        {categories.map(c => <option key={c}>{c}</option>)}
      </select>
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

export function Library({ catalog, page, title }: { catalog: Catalog, page: string, title: string }) {
  const [editing, setEditing] = useState<Shortcut | 'new' | null>(null)
  const create = () => setEditing('new')
  return <>
    <header className="page-top">
      <h1>{title}</h1>
      <Button onClick={create}><Plus />New shortcut</Button>
    </header>
    {page === 'dashboard' ? <Dashboard catalog={catalog} edit={setEditing} create={create} />
      : <Directory catalog={catalog} favorites={page === 'favorites'} edit={setEditing} />}
    {editing && <ShortcutEditor item={editing === 'new' ? undefined : editing} catalog={catalog}
      favorite={page === 'favorites'} close={() => setEditing(null)} />}
  </>
}

export function Missing({ loggedIn }: { loggedIn: boolean }) {
  const provider = location.pathname.slice(3)
  const query = new URLSearchParams(location.search).get('q') ?? ''
  const [result, setResult] = useState<Resolution>()
  const [error, setError] = useState('')
  useEffect(() => {
    api<Resolution>('resolve?' + new URLSearchParams({provider, q: query}))
      .then(setResult).catch(err => setError(err.message))
  }, [provider, query])
  return <Welcome>
    <h1>{result?.message || (result?.url ? 'Shortcut found' : 'Find a shortcut')}</h1>
    {error && <Alert>{error}</Alert>}
    <form className="flex gap-2" onSubmit={e => {
      e.preventDefault()
      location.assign(searchPath(provider, String(new FormData(e.currentTarget).get('q'))))
    }}>
      <input aria-label="Keyword or search terms" name="q" defaultValue={query} required />
      <Button type="submit" aria-label="Try again"><ArrowRight /></Button>
    </form>
    {result?.url && <a href={searchPath(provider, query)}>Open shortcut</a>}
    {!!result?.suggestions.length && <>
      <p>Did you mean one of these?</p>
      <div className="stack">
        {result.suggestions.map(s => <Launch item={s} key={s.id} className="tile">
          <kbd>{s.provider} {s.keyword}</kbd>{s.name}
        </Launch>)}
      </div>
    </>}
    {loggedIn ? <a href="/">Back to dashboard</a> :
      <a href={'/?next=' + encodeURIComponent(searchPath(provider, query))}>Sign in</a>}
  </Welcome>
}
