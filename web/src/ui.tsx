import { useEffect, useId, useLayoutEffect, useRef, useState, type ComponentProps, type ReactNode } from 'react'
import { AlertTriangle, Check, Copy, X } from 'lucide-react'
import { copyText } from './clipboard.js'

// shadcn/ui button adapted for native controls and Waystone's two themes.
export function Button({ variant = 'default', type = 'button', className = '', ...props }:
  ComponentProps<'button'> & { variant?: 'default' | 'outline' | 'ghost' | 'destructive' }) {
  return <button type={type} data-slot="button" data-variant={variant}
    className={'inline-flex items-center justify-center gap-2 rounded-md font-semibold disabled:opacity-50 ' + className}
    {...props} />
}

export function Brand() {
  return <a href="/" className="brand flex items-center gap-2"><img src="/waystone.svg" alt="" width="34" height="38" />Waystone</a>
}

// A refresh can remove the button that just regained focus when its dialog closed.
export function keepListFocus(item: HTMLElement | null) {
  return () => {
    if (!item?.contains(document.activeElement)) return
    item.closest('main')?.querySelector<HTMLButtonElement>('.page-top button')?.focus()
  }
}

export function Alert({ children, focus = false }: { children: ReactNode, focus?: boolean }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => { if (focus) ref.current?.focus() }, [focus])
  return <div ref={ref} tabIndex={focus ? -1 : undefined} className="alert flex items-start gap-2" role="alert"><AlertTriangle size={18} /><span>{children}</span></div>
}

export function Form({ children, onSave, className = '' }: {
  children: ReactNode
  onSave: (data: FormData) => Promise<void> | void
  className?: string
}) {
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)
  return <form method="post" aria-busy={pending} onSubmit={async event => {
    event.preventDefault()
    if (pending) return
    setError('')
    setPending(true)
    try {
      await onSave(new FormData(event.currentTarget, (event.nativeEvent as SubmitEvent).submitter))
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setPending(false)
    }
  }}>
    <fieldset className={'stack ' + className} disabled={pending}>
      {children}
      {error && <Alert focus>{error}</Alert>}
    </fieldset>
  </form>
}

export function Dialog({ title, children, close, className = '', descriptionId }: {
  title: string
  descriptionId?: string
  children: ReactNode
  close: () => void
  className?: string
}) {
  const ref = useRef<HTMLDialogElement>(null)
  const id = useId()
  // Close nested dialogs first so the browser can restore focus to each opener.
  useLayoutEffect(() => {
    const dialog = ref.current!
    dialog.querySelector<HTMLElement>('[data-focus]')?.setAttribute('autofocus', '')
    dialog.showModal()
    return () => {
      dialog.querySelector<HTMLDialogElement>('dialog[open]')?.close()
      dialog.close()
    }
  }, [])
  return <dialog ref={ref} className={'panel ' + className} aria-labelledby={id} aria-describedby={descriptionId} onCancel={e => {
    e.stopPropagation()
    close()
  }}>
    <div className="flex items-center justify-between gap-3 mb-5">
      <h2 id={id}>{title}</h2>
      <Button variant="ghost" className="icon" aria-label="Close" onClick={close}><X /></Button>
    </div>
    {children}
  </dialog>
}

export function Confirm({ title, message, close, action, submit = 'Delete' }: {
  title: string
  message: ReactNode
  close: () => void
  action: () => Promise<void>
  submit?: string
}) {
  const id = useId()
  return <Dialog title={title} close={close} className="compact" descriptionId={id}>
    <Form onSave={action}>
      <p id={id}>{message}</p>
      <div className="actions">
        <Button variant="outline" onClick={close} data-focus>Cancel</Button>
        <Button type="submit" variant="destructive">{submit}</Button>
      </div>
    </Form>
  </Dialog>
}

export function useCopy() {
  const [status, setStatus] = useState('')
  useEffect(() => {
    if (!status) return
    const timer = setTimeout(() => setStatus(''), 2500)
    return () => clearTimeout(timer)
  }, [status])
  async function copy(value: string, select: () => void) {
    if (await copyText(value)) {
      setStatus('Copied')
    } else {
      select()
      setStatus('Use your device’s copy command.')
    }
  }
  const copied = status === 'Copied'
  const message = <small role="status" className={!status || copied ? 'sr-only' : ''}>{status}</small>
  return { copy, copied, message }
}

export function CopyField({ label, value, multiline = false }: {
  label: string
  value: string
  multiline?: boolean
}) {
  const id = useId()
  const { copy, copied, message } = useCopy()
  const Control = multiline ? 'textarea' : 'input'
  function select() {
    const input = document.getElementById(id) as HTMLInputElement | HTMLTextAreaElement
    input.focus()
    input.select()
  }
  return <div className="copy-field">
    <label htmlFor={id}>{label}</label>
    <div className="flex gap-2 items-start">
      <Control id={id} readOnly value={value} onFocus={e => e.target.select()} />
      <Button variant="outline" onClick={() => copy(value, select)} aria-label={'Copy ' + label} title={'Copy ' + label} className="icon">
        {copied ? <Check /> : <Copy />}
      </Button>
    </div>
    {message}
  </div>
}
