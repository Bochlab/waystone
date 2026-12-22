const demo = document.querySelector('#demo')
const palette = document.querySelector('#palette')
function previewColor() {
  demo.dataset.palette = palette.value
}
palette.addEventListener('change', previewColor)
window.addEventListener('pageshow', previewColor)

const address = document.querySelector('#address')
const examples = document.querySelectorAll('.examples button')
const shortcuts = {
  photos: ['Immich', 'https://photos.example.com'],
  nas: ['Network storage', 'https://nas.example.com'],
}

function preview(provider, query) {
  const key = query.toLowerCase()
  if (provider === 'go' && key === 'pics') return ['Opens Immich via alias', shortcuts.photos[1]]
  if (provider === 'go' && Object.hasOwn(shortcuts, key)) {
    const [name, url] = shortcuts[key]
    return ['Opens ' + name, url]
  }
  const repo = /^repo ([a-z0-9][a-z0-9._-]*) ([a-z0-9][a-z0-9._-]*)$/i.exec(query)
  if (provider === 'go' && repo) {
    return ['Opens a repository', 'https://github.com/' + repo[1] + '/' + repo[2]]
  }
  if (query && provider === 'git') return ['Searches GitHub', 'https://github.com/search?q=' + encodeURIComponent(query)]
  if (query && provider === 'yt') return ['Searches YouTube', 'https://www.youtube.com/results?search_query=' + encodeURIComponent(query)]
  return [query ? 'No matching example' : 'Enter a destination', 'Try go photos or go pics']
}

function showDestination() {
  const [provider, ...words] = address.value.trim().split(/\s+/)
  const [action, destination] = preview(provider.toLowerCase(), words.join(' ').toWellFormed())
  document.querySelector('#action').textContent = action
  document.querySelector('#destination').textContent = destination
  for (const button of examples) {
    button.setAttribute('aria-pressed', String(address.value.trim() === button.textContent))
  }
}

address.addEventListener('input', showDestination)
examples.forEach(button => {
  button.addEventListener('click', () => {
    address.value = button.textContent
    showDestination()
  })
})
showDestination()

const screenImage = document.querySelector('#screen')
const themes = document.querySelectorAll('[data-image]')
for (const button of themes) {
  button.addEventListener('click', () => {
    for (const option of themes) option.setAttribute('aria-pressed', String(option === button))
    screenImage.src = button.dataset.image + '.webp'
    screenImage.alt = 'Waystone in the ' + button.textContent + ' theme'
  })
}
