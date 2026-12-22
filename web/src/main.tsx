import { useEffect, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import {
  ArrowLeftRight, Check, Globe, KeyRound, LayoutDashboard, Link2, LogOut, Menu, Monitor,
  Settings2, Shield, Star, Volume2, VolumeX,
} from 'lucide-react'
import { api, loadDirectory } from './api'
import { Login, Setup, Welcome } from './access'
import { type Catalog, type Provider, type Session, type Shortcut } from './model'
import { chime, initialPalette, initialSound, initialTheme, save, type Theme } from './preferences'
import { BrowserSetup, Providers } from './providers'
import { Authentication, Settings, Tokens, Transfer } from './settings'
import { Library, Missing } from './shortcuts'
import { Alert, Brand, Button, Dialog } from './ui'
import './styles.css'

const pages = [
  ['dashboard', 'Dashboard', LayoutDashboard],
  ['shortcuts', 'Shortcuts', Link2],
  ['favorites', 'Favorites', Star],
  ['providers', 'Providers', Globe],
  ['browser', 'Browser setup', Monitor],
  ['transfer', 'Import & export', ArrowLeftRight],
  ['api', 'API tokens & MCP', KeyRound],
  ['auth', 'Authentication', Shield],
  ['settings', 'Settings', Settings2],
] as const

document.documentElement.dataset.theme = initialTheme
document.documentElement.dataset.palette = initialPalette

function Workspace({ session, onSession }: { session: Session, onSession: (session: Session) => void }) {
  const user = session.user!
  const [hash, setHash] = useState(location.hash)
  const [route, selected] = hash.slice(1).split('/')
  const [page, title] = pages.find(([key]) => key === route && (key !== 'auth' || user.admin)) ?? pages[0]
  const [menu, setMenu] = useState(false)
  const [theme, setTheme] = useState<Theme>(initialTheme)
  const [palette, setPalette] = useState(initialPalette)
  const [sound, setSound] = useState(initialSound)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [data, setData] = useState<{ providers: Provider[], shortcuts: Shortcut[], revision?: string, usageRevision?: string }>()
  const [revision, setRevision] = useState(0)
  const refresh = (message: string) => {
    setRevision(n => n + 1)
    setNotice(message)
  }
  function afterEdit(message: string) {
    // The write succeeded even if the next session check fails.
    setData(current => current && { ...current, revision: undefined })
    refresh(message)
  }

  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller
    async function load() {
      let before = revision === 0 ? session : await api<Session>('session', 'GET', undefined, { signal })
      if (signal.aborted) return
      onSession(before)
      if (before.user?.id !== user.id) return
      if (before.directoryRevision && before.directoryRevision === data?.revision && before.usageRevision === data.usageRevision) {
        setError('')
        return
      }
      const options = { signal, account: user.id }
      for (let attempt = 0; ; attempt++) {
        const previous = before.directoryRevision && before.directoryRevision === data?.revision ? data : undefined
        const [loaded] = await Promise.allSettled([loadDirectory(options, previous)])
        if (signal.aborted) return
        // Even a failed refresh must discard the previous account's drafts.
        const current = await api<Session>('session', 'GET', undefined, { signal })
        if (signal.aborted) return
        onSession(current)
        if (current.user?.id !== user.id) return
        if (before.directoryRevision !== current.directoryRevision) {
          if (attempt) throw new Error('Directory changed again. Reload the page.')
          before = current
          continue
        }
        if (loaded.status === 'rejected') throw loaded.reason
        // Counts can change mid-walk. Recheck them on the next refresh.
        setData({ ...loaded.value,
          revision: before.directoryRevision, usageRevision: before.usageRevision })
        setError('')
        return
      }
    }
    load().catch(err => { if (!signal.aborted) setError(err.message) })
    return () => controller.abort()
  }, [revision, onSession, user.id])

  useEffect(() => {
    function revalidate() {
      if (!document.hidden) setRevision(n => n + 1)
    }
    function navigate() {
      setHash(location.hash)
      setMenu(false)
      if (['', '#dashboard', '#shortcuts', '#favorites'].includes(location.hash)) revalidate()
    }
    window.addEventListener('hashchange', navigate)
    document.addEventListener('visibilitychange', revalidate)
    return () => {
      window.removeEventListener('hashchange', navigate)
      document.removeEventListener('visibilitychange', revalidate)
    }
  }, [])

  const previousPage = useRef(page)
  useEffect(() => {
    document.title = title + ' · Waystone'
    if (page !== previousPage.current) document.getElementById('main')?.focus()
    previousPage.current = page
    window.scrollTo(0, 0)
  }, [page, title])

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(() => setNotice(''), 2600)
    return () => clearTimeout(timer)
  }, [notice, revision])

  useEffect(() => {
    if (!sound) return
    function play(e: MouseEvent) {
      if (e.target instanceof Element && e.target.closest('button,a')) chime()
    }
    document.addEventListener('click', play)
    return () => document.removeEventListener('click', play)
  }, [sound])

  function onSound() {
    if (!sound) chime()
    save('sound', sound ? 'off' : 'on')
    setSound(!sound)
  }

  function onTheme(next: Theme) {
    setTheme(next)
    document.documentElement.dataset.theme = next
    save('theme', next)
  }

  function onPalette(name: string) {
    setPalette(name)
    document.documentElement.dataset.palette = name
    save('palette', name)
  }

  async function logout() {
    try {
      await api('logout', 'POST', {})
      location.replace('/')
    } catch (err) { setError((err as Error).message) }
  }

  const catalog: Catalog | undefined = data && {
    ...data, stale: data.revision !== session.directoryRevision, account: user.id, admin: user.admin, open: session.open, refresh: afterEdit,
  }
  const navigation = <>
    <nav aria-label="Main">
      {pages.map(([key, label, Icon]) => {
        if (key === 'auth' && !user.admin) return null
        const count = key === 'shortcuts' ? data?.shortcuts.length :
          key === 'favorites' ? data?.shortcuts.filter(s => s.favorite).length : undefined
        return <a href={'#' + key} key={key} aria-current={key === page ? 'page' : undefined} onClick={() => setMenu(false)}>
          <Icon />{label}{!!count && <span className="count" aria-hidden="true">{count}</span>}
        </a>
      })}
    </nav>
    <div className="account">
      <a href={session.open ? '#auth' : '#settings'} className="profile" onClick={() => setMenu(false)}>
        <span className="avatar">{user.username[0]?.toUpperCase()}</span>
        <span className="min-w-0"><strong className="truncate block">{user.username}</strong>
          <small className="block">{session.open ? 'Open access' : user.admin ? 'Administrator' : 'User'}</small>
        </span>
      </a>
      {!session.open && <Button variant="ghost" className="icon" aria-label="Sign out" title="Sign out" onClick={logout}><LogOut /></Button>}
    </div>
  </>

  return <div className="shell">
    <a href="#main" className="skip" onClick={e => { e.preventDefault(); document.getElementById('main')?.focus() }}>Skip to content</a>
    <aside className="panel sidebar">
      <div className="sidebar-head">
        <Brand />
        <Button className="icon" variant="ghost" aria-label="Sound effects" title={sound ? 'Mute sound' : 'Enable sound'}
          aria-pressed={sound} onClick={onSound}>{sound ? <Volume2 /> : <VolumeX />}</Button>
        <Button variant="ghost" className="icon menu-button" aria-label="Open navigation" onClick={() => setMenu(true)}><Menu /></Button>
      </div>
      <div className="desktop-nav">{navigation}</div>
    </aside>
    {menu && <Dialog title="Navigation" className="mobile-nav" close={() => setMenu(false)}>{navigation}</Dialog>}
    <main className="content" id="main" aria-label={title} tabIndex={-1} key={page}>
      {error && <Alert>{error} <button onClick={() => location.reload()}>Reload</button></Alert>}
      {!catalog && !error && <p role="status">Loading shortcuts…</p>}
      {catalog && (page === 'dashboard' || page === 'shortcuts' || page === 'favorites') &&
        <Library catalog={catalog} page={page} title={title} />}
      {catalog && page === 'providers' && <Providers catalog={catalog} />}
      {catalog && page === 'browser' && <BrowserSetup catalog={catalog} selected={selected} />}
      {['auth', 'settings', 'transfer', 'api'].includes(page) && <header className="page-top"><h1>{title}</h1></header>}
      {page === 'settings' && <Settings session={session} theme={theme} onTheme={onTheme} palette={palette} onPalette={onPalette}
        sound={sound} onSound={onSound} refresh={refresh} />}
      {page === 'auth' && <Authentication session={session} onSession={onSession} />}
      {page === 'transfer' && <Transfer user={user} discovered={!!data?.shortcuts.some(s => s.source)} refresh={afterEdit} />}
      {page === 'api' && <Tokens mcp={session.mcp} />}
    </main>
    {notice && <div className="toast panel" role="status"><Check />{notice}</div>}
  </div>
}

