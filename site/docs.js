const chapters = document.querySelector('#chapters')
const mobile = matchMedia('(max-width: 900px)')
function layout() { chapters.open = !mobile.matches }
layout()
mobile.addEventListener('change', layout)

const sections = [...document.querySelectorAll('article :is(h2,h3)[id]')]
const links = document.querySelectorAll('.contents a')
function highlight() {
  const current = sections.findLastIndex(section => section.getBoundingClientRect().top <= 60)
  links.forEach((link, index) => {
    if (index === current) link.setAttribute('aria-current', 'location')
    else link.removeAttribute('aria-current')
  })
}
highlight()
window.addEventListener('scroll', highlight, { passive: true })

const root = document.documentElement.dataset.root
const search = document.querySelector('#search')
const query = document.querySelector('#query')
const matches = document.querySelector('#matches')
const message = document.querySelector('#status')
let index

function showResults() {
  if (!index) return
  const words = query.value.toLowerCase().trim().split(/\s+/).filter(Boolean)
  const hits = words.length
    ? index.filter(item => words.every(word => item.full.includes(word)))
      .sort((a, b) => score(b) - score(a))
    : index.filter(item => !item.url.includes('#'))
  function score(item) {
    return words.filter(word => item.heading.toLowerCase().includes(word)).length
  }
  matches.replaceChildren()
  message.textContent = !words.length ? 'Browse guides' : !hits.length
    ? 'No matches. Try “Docker”, “Firefox” or “API”.'
    : hits.length + (hits.length === 1 ? ' result' : ' results')
  for (const hit of hits) {
    const link = document.createElement('a')
    link.href = root + hit.url
    const page = document.createElement('small')
    page.textContent = hit.page
    link.append(page, hit.heading)
    matches.append(link)
  }
}

async function openSearch() {
  search.showModal()
  query.select()
  if (!index) {
    message.textContent = 'Loading guides…'
    try {
      const response = await fetch(root + 'search.json')
      if (!response.ok) throw Error(response.status)
      const items = await response.json()
      index = items.map(item => ({
        ...item, full: (item.page + ' ' + item.heading + ' ' + item.text).toLowerCase(),
      }))
    } catch {
      message.textContent = 'Search could not load. Reopen to try again or browse the guides.'
    }
  }
  showResults()
}

document.querySelector('#search-docs').addEventListener('click', openSearch)
search.querySelector('.close').addEventListener('click', () => search.close())
query.addEventListener('input', showResults)
matches.addEventListener('click', event => {
  if (event.target.closest('a')) search.close()
})
document.addEventListener('keydown', event => {
  if (!search.open && (event.key === '/' || ((event.metaKey || event.ctrlKey) && event.key === 'k'))) {
    event.preventDefault()
    openSearch()
  }
})
search.addEventListener('keydown', event => {
  if (event.key === 'Enter' && event.target === query) matches.firstElementChild?.click()
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  event.preventDefault()
  const choices = [query, ...matches.children]
  const next = choices.indexOf(event.target) + (event.key === 'ArrowDown' ? 1 : -1)
  choices[(next + choices.length) % choices.length].focus()
})
