const chapters = document.querySelector('#chapters')
const navigation = document.querySelector('.chapters')
const header = document.querySelector('.masthead')
const mobile = matchMedia('(max-width: 900px)')
const groups = [...chapters.querySelectorAll('nav details')]
const sections = [...document.querySelectorAll('article :is(h2,h3)[id]')]
const contents = document.querySelector('.contents')
const links = document.querySelectorAll('.contents a')

function layout() {
  const selected = groups.find(group => group.name && group.open) || groups.find(group => group.querySelector('[aria-current="page"]'))
  const room = innerHeight - header.offsetHeight - 48
  for (const group of groups) {
    group.removeAttribute('name')
    group.open = true
  }
  if (mobile.matches || navigation.offsetHeight > room) {
    for (const group of groups) {
      group.open = group === selected
      group.name = 'guides'
    }
  }
}
function pin() {
  const room = innerHeight - header.offsetHeight - 48
  for (const el of [navigation, contents]) {
    if (el) el.classList.toggle('pinned', !mobile.matches && el.offsetHeight <= room)
  }
}
function highlight() {
  const top = header.offsetHeight + 30
  const current = sections.findLastIndex(section => section.getBoundingClientRect().top <= top)
  links.forEach((link, index) => {
    if (index === current) link.setAttribute('aria-current', 'location')
    else link.removeAttribute('aria-current')
  })
}
function resize() {
  chapters.open = !mobile.matches
  layout()
}
resize()
mobile.addEventListener('change', resize)
document.fonts.ready.then(() => { if (!mobile.matches) layout() })
new ResizeObserver(pin).observe(navigation)
window.addEventListener('resize', () => {
  if (!mobile.matches) layout()
  pin()
})
highlight()
window.addEventListener('scroll', highlight, { passive: true })