function App() {
  const [session, setSession] = useState<Session>()
  const [error, setError] = useState('')
  const lookup = location.pathname.startsWith('/s/')
  useEffect(() => {
    let request: AbortController
    function load() {
      request?.abort()
      request = new AbortController()
      const { signal } = request
      api<Session>('session', 'GET', undefined, { signal }).then(current => {
        setSession(current)
        setError('')
      }).catch(err => { if (!signal.aborted) setError(err.message) })
    }
    // Lookup pages sit outside the workspace and can show personal suggestions.
    function revalidate() { if (!document.hidden) load() }
    load()
    if (lookup) document.addEventListener('visibilitychange', revalidate)
    return () => {
      request.abort()
      document.removeEventListener('visibilitychange', revalidate)
    }
  }, [lookup])

  if (error) return <Welcome><Alert>{error}</Alert><Button onClick={() => location.reload()}>Retry</Button></Welcome>
  if (!session) return <div className="loading" role="status">Loading Waystone…</div>
  if (session.setupRequired) return <Setup needsKey={session.setupKeyRequired} />
  if (lookup) return <Missing key={session.user?.id} session={session} />
  if (!session.user) return <Login session={session} />
  return <Workspace key={session.user.id} session={session} onSession={setSession} />
}

createRoot(document.getElementById('root')!).render(<App />)
