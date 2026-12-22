import { useId, useRef, useState, type KeyboardEvent } from 'react'
import {
  BookOpen, Box, ChartNoAxesColumn, Check, ChevronDown, Clapperboard, Cloud, CodeXml, Database, Gamepad2, Globe,
  HardDrive, Image, KeyRound, Mail, MapPin, MessageSquare, Music2, Search, Server, Shield, ShoppingCart,
} from 'lucide-react'
import { icons, resolveIcon, searchIcons, suggestions, type IconInput } from './icons'
import { Button, Dialog } from './ui'

const logos = import.meta.glob<string>('./icons/*.svg', { eager: true, import: 'default', query: '?no-inline' })
const symbols: Record<string, [typeof Globe, string]> = {
  'generic-code': [CodeXml, 'violet'],
  'generic-photos': [Image, 'pink'],
  'generic-monitoring': [ChartNoAxesColumn, 'orange'],
  'generic-music': [Music2, 'violet'],
  'generic-video': [Clapperboard, 'pink'],
  'generic-containers': [Box, 'blue'],
  'generic-maps': [MapPin, 'green'],
  'generic-messages': [MessageSquare, 'orange'],
  'generic-books': [BookOpen, 'green'],
  'generic-shopping': [ShoppingCart, 'orange'],
  'generic-games': [Gamepad2, 'violet'],
  'generic-mail': [Mail, 'pink'],
  'generic-storage': [HardDrive, 'blue'],
  'generic-cloud': [Cloud, 'blue'],
  'generic-keys': [KeyRound, 'orange'],
  'generic-security': [Shield, 'green'],
  'generic-database': [Database, 'violet'],
  'generic-server': [Server, 'green'],
  'generic-globe': [Globe, 'blue'],
}

function Icon({ id, deferred }: { id: string, deferred?: boolean }) {
  const [failed, setFailed] = useState('')
  const light = logos['./icons/' + id + '-light.svg']
  const logo = id === 'waystone' ? '/waystone.svg' : logos['./icons/' + id + '.svg']
  const src = light && document.documentElement.dataset.theme !== 'light' ? light : logo
  if (!src || src === failed) {
    const [Symbol, color] = symbols[id] ?? symbols['generic-globe']
    return <span className={'site-icon ' + color} aria-hidden="true"><Symbol /></span>
  }
  return <span className={'site-icon logo' + (light ? ' adaptive' : '')} data-icon={id}>
    <img src={deferred ? undefined : src} data-src={deferred ? src : undefined} alt="" width="28" height="28" loading="lazy" onError={() => setFailed(src)} />
  </span>
}

export function SiteIcon({ item }: { item: IconInput }) {
  return <Icon id={resolveIcon(item)} />
}

interface Selection {
  selected: string
  choose: (id: string) => void
}

// Native lazy loading can request the entire collection inside a scrolling dialog.
function loadVisible(grid: HTMLDivElement) {
  const observer = new IntersectionObserver(entries => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting || !(target instanceof HTMLImageElement)) continue
      target.src = target.dataset.src!
      observer.unobserve(target)
    }
  }, { root: grid.parentElement, rootMargin: '100px' })
  grid.querySelectorAll('img[data-src]').forEach(image => observer.observe(image))
  return () => observer.disconnect()
}

function IconGrid({ ids, title, selected, choose }: Selection & { ids: string[], title: string }) {
  const [active, setActive] = useState(selected)
  const tabStop = ids.includes(active) ? active : ids[0]
  function navigate(event: KeyboardEvent<HTMLDivElement>) {
    const grid = event.currentTarget
    const columns = getComputedStyle(grid).gridTemplateColumns.split(' ').length
    const index = ids.indexOf(tabStop)
    const next: Record<string, number> = {
      ArrowLeft: index - 1, ArrowRight: index + 1, ArrowUp: index - columns, ArrowDown: index + columns,
      Home: 0, End: ids.length - 1,
    }
    if (!Object.hasOwn(next, event.key)) return
    event.preventDefault()
    const button = grid.children[next[event.key]] as HTMLButtonElement | undefined
    if (button) return button.focus()
    const [first, second] = grid.parentElement!.querySelectorAll('.icon-grid')
    if (event.key === 'ArrowDown' && grid === first) second?.querySelector('button')?.focus()
    if (event.key === 'ArrowUp') {
      if (grid === second) first.querySelector('button')?.focus()
      else grid.closest('dialog')?.querySelector('input')?.focus()
    }
  }
  return <div className="icon-grid" ref={loadVisible} role="listbox" aria-label={title} aria-orientation="horizontal" onKeyDown={navigate}>
    {ids.map(id => <button type="button" role="option" key={id} tabIndex={id === tabStop ? 0 : -1}
      aria-selected={id === selected} onFocus={() => setActive(id)} onClick={() => choose(id)}>
      <Icon id={id} deferred />{icons[id].name}
      {selected === id && <Check aria-hidden="true" />}
    </button>)}
  </div>
}

