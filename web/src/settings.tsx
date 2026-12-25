import { useEffect, useState } from 'react'
import { Check, Download, Globe, KeyRound, LockKeyhole, Palette, Plus, Radar, Shield, Trash2, Upload, Users } from 'lucide-react'
import { AccountFields } from './access'
import { api } from './api'
import { DiscoveryExamples, ImportExamples, MCPSetup, OIDCExample, RestExamples } from './examples'
import { sourceNames, type Session, type User } from './model'
import { palettes, themes, type Theme } from './preferences'
import { Alert, Button, Confirm, CopyField, Dialog, Form } from './ui'

interface Preferences {
  session: Session
  theme: Theme
  onTheme: (theme: Theme) => void
  palette: string
  onPalette: (name: string) => void
  sound: boolean
  onSound: () => void
  refresh: (notice: string) => void
}

export function Settings({ session, theme, onTheme, palette, onPalette, sound, onSound, refresh }: Preferences) {
  const user = session.user!
  const [changed, setChanged] = useState(0)
  return <>
    <section className="panel stack">
      <h2><Palette />Appearance</h2>
      <p>Theme and sound preferences are saved in this browser.</p>
      <div className="themes">
        {(Object.keys(themes) as Theme[]).map(key => <button className="theme" key={key}
          aria-pressed={key === theme} onClick={() => onTheme(key)}>
          <div className={'swatch ' + key} aria-hidden="true"><span>Aa</span></div>
          <strong>{themes[key]}</strong>{key === theme && <Check />}
        </button>)}
      </div>
      {theme === 'materia' && <fieldset>
        <legend className="mb-3 font-semibold">Window color</legend>
        <div className="palettes">
          {palettes.map(name => <button key={name} data-palette={name} aria-pressed={palette === name}
            onClick={() => onPalette(name)}>{name}{palette === name && <Check />}</button>)}
        </div>
      </fieldset>}
      <label className="choice"><input type="checkbox" checked={sound} onChange={onSound} />Sound effects</label>
    </section>
    {user.local && <section className="panel stack">
      <h2><LockKeyhole />Change password</h2>
      <Form key={changed} onSave={async data => {
        await api('password', 'PUT', Object.fromEntries(data))
        setChanged(n => n + 1)
      }}>
        <div className="fields">
          <label>Current password<input type="password" name="currentPassword" autoComplete="current-password" required /></label>
          <label>New password<input type="password" name="password" autoComplete="new-password" minLength={12} required />
            <small>At least 12 characters.</small>
          </label>
        </div>
        <div className="actions"><Button type="submit">Change password</Button></div>
        {!!changed && <p role="status">Password changed. Other browser sessions have been signed out.</p>}
      </Form>
    </section>}
    {user.admin && <section className="panel stack">
      <h2><Shield />System settings</h2>
      <p>Manage <a href="#auth">authentication and users</a>, set each provider’s <a href="#providers">fallback behavior</a> or <a href="#transfer">transfer data</a>.</p>
    </section>}
    {user.admin && <Discovery refresh={refresh} />}
    {user.admin && !session.open && <Diagnostics />}
    <a href="/licenses.txt" target="_blank" rel="noreferrer">Third-party licenses ↗</a>
  </>
}

function Diagnostics() {
  const [summary, setSummary] = useState('')
  return <section className="panel stack">
    <h2><Shield />Diagnostics</h2>
    <p>Review the summary before sharing. It includes sign-in methods and discovery status. Nothing is sent automatically.</p>
    <Form onSave={async () => {
      const result = await api<{ summary: string }>('diagnostics')
      setSummary(result.summary)
    }}>
      <div><Button type="submit" variant="outline">{summary ? 'Refresh diagnostics' : 'Show diagnostics'}</Button></div>
      {summary && <CopyField label="Diagnostics summary" multiline value={summary} />}
    </Form>
  </section>
}

