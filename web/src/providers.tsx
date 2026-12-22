import { useState } from 'react'
import { ArrowRight, Globe, LayoutGrid, Monitor, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { api } from './api'
import { chromePolicy, exampleQuery, exampleShortcut, keywordPattern, searchPath, type Catalog, type Provider } from './model'
import { presets, type Preset } from './presets'
import { NameField, SiteIcon } from './icon-picker'
import { Button, Confirm, CopyField, Dialog, Form, keepListFocus } from './ui'

const all = Object.values(presets).flat()
const groups: Record<string, Preset[]> = {
  Popular: ['g', 'yt', 'git', 'docker', 'pve', 'pves', 'ha', 'selfhst', 'ddg']
    .flatMap(key => all.filter(t => t.key === key)),
  All: all,
  ...presets,
}

function Templates({ providers, add }: { providers: Provider[], add: (t: Preset) => void }) {
  const [category, setCategory] = useState('Popular')
  const [query, setQuery] = useState('')
  const term = query.trim().toLowerCase()
  const installed = new Set(providers.map(p => p.template))
  const available = all.filter(t => !installed.has(t.template))
  const keys = new Set(providers.map(p => p.key))
  const matches = (term ? all : groups[category]).filter(t =>
    !installed.has(t.template) && (t.name.toLowerCase().includes(term) || t.key.includes(term)))
  return <section className="panel stack">
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h2><LayoutGrid />Provider templates</h2>
      <div className="input-icon w-full sm:w-76">
        <Search />
        <input type="search" aria-label="Search provider templates" placeholder="Search all categories…"
          value={query} onChange={e => setQuery(e.target.value)} />
      </div>
    </div>
    {term ? <div className="flex flex-wrap items-center justify-between gap-2">
      <p role="status">{matches.length ? `${matches.length} ${matches.length === 1 ? 'match' : 'matches'} across all categories` : 'No matches. Providers you’ve added are listed above.'}</p>
      <Button variant="outline" onClick={() => setQuery('')}>Clear search</Button>
    </div> :
      <div className="template-categories flex flex-wrap gap-2" role="group" aria-label="Template categories">
        {Object.keys(groups).map(name => <Button key={name} variant={category === name ? 'default' : 'outline'}
          aria-pressed={category === name} onClick={() => setCategory(name)}>{name === 'All' ? 'All (' + available.length + ')' : name}</Button>)}
      </div>}
    {!term && !matches.length && <p>All templates in this category are already in use.</p>}
    {!!matches.length && <div className="favorite-grid">
      {matches.map(t => {
        const key = keys.has(t.key) ? '' : t.key
        return <button className="tile" key={t.key} ref={keepListFocus} onClick={() => add({ ...t, key })}>
          <SiteIcon item={t} /><span className="min-w-0 flex-1"><strong>{t.name}</strong><small className="block">{key || 'Choose shortcut'}</small></span><Plus />
        </button>
      })}
    </div>}
  </section>
}

function fallback(template: string) {
  if (!template.trim()) return 'Local suggestions for signed-in users'
  try {
    const url = new URL(template)
    if (url.hostname && ['http:', 'https:'].includes(url.protocol)) return 'Unmatched searches go to ' + url.hostname
  } catch { /* The URL may be incomplete while typing. */ }
  return 'Enter an HTTP or HTTPS search URL.'
}

function ProviderEditor({ initial, close, catalog }: {
  initial: Provider | Preset
  close: () => void
  catalog: Catalog
}) {
  const existing = 'id' in initial ? initial : null
  const [key, setKey] = useState(initial.key)
  const [template, setTemplate] = useState(initial.template)
  const [remove, setRemove] = useState(false)
  const path = existing ? 'providers/' + existing.id : 'providers'
  return <Dialog title={existing ? 'Edit provider' : 'New provider'} close={close}>
    <Form onSave={async data => {
      await api(path, existing ? 'PUT' : 'POST', {
        editVersion: existing?.editVersion, key, name: data.get('name'), icon: data.get('icon'), template: data.get('template'), enabled: data.has('enabled'),
      }, { account: catalog.account })
      catalog.refresh(existing ? 'Provider updated' : 'Provider created')
      close()
    }}>
      <NameField item={{ name: initial.name, icon: existing?.icon, key, template }} placeholder="GitHub" focus />
      <label>Shortcut
        <input required maxLength={64} value={key} pattern={keywordPattern} readOnly={existing?.key === 'go'} autoCapitalize="none"
          onChange={e => setKey(e.target.value.toLowerCase())} placeholder={initial.name && !initial.key ? 'Choose a shortcut' : 'git'} />
        <small>{existing?.key === 'go' ? 'Choose any available keyword in your browser. Keep /s/go in its URL.' :
          initial.name && !initial.key ? 'The suggested shortcut is taken. Choose a different one.' :
          existing && key !== existing.key ? 'Changing this shortcut requires updating browser settings.' :
          'Type this first in the address bar, then press Space.'}</small>
      </label>
      <label>Search URL
        <input name="template" type="url" maxLength={4096} pattern="https?://.+" value={template}
          onChange={e => setTemplate(e.target.value)} aria-describedby="fallback"
          autoCapitalize="none" spellCheck={false} placeholder="https://github.com/search?q={q}" />
        <small>Use {'{q}'} for the full query. Leave empty to keep searches local.</small>
      </label>
      <div id="fallback" className="inset" role="status">
        <strong>{fallback(template)}</strong>
        {key === 'go' && template.trim() && <p className="mt-2">Enabling this search sends the full query, including typos and unavailable discovered keywords, to that site. This can reveal private names.</p>}
      </div>
      <label className="choice"><input type="checkbox" name="enabled" defaultChecked={existing?.enabled ?? true} />Enabled</label>
      <div className="actions">
        {existing && existing.key !== 'go' && <Button variant="ghost" className="danger mr-auto" aria-label="Delete provider" title="Delete provider" onClick={() => setRemove(true)}><Trash2 /></Button>}
        <Button variant="outline" onClick={close}>Cancel</Button>
        <Button type="submit">{existing ? 'Save changes' : 'Create provider'}</Button>
      </div>
    </Form>
    {existing && remove && <Confirm title="Delete provider?" close={() => setRemove(false)}
      message={'This will stop searches under ' + existing.key + '. Move or delete all shortcuts under this provider first.'}
      action={async () => {
        await api(path, 'DELETE', undefined, { account: catalog.account })
        catalog.refresh('Provider deleted')
        close()
      }} />}
  </Dialog>
}

export function Providers({ catalog }: { catalog: Catalog }) {
  const [edit, setEdit] = useState<Provider | Preset | null>(null)
  return <>
    <header className="page-top">
      <h1>Providers</h1>
      {catalog.admin && <Button onClick={() => setEdit({ name: '', key: '', template: '' })}><Plus />New provider</Button>}
    </header>
    <section className="panel">
      <h2><Globe />Search providers</h2>
      <p className="mt-2">Each provider gets one browser shortcut. Waystone checks your saved keywords before using the search URL.</p>
      <ul className="providers mt-4">
        {catalog.providers.map(p => <li className="line" key={p.id} ref={keepListFocus}>
          <SiteIcon item={p} />
          <div className="flex-1 min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <strong>{p.name}</strong><kbd>{p.key}</kbd>{!p.enabled && <small>Disabled</small>}
            </div>
            <small className="block">{fallback(p.template)}</small>
          </div>
          <span className="uses">{p.uses.toLocaleString()} <small>{p.uses === 1 ? 'use' : 'uses'}</small></span>
          {p.enabled && <a href={'#browser/' + p.key} className="icon" title="Browser setup" aria-label={'Set up ' + p.name}><Monitor /></a>}
          {catalog.admin && <Button variant="ghost" className="icon" onClick={() => setEdit(p)} aria-label={'Edit ' + p.name} title="Edit provider"><Pencil /></Button>}
        </li>)}
      </ul>
    </section>
    {catalog.admin && <Templates providers={catalog.providers} add={setEdit} />}
    {edit && <ProviderEditor initial={edit} catalog={catalog} close={() => setEdit(null)} />}
  </>
}

const chrome = {
  name: 'Chrome & Chromium',
  settings: 'chrome://settings/searchEngines',
  guide: 'chrome-and-chromium',
  add: <>Under <strong>Site search</strong>, choose <strong>Add</strong>.</>,
  nameLabel: 'Name',
  save: 'Add',
}

const browsers = [
  chrome,
  {
    name: 'Edge',
    settings: 'edge://settings/privacy/services/search/searchEngines',
    guide: 'edge',
    add: <>Under <strong>Address bar search engines</strong>, choose <strong>Add search engine</strong>.</>,
    nameLabel: 'Search engine',
    save: 'Add',
  },
  {
    name: 'Firefox',
    settings: 'about:preferences#search',
    guide: 'firefox',
    add: <>Under <strong>Additional search engines</strong>, choose <strong>Add search engine</strong>. Older versions use Search Shortcuts → Add.</>,
    nameLabel: 'Search engine name',
    save: 'Add Engine',
  },
  { ...chrome, name: 'Brave', settings: 'brave://settings/searchEngines' },
] as const

export function BrowserSetup({ catalog, selected }: { catalog: Catalog, selected?: string }) {
  const active = catalog.providers.filter(p => p.enabled)
  const provider = active.find(p => p.key === selected) || active.find(p => p.key === 'go') || active[0]
  const item = exampleShortcut(catalog, provider?.key)
  const example = item ? exampleQuery(item) : provider?.template ? 'waystone' : ''
  const [browser, setBrowser] = useState(() =>
    browsers[navigator.userAgent.includes('Firefox/') ? 2 : navigator.userAgent.includes('Edg/') ? 1 : 0])
  const firefox = browser.name === 'Firefox'
  const searchURL = provider && <CopyField label="URL" value={location.origin + '/s/' + provider.key + '?q=%s'} />
  return <>
    <header className="page-top"><h1>Browser setup</h1></header>
    {!provider ? <section className="panel">Enable a <a href="#providers">provider</a> first.</section> : <>
      <section className="panel stack">
        <h2><Monitor />Choose your browser</h2>
        <div className="flex flex-wrap gap-2">
          {browsers.map(b => <Button key={b.name} variant={browser === b ? 'default' : 'outline'}
            aria-pressed={browser === b} onClick={() => setBrowser(b)}>{b.name}</Button>)}
        </div>
        <div className="browser-grid">
          <div className="stack">
            <ol className="instructions">
              <li>Open a new tab. Paste this into the address bar and press Enter.
                <CopyField label="Settings address" value={browser.settings} />
              </li>
              <li>{browser.add}</li>
              <li>Copy the three fields in order. Keep <code>%s</code> in the URL and select <strong>{browser.save}</strong>.</li>
            </ol>
            <a href={'https://waystone.bochlab.dev/docs/browser/#' + browser.guide} target="_blank" rel="noreferrer">Walkthrough with screenshots ↗</a>
            <p className="hint">You can use any available {firefox ? 'keyword' : 'shortcut'} in your browser{provider.key === 'go' && <>, like <kbd>ws</kbd> instead of <kbd>go</kbd></>}. Keep the URL unchanged.</p>
          </div>
          <div className="stack inset">
            <label>Provider
              <select value={provider.key} onChange={e => { location.hash = 'browser/' + e.target.value }}>
                {active.map(p => <option key={p.id} value={p.key}>{p.name} · {p.key}</option>)}
              </select>
            </label>
            <CopyField label={browser.nameLabel} value={provider.name} />
            {firefox && searchURL}
            <CopyField label={firefox ? 'Keyword' : 'Shortcut'} value={provider.key} />
            {!firefox && searchURL}
          </div>
        </div>
        <div className="flex flex-wrap gap-2 items-center">
          In a new tab, try the address bar <ArrowRight /><kbd>{provider.key}</kbd><kbd>{firefox ? 'Space' : 'Space or Tab'}</kbd>
          <kbd>{example || 'your keyword'}</kbd><kbd>Enter</kbd>
        </div>
        {example ? <p>Set up each provider once. New shortcuts under it work right away.</p> :
          <p><a href="#shortcuts">Create a shortcut</a> under {provider.key} to try it.</p>}
        <details>
          <summary>Troubleshoot a shortcut</summary>
          <div className="stack mt-4">
            {example && <>
              <p>This direct test opens the destination and counts a visit. Only typing the command in the address bar checks browser setup.</p>
              <CopyField label="Test URL" value={location.origin + searchPath(provider.key, example)} />
            </>}
            <p><strong>The URL works, but a web search opens from the address bar.</strong> Check that the browser keyword is unique and the saved URL contains <code>%s</code>. {firefox ? 'Press Space after the keyword.' : 'Try Tab after the shortcut.'}</p>
            <p><strong>Waystone opens.</strong> Sign in with the account that owns the shortcut. Check its provider and spelling in <a href="#shortcuts">Shortcuts</a>.</p>
            <p><strong>The server is unreachable.</strong> Use the address you can open from this device. A localhost URL only works on the host running Waystone.</p>
          </div>
        </details>
      </section>
      <section className="panel">
        <details>
          <summary>Managed Chrome &amp; Google Workspace</summary>
          <div className="stack mt-4">
            <p>In the Google Admin console, open Devices → Chrome → Settings → Users &amp; browsers. Select the organizational unit, find Site search, and add each entry’s name, shortcut and URL. Save and verify in <code>chrome://policy</code>.</p>
            <p>Use <code>{'{searchTerms}'}</code> for managed browsers. The JSON below includes all enabled providers. Check that each device can reach this address.</p>
            <CopyField label="Chrome SiteSearchSettings policy" multiline value={JSON.stringify(chromePolicy(location.origin, active), null, 2)} />
            <a href="https://chromeenterprise.google/policies/#SiteSearchSettings" target="_blank" rel="noreferrer">Chrome policy reference ↗</a>
          </div>
        </details>
      </section>
    </>}
  </>
}
