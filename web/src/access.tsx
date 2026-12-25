import { useEffect, useRef, useState, type ReactNode } from 'react'
import { ArrowLeft, ArrowRight, KeyRound, LockKeyhole } from 'lucide-react'
import { api } from './api'
import { loginReturn, lookupCommand, type Session } from './model'
import { Alert, Brand, Button, Form } from './ui'

export function AccountFields({ login = false }: { login?: boolean }) {
  return <>
    <label>Username
      <input name="username" autoComplete="username" required maxLength={64} data-focus
        pattern={login ? undefined : '[a-zA-Z0-9._@\\-]+'}
        title="Use letters, numbers, periods, underscores, @ or hyphens." />
    </label>
    <label>Password
      <input type="password" name="password" required autoComplete={login ? 'current-password' : 'new-password'}
        minLength={login ? undefined : 12} />
      {!login && <small>At least 12 characters.</small>}
    </label>
  </>
}

export function Welcome({ children }: { children: ReactNode }) {
  return <main className="welcome">
    <div className="panel">
      <div className="scenery"><Brand /></div>
      <div className="welcome-body stack">{children}</div>
    </div>
  </main>
}

export function Setup({ needsKey }: { needsKey: boolean }) {
  const [open, setOpen] = useState(false)
  const [details, setDetails] = useState<FormData | null>()
  const heading = useRef<HTMLHeadingElement>(null)
  useEffect(() => { if (details !== undefined) heading.current?.focus() }, [details])

  return <Welcome>
    <div>
      <div className="eyebrow" id="setup-step">Setup · Step {details ? 2 : 1} of 2</div>
      <h1 ref={heading} tabIndex={-1} aria-describedby="setup-step">{details ? 'Browser access' : 'Welcome to Waystone'}</h1>
    </div>
    <div hidden={!!details}>
      <Form onSave={setDetails}>
        <p>Turn short keywords into destinations right from your address bar.</p>
        <label>Access
          <select value={open ? 'open' : 'secure'} onChange={e => setOpen(e.target.value === 'open')}>
            <option value="secure">Create an administrator account</option>
            <option value="open">Use without signing in</option>
          </select>
        </label>
        {open ? <Alert>Only use this on a trusted private network. Everyone who can reach this installation has full administrator access.</Alert> : <AccountFields />}
        {needsKey && <label>Setup key
          <input name="setupKey" autoComplete="off" required type="password" />
          <small>Enter the WAYSTONE_SETUP_KEY configured on your server.</small>
        </label>}
        <Button type="submit">Continue <ArrowRight /></Button>
      </Form>
    </div>
    {details && <Form onSave={async data => {
      await api('setup', 'POST', {
        username: details.get('username') ?? '', password: details.get('password') ?? '',
        open, anonymous: open || data.has('anonymous'), setupKey: details.get('setupKey') ?? '',
      })
      window.location.replace('/')
    }}>
      <p>You’ll add <kbd>go</kbd> to your browser once. Every new shortcut under it works immediately.</p>
      <div className="inset flex flex-wrap gap-2 items-center justify-center">
        <kbd>go</kbd> <kbd>Space</kbd> <kbd>photos</kbd> <kbd>Enter</kbd>
      </div>
      {open ? <Alert>Anyone with access can edit your shortcuts. You can require sign-in later in Authentication.</Alert> :
        <label className="choice"><input type="checkbox" name="anonymous" />
          <span>Allow shared shortcuts without sign-in
            <small>Personal shortcuts and management still require an account.</small>
          </span>
        </label>}
      <div className="actions">
        <Button variant="outline" onClick={() => setDetails(null)}><ArrowLeft /> Back</Button>
        <Button type="submit">Finish setup <ArrowRight /></Button>
      </div>
    </Form>}
  </Welcome>
}

export function Login({ session }: { session: Session }) {
  const params = new URLSearchParams(location.search)
  const next = loginReturn(params.get('next'))
  const command = lookupCommand(next)
  return <Welcome>
    <h1>Sign in</h1>
    {(session.sessionEnded || command) && <p>
      {session.sessionEnded && 'Your session ended. '}
      {command ? <>Sign in to open <kbd>{command}</kbd>.</> : 'Sign in again to continue.'}
    </p>}
    {params.get('error') === 'oidc' && <Alert>Single sign-on failed. Try again or contact the administrator.</Alert>}
    {session.oidc && <>
      <a className="outline-link" href={'/auth/oidc?next=' + encodeURIComponent(next)}><KeyRound /> Single sign-on</a>
      <div className="divider"><span>or use a local account</span></div>
    </>}
    <Form onSave={async data => {
      await api('login', 'POST', Object.fromEntries(data))
      window.location.replace(next)
    }}>
      <AccountFields login />
      <Button type="submit"><LockKeyhole /> Sign in</Button>
    </Form>
  </Welcome>
}