function useRows<T>(path: string) {
  const [rows, setRows] = useState<T[]>()
  const [error, setError] = useState('')
  const [revision, setRevision] = useState(0)
  useEffect(() => {
    let active = true
    setError('')
    api<T[]>(path).then(data => { if (active) setRows(data) }).catch(err => { if (active) setError(err.message) })
    return () => { active = false }
  }, [path, revision])
  return { rows, setRows, error, reload: () => setRevision(n => n + 1) }
}

interface DiscoveryStatus {
  source: keyof typeof sourceNames
  status: 'pending' | 'ok' | 'error'
  count: number
  skipped: number
  details?: { identifier: string, reason: string }[]
  lastSync?: string
}

function syncSummary(rows: DiscoveryStatus[]) {
  return rows.map(row => sourceNames[row.source] + (row.status === 'error'
    ? ' sync failed. The last working shortcuts are kept. Check the Waystone log.'
    : ` synced. ${row.count} ${row.count === 1 ? 'shortcut' : 'shortcuts'}, ${row.skipped} skipped.`)).join(' ')
}

function Discovery({ refresh }: { refresh: (notice: string) => void }) {
  const { rows, setRows, error, reload } = useRows<DiscoveryStatus>('discovery')
  const [syncing, setSyncing] = useState(false)
  const [result, setResult] = useState('')
  const [failure, setFailure] = useState('')
  async function sync() {
    if (syncing) return
    setSyncing(true)
    setFailure('')
    setResult('Syncing…')
    try {
      const latest = await api<DiscoveryStatus[]>('discovery/sync', 'POST', {})
      setRows(latest)
      setResult(syncSummary(latest))
      refresh('')
    } catch (err) {
      setResult('')
      setFailure((err as Error).message)
    } finally { setSyncing(false) }
  }
  return <section className="panel stack">
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h2><Radar />Discovery</h2>
      {!!rows?.length && <Button variant="outline" aria-disabled={syncing} onClick={sync}>Sync now</Button>}
    </div>
    {/* Screen readers need the live region before its text changes. */}
    <p role="status">{result}</p>
    {failure && <Alert>{failure}</Alert>}
    {error ? <Alert>Could not load discovery status. <button onClick={reload}>Retry</button></Alert> :
      rows?.length === 0 && <p>Discovery is off. Enable it on the server to publish shared shortcuts from Docker or Kubernetes.</p>}
    {!!rows?.length && <ul>{rows.map(row => <li className="line" key={row.source}>
      <div className="flex-1">
        <div className="flex items-center justify-between gap-2">
          <strong>{sourceNames[row.source]}</strong>
          {row.status === 'error' ? <strong className="danger">Sync failed</strong> :
            row.status === 'ok' ? <strong className="green">Synced</strong> : <small>Pending</small>}
        </div>
        <small className="flex flex-col sm:flex-row sm:flex-wrap gap-x-4">
          <span>{row.count} {row.count === 1 ? 'shortcut' : 'shortcuts'}{row.skipped > 0 && ' · ' + row.skipped + ' skipped'}</span>
          {row.lastSync && <span>Last synced <time dateTime={row.lastSync}>
            {new Date(row.lastSync).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })}
          </time></span>}
        </small>
        {row.details && <details className="mt-2">
          <summary>Skipped entries ({row.details.length} of {row.skipped})</summary>
          <ul className="mt-2">{row.details.map((entry, i) =>
            <li key={i}><code>{entry.identifier}</code> · {entry.reason}</li>)}</ul>
        </details>}
      </div>
    </li>)}</ul>}
    <DiscoveryExamples />
  </section>
}

function accountLabel(user: User) {
  return user.local ? user.username : user.username + ' (ID ' + user.id + ')'
}

function AccountID({ user }: { user: User }) {
  if (user.local) return null
  return <small className="block">Account ID <code>{user.id}</code></small>
}

