import { copyText } from './clipboard.js'

const header = document.querySelector('.masthead')
new ResizeObserver(() => {
  document.documentElement.style.setProperty('--header-height', header.offsetHeight + 'px')
}).observe(header)

const palette = document.querySelector('#palette')
const preference = 'waystone-palette'

function restorePalette() {
  try {
    const saved = localStorage.getItem(preference)
    if ([...palette.options].some(option => option.value === saved)) palette.value = saved
  } catch {
    // The color picker still works when storage is disabled.
  }
  document.body.dataset.palette = palette.value
}

restorePalette()
window.addEventListener('pageshow', restorePalette)
palette.addEventListener('change', () => {
  document.body.dataset.palette = palette.value
  try { localStorage.setItem(preference, palette.value) } catch {}
})

document.querySelectorAll('[data-copy]').forEach(button => {
  const label = button.textContent
  const code = button.closest('.code, .snippet').querySelector('code')
  let reset
  button.addEventListener('click', async () => {
    if (await copyText(code.textContent)) {
      button.textContent = 'Copied'
    } else {
      window.getSelection().selectAllChildren(code)
      button.textContent = 'Copy manually'
    }
    clearTimeout(reset)
    reset = setTimeout(() => { button.textContent = label }, 2000)
  })
})

const root = document.documentElement.dataset.root
const search = document.querySelector('#search')
const query = document.querySelector('#query')
const results = document.querySelector('#results')
const matches = document.querySelector('#matches')
const message = document.querySelector('#status')
let index, opener
search.hidden = false

async function loadIndex() {
  const [{ default: MiniSearch }, response] = await Promise.all([
    import('./minisearch.js'), fetch(root + 'search.json'),
  ])
  if (!response.ok) throw Error(response.status)
  const items = await response.json()
  const engine = new MiniSearch({
    idField: 'url', fields: ['heading', 'page', 'text'], storeFields: ['page', 'heading', 'url'],
    searchOptions: {
      boost: { heading: 5, page: 2 }, combineWith: 'AND', prefix: true,
      // Put the matching guide and quick start ahead of incidental mentions.
      boostDocument: (url, term) => url === 'docs/' + term + '/' ? 7 : url.startsWith('docs/#') ? 1.6 : 1,
    },
  })
  engine.addAll(items)
  const guides = items.filter(item => !item.url.includes('#') && item.url.startsWith('docs/'))
  return text => {
    if (!text) return guides
    const hits = engine.search(text)
    return hits.length ? hits : engine.search(text, {
      fuzzy: word => word.length >= 6 ? 2 : word.length >= 4 ? 1 : false,
    })
  }
}

async function showResults() {
  results.hidden = false
  const text = query.value.trim()
  if (!index) message.textContent = 'Loading guides…'
  try {
    index ??= loadIndex()
    const find = await index
    if (results.hidden || query.value.trim() !== text) return
    const hits = find(text)
    const visible = text ? hits.slice(0, 12) : hits
    if (!text) message.textContent = 'Browse guides'
    else if (!hits.length) message.textContent = 'No matches. Try “Docker”, “Firefox” or “API”.'
    else if (hits.length > visible.length) message.textContent = 'Top ' + visible.length + ' of ' + hits.length + ' results'
    else message.textContent = hits.length + (hits.length === 1 ? ' result' : ' results')
    matches.replaceChildren()
    for (const hit of visible) {
      const link = document.createElement('a')
      link.href = root + hit.url
      const page = document.createElement('small')
      page.textContent = hit.page
      link.append(page, hit.heading)
      matches.append(link)
    }
    matches.scrollTop = 0
    return matches.firstElementChild
  } catch {
    index = undefined
    message.textContent = 'Search could not load. Type to retry or browse the guides.'
  }
}

function closeSearch() {
  results.hidden = true
  opener = undefined
}
query.addEventListener('focus', showResults)
query.addEventListener('click', () => { if (results.hidden) showResults() })
query.addEventListener('input', showResults)
matches.addEventListener('click', closeSearch)
document.addEventListener('focusin', e => { if (!search.contains(e.target)) closeSearch() })
document.addEventListener('pointerdown', e => { if (!search.contains(e.target)) closeSearch() })
document.addEventListener('keydown', e => {
  if (e.isComposing || e.altKey) return
  const shortcut = (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k'
  if (shortcut || (e.key === '/' && !e.metaKey && !e.ctrlKey && !e.target.closest('input, textarea, select, [contenteditable]'))) {
    e.preventDefault()
    if (!search.contains(e.target) && e.target !== document.body) opener = e.target
    query.focus()
    query.select()
    if (results.hidden) showResults()
  } else if (!results.hidden && e.key === 'Escape') {
    e.preventDefault()
    query.value = ''
    if (opener) opener.focus()
    else query.focus()
    closeSearch()
  } else if (!results.hidden && e.key === 'Enter' && e.target === query) {
    e.preventDefault()
    // Enter can arrive before the first search index download completes.
    showResults().then(first => first?.click())
  } else if (!results.hidden && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
    e.preventDefault()
    const choices = [query, ...matches.children]
    const next = choices.indexOf(e.target) + (e.key === 'ArrowDown' ? 1 : -1)
    choices[(next + choices.length) % choices.length].focus()
  }
})