function Picker({ item, selected, choose, close }: Selection & { item: IconInput, close: () => void }) {
  const hint = useId()
  const [query, setQuery] = useState('')
  const [category, setCategory] = useState('All')
  const results = useRef<HTMLDivElement>(null)
  const suggested = suggestions(item)
  const pinned = selected && Object.hasOwn(icons, selected) ? [selected, ...suggested.filter(id => id !== selected)] : suggested
  const showSuggestions = !query.trim() && category === 'All'
  const matches = searchIcons(query).filter(id => category === 'All' || id.startsWith('generic-') === (category === 'Generic'))
  const visible = showSuggestions ? matches.filter(id => !pinned.includes(id)) : matches
  return <Dialog title="Choose icon" close={close} className="icon-picker">
    <div className="stack">
      <div className="input-icon">
        <Search />
        <span className="sr-only" id={hint}>Press Down Arrow to browse results, then use the arrow keys and Enter to choose.</span>
        <input type="search" data-focus aria-label="Search icons" aria-describedby={hint} placeholder="Search icons…"
          autoComplete="off" value={query} onChange={event => setQuery(event.target.value)}
          onKeyDown={event => {
            if (event.nativeEvent.isComposing) return
            if (event.key === 'Escape') {
              event.preventDefault()
              close()
            } else if (event.key === 'Enter') {
              event.preventDefault()
              if (query.trim() && matches.length) choose(matches[0])
            } else if (event.key === 'ArrowDown') {
              event.preventDefault()
              results.current?.querySelector<HTMLButtonElement>('button')?.focus()
            }
          }} />
      </div>
      <div className="flex items-center flex-wrap gap-2" role="group" aria-label="Icon categories">
        {['All', 'Applications', 'Generic'].map(name => <Button key={name}
          variant={category === name ? 'default' : 'outline'} aria-pressed={category === name}
          onClick={() => setCategory(name)}>{name}</Button>)}
        <small role="status" className="ml-auto">{`${matches.length} ${matches.length === 1 ? 'icon' : 'icons'}`}</small>
      </div>
      <div className="icon-results" ref={results} key={category + ':' + query}>
        {showSuggestions && <>
          <h3>{selected ? 'Selected and suggested' : 'Suggested'}</h3>
          <IconGrid title="Suggested icons" ids={pinned} selected={selected} choose={choose} />
          <h3>More icons</h3>
        </>}
        {visible.length ? <IconGrid title="Icon results" ids={visible} selected={selected} choose={choose} />
          : <p>No matching icons. Try another name or category.</p>}
      </div>
      <div className="icon-footer">
        <Button variant="outline" aria-pressed={!selected} onClick={() => choose('')}>
          <Icon id={suggested[0]} />
          <span>{selected ? 'Reset to automatic' : 'Automatic'}<small className="block">{icons[suggested[0]].name}</small></span>
          {!selected && <Check aria-hidden="true" />}
        </Button>
        <a href="https://dashboardicons.com/" target="_blank" rel="noreferrer">Browse Dashboard Icons ↗</a>
      </div>
    </div>
  </Dialog>
}

export function NameField({ item, placeholder, focus }: { item: IconInput, placeholder: string, focus?: boolean }) {
  const [name, setName] = useState(item.name)
  const [icon, setIcon] = useState(item.icon ?? '')
  const [open, setOpen] = useState(false)
  const current = { ...item, name, icon }
  const id = resolveIcon(current)
  const label = 'Choose icon, ' + (icon ? '' : 'automatic, ') + icons[id].name
  return <div className="flex gap-3 items-end">
    <label className="flex-1">Name<input name="name" data-focus={focus} required maxLength={120}
      value={name} onChange={event => setName(event.target.value)} placeholder={placeholder} /></label>
    <div className="icon-field">
      <span>Icon</span>
      <Button className="icon-trigger" variant="outline" title={label} aria-label={label} aria-haspopup="dialog"
        onClick={event => { event.currentTarget.focus(); setOpen(true) }}>
        <Icon id={id} /><ChevronDown aria-hidden="true" />
      </Button>
      <input type="hidden" name="icon" value={icon} />
    </div>
    {open && <Picker item={current} selected={icon} close={() => setOpen(false)}
      choose={id => { setIcon(id); setOpen(false) }} />}
  </div>
}