function UserList({ current }: { current: User }) {
  const { rows, error, reload } = useRows<User>('users')
  const [creating, setCreating] = useState(false)
  const [remove, setRemove] = useState<User | null>(null)
  const [target, setTarget] = useState<User | null>(null)
  const action = target?.suspended ? 'Reactivate' : 'Suspend'
  return <section className="panel">
    <div className="section-top">
      <h2><Users />Users</h2>
      <Button variant="outline" onClick={() => setCreating(true)}><Plus />Add user</Button>
    </div>
    {error && <Alert>{error}</Alert>}
    <ul>{rows?.map(user => <li className="line flex-wrap" key={user.id}>
      <div className="min-w-0 flex-1 max-sm:basis-full">
        <strong>{user.username}</strong> {user.id === current.id && <small>(you)</small>}
        <small className="block">{user.local ? 'Local' : 'OpenID Connect'} · {user.admin ? 'Administrator' : 'User'}</small>
        <AccountID user={user} />
        {user.suspended && <strong>Suspended</strong>}
      </div>
      {!user.owner && user.id !== current.id && <>
        <Button variant="outline" onClick={() => setTarget(user)}>
          {user.suspended ? 'Reactivate' : 'Suspend'}<span className="sr-only"> {accountLabel(user)}</span>
        </Button>
        <Button className="icon danger" variant="ghost"
          aria-label={'Delete ' + accountLabel(user)} title="Delete user" onClick={() => setRemove(user)}><Trash2 /></Button>
      </>}
    </li>)}</ul>
    {creating && <Dialog title="Add user" close={() => setCreating(false)}>
      <Form onSave={async data => {
        await api('users', 'POST', { username: data.get('username'), password: data.get('password'), admin: data.has('admin') })
        setCreating(false)
        reload()
      }}>
        <AccountFields />
        <label className="choice"><input type="checkbox" name="admin" />Administrator</label>
        <div className="actions"><Button type="submit">Create user</Button></div>
      </Form>
    </Dialog>}
    {target && <Confirm title={action + ' ' + target.username + '?'} close={() => setTarget(null)} submit={action}
      message={<><AccountID user={target} />{target.suspended
        ? 'They can sign in again. Previous sessions and tokens stay revoked.'
        : 'This signs them out and revokes all API tokens. Personal shortcuts and favorites are kept.'}</>}
      action={async () => {
        await api('users/' + target.id + '/suspension', 'PUT', { suspended: !target.suspended })
        setTarget(null)
        reload()
      }} />}
    {remove && <Confirm title="Delete user?" close={() => setRemove(null)}
      message={<><AccountID user={remove} />Delete {remove.username}, their personal shortcuts, favorites and API tokens? This cannot be undone.
        {!remove.local && ' Revoke access at the identity provider to prevent a new account on sign-in.'}</>}
      action={async () => {
        await api('users/' + remove.id, 'DELETE')
        setRemove(null)
        reload()
      }} />}
  </section>
}

export function Authentication({ session, onSession }: { session: Session, onSession: (next: Session) => void }) {
  const [saved, setSaved] = useState(false)
  const callback = session.oidcRedirectURI ?? location.origin + '/auth/callback'
  return <>
    <section className="panel stack">
      <h2><Shield />{session.open ? 'Require sign-in' : 'Shared shortcuts'}</h2>
      <Form onSave={async data => {
        await api('settings', 'PUT', { ...Object.fromEntries(data), anonymous: data.has('anonymous') })
        if (session.open) location.reload()
        else {
          onSession({ ...session, anonymous: data.has('anonymous') })
          setSaved(true)
        }
      }}>
        {session.open && <>
          <Alert>Anyone with access currently has administrator permissions. Enabling sign-in keeps your shortcuts and revokes existing API tokens.</Alert>
          <AccountFields />
        </>}
        <label className="choice">
          <input type="checkbox" name="anonymous" defaultChecked={!session.open && session.anonymous} onChange={() => setSaved(false)} />
          <span>Allow shared shortcuts without sign-in
            <small>Visitors can resolve shared links and use search providers. Personal shortcuts and the dashboard require an account.</small>
          </span>
        </label>
        <div className="actions">
          {saved && <span role="status">Settings saved</span>}
          <Button type="submit">{session.open ? 'Enable sign-in' : 'Save settings'}</Button>
        </div>
      </Form>
    </section>
    {!session.open && <UserList current={session.user!} />}
    <section className="panel stack">
      <h2><KeyRound />OpenID Connect</h2>
      <p>{session.oidc ? 'Single sign-on is enabled. New people are regular users, unless they are in your administrator group.' :
        'Single sign-on is disabled. Configure your identity provider using the server environment variables.'}</p>
      <CopyField label="Redirect URI" value={callback} />
      <OIDCExample callback={callback} />
      <a href="https://waystone.bochlab.dev/docs/sso/" target="_blank" rel="noreferrer">Single sign-on setup ↗</a>
    </section>
  </>
}

