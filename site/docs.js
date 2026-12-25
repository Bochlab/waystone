// Send old section addresses to their new place.
const moved = JSON.parse(document.querySelector('#article').dataset.moved ?? '{}')
function follow() {
  const key = location.hash.slice(1)
  if (Object.hasOwn(moved, key)) location.replace(moved[key])
}
follow()
window.addEventListener('hashchange', follow)

const chapters = document.querySelector('#chapters')
const mobile = matchMedia('(max-width: 900px)')
const scrollKey = 'waystone-scroll-' + chapters.querySelector('nav').getAttribute('aria-label')

function layout() {
  chapters.open = !mobile.matches
  if (chapters.open) {
    try { chapters.scrollTop = Number(sessionStorage.getItem(scrollKey)) } catch {}
  }
}
window.addEventListener('pagehide', () => {
  if (!mobile.matches) {
    try { sessionStorage.setItem(scrollKey, String(chapters.scrollTop)) } catch {}
  }
})

for (const group of chapters.querySelectorAll('[data-group]')) {
  const key = 'waystone-guide-' + group.dataset.group
  function restore() {
    try { group.open = localStorage.getItem(key) !== 'closed' } catch {}
  }
  restore()
  window.addEventListener('pageshow', event => { if (event.persisted) restore() })
  // A navigation can happen before the browser dispatches the queued toggle event.
  new MutationObserver(() => {
    try {
      if (group.open) localStorage.removeItem(key)
      else localStorage.setItem(key, 'closed')
    } catch {}
  }).observe(group, { attributeFilter: ['open'] })
}
layout()
mobile.addEventListener('change', layout)

const active = chapters.querySelector('[aria-current="page"]')
new ResizeObserver(() => {
  if (!mobile.matches && active.offsetHeight) active.scrollIntoView({ block: 'nearest' })
}).observe(chapters)

const contents = document.querySelector('.contents')
if (contents) {
  const header = document.querySelector('.masthead')
  const sections = [...document.querySelectorAll('article :is(h2,h3)[id]')]
  const links = contents.querySelectorAll('a')
  function pin() {
    contents.classList.toggle('pinned', contents.offsetHeight <= innerHeight - header.offsetHeight - 48)
  }
  function highlight() {
    const top = header.offsetHeight + 30
    const current = sections.findLastIndex(section => section.getBoundingClientRect().top <= top)
    links.forEach((link, index) => {
      if (index === current) link.setAttribute('aria-current', 'location')
      else link.removeAttribute('aria-current')
    })
  }
  new ResizeObserver(pin).observe(contents)
  window.addEventListener('resize', pin)
  highlight()
  window.addEventListener('scroll', highlight, { passive: true })
}