interface Token {
  readOnly: boolean
  id: string
  name: string
  createdAt: string
}

export function Tokens({ mcp }: { mcp: boolean }) {
  const { rows, error, reload } = useRows<Token>('tokens')
  const [revoke, setRevoke] = useState<Token | null>(null)
  const [secret, setSecret] = useState<string>()
  return <div className="api-grid">
    <section className="panel stack">
      <h2><KeyRound />Create API token</h2>
      <p>Use one token per integration. Read-only tokens can search and preview your visible shortcuts. Choose read/write to allow changes within your permissions.</p>
      <Form className="token-form" onSave={async data => {
        const result = await api<{ token: string }>('tokens', 'POST', { name: data.get('name'), readOnly: data.get('access') === 'read' })
        setSecret(result.token)
        reload()
      }}>
        <label className="col-span-full">Token name<input required maxLength={64} name="name" placeholder="My integration" /></label>
        <label>Access
          <select name="access"><option value="read">Read-only</option><option value="write">Read/write</option></select>
        </label>
        <Button type="submit"><Plus />Create token</Button>
      </Form>
      {secret && <Dialog title="Save your token" close={() => setSecret(undefined)}>
        <div className="stack">
          <p>Copy this token to a secure location now. It won’t be shown again.</p>
          <CopyField label="API token" value={secret} />
          <div className="actions"><Button onClick={() => setSecret(undefined)}>Done</Button></div>
        </div>
      </Dialog>}
      <h3 className="token-list-title">Active tokens</h3>
      {error ? <Alert>{error}</Alert> : !rows ? null : !rows.length ? <p>No tokens yet.</p> :
        <ul>{rows.map(token => <li key={token.id} className="line">
          <div className="flex-1">
            <strong>{token.name}</strong>
            <small className="block">{token.readOnly ? 'Read-only' : 'Read/write'} · Created {new Date(token.createdAt).toLocaleString()}</small>
          </div>
          <Button className="danger" variant="ghost" onClick={() => setRevoke(token)}>Revoke</Button>
        </li>)}</ul>}
      {revoke && <Confirm title="Revoke token?" close={() => setRevoke(null)}
        message={'Integrations using ' + revoke.name + ' will immediately lose access.'} submit="Revoke"
        action={async () => {
          await api('tokens/' + revoke.id, 'DELETE')
          setRevoke(null)
          reload()
        }} />}
    </section>
    <MCPSetup enabled={mcp} />
    <section className="panel stack">
      <h2><Globe />REST API</h2>
      <CopyField label="Base URL" value={location.origin + '/api'} />
      <RestExamples />
    </section>
  </div>
}

interface Counts { providers: number, shortcuts: number }

function summary({ providers, shortcuts }: Counts) {
  return shortcuts + (shortcuts === 1 ? ' shortcut' : ' shortcuts') +
    ' and ' + providers + (providers === 1 ? ' provider.' : ' providers.')
}

function download(data: string, filename: string) {
  const link = document.createElement('a')
  link.download = filename
  link.href = URL.createObjectURL(new Blob([data]))
  link.click()
  URL.revokeObjectURL(link.href)
}

export function Transfer({ user, discovered, refresh }: { user: User, discovered: boolean, refresh: (notice: string) => void }) {
  const { admin, id: account } = user
  const [files, setFiles] = useState<{ format: string, parts: string[] }>()
  const [preview, setPreview] = useState<{ data: string, counts: Counts }>()
  const [imported, setImported] = useState('')
  return <>
    <section className="panel stack">
      <h2><Download />Export</h2>
      <p>{admin ? 'Download providers, shared shortcuts and your personal shortcuts.' : 'Download your personal shortcuts.'} This excludes {admin && discovered && 'discovered shortcuts, '}accounts, credentials and system settings. Use a database backup for a full restore.</p>
      <Form onSave={async data => {
        setFiles(undefined)
        const format = String(data.get('format'))
        const version = data.has('legacy') ? 1 : 2
        const path = data.has('personal') ? 'export/personal' : 'export'
        const parts = await api<string[]>(`${path}?version=${version}&parts=true&format=${format}`, 'GET', undefined, { account })
        if (parts.length === 1) download(parts[0], 'waystone.' + format)
        else setFiles({ format, parts })
      }}>
        {admin && <label className="choice"><input type="checkbox" name="personal" onChange={() => setFiles(undefined)} />
          <span>Only my personal shortcuts<small>Import after the destination providers exist. Omits providers and shared shortcuts.</small></span>
        </label>}
        <label className="choice"><input type="checkbox" name="legacy" onChange={() => setFiles(undefined)} />Legacy version 1 (omit icon selections)</label>
        <div className="flex flex-wrap gap-3">
          {['json', 'yaml'].map(format => <Button key={format} name="format" value={format} type="submit" variant="outline">
            <Download />Export {format.toUpperCase()}
          </Button>)}
        </div>
      </Form>
      {files && <>
        <Alert>This directory exceeds the single-file import limit. Download all {files.parts.length} parts from this snapshot and import them in order. Earlier parts stay committed if a later part fails.</Alert>
        <div className="flex flex-wrap gap-3">
          {files.parts.map((part, i) => {
            const name = 'waystone-' + String(i + 1).padStart(3, '0') + '.' + files.format
            return <Button key={name} variant="outline" onClick={() => download(part, name)}><Download />{name}</Button>
          })}
        </div>
      </>}
    </section>
    <section className="panel stack">
      <h2><Upload />Import</h2>
      <p>Preview one file at a time. Personal shortcuts will belong to your account. Each file is limited to 10,000 entries and 1 MiB after JSON encoding. A conflict cancels only that file.</p>
      <ImportExamples />
      <Form onSave={async data => {
        setImported('')
        if (preview) {
          setPreview(undefined)
          const counts = await api<Counts>('import', 'POST', { data: preview.data }, { account })
          setImported('Imported ' + summary(counts))
          refresh('Import complete')
          return
        }
        const file = data.get('file') as File
        const maxBytes = 1024 * 1024
        const sizeError = 'Split the file into smaller imports. Each request must fit in 1 MiB after JSON encoding.'
        if (file.size > maxBytes) throw new Error(sizeError)
        const body = { data: await file.text() }
        if (new TextEncoder().encode(JSON.stringify(body)).length > maxBytes) throw new Error(sizeError)
        const counts = await api<Counts>('import/preview', 'POST', body, { account })
        setPreview({ ...body, counts })
      }}>
        <label>JSON or YAML file
          <input type="file" name="file" accept=".json,.yaml,.yml" required onChange={() => {
            setImported('')
            setPreview(undefined)
          }} />
        </label>
        {preview && <p role="status">Ready to import {summary(preview.counts)} No changes yet.</p>}
        <div className="actions"><Button type="submit"><Upload />{preview ? 'Confirm import' : 'Preview file'}</Button></div>
        {imported && <p role="status">{imported}</p>}
      </Form>
    </section>
  </>
}
