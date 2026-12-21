const address = document.querySelector('#address')
const dialog = document.querySelector('#result')
const shortcuts = {
  photos: ['Immich', 'https://photos.example.com'],
  pics: ['Immich', 'https://photos.example.com'],
  nas: ['Network storage', 'https://nas.example.com'],
}

function preview(provider, query) {
  if (provider === 'go' && Object.hasOwn(shortcuts, query.toLowerCase())) {
    const [name, url] = shortcuts[query.toLowerCase()]
    const detail = query.toLowerCase() === 'pics' ? '“pics” is an alias of “photos”.' : 'The keyword “' + query + '” points directly to this address.'
    return ['Open ' + name, detail, url]
  }
  if (provider === 'repo' && /^[a-z0-9][a-z0-9._-]*$/i.test(query)) {
    return ['Open a repository', 'The repo template adds the project name to the Bochlab organization URL.', 'https://github.com/bochlab/' + query]
  }
  if (query && (provider === 'git' || provider === 'yt')) {
    const site = provider === 'git' ? 'GitHub' : 'YouTube'
    const base = provider === 'git' ? 'https://github.com/search?q=' : 'https://www.youtube.com/results?search_query='
    return ['Search ' + site, 'Waystone inserts your search terms into the ' + site + ' search URL.', base + encodeURIComponent(query)]
  }
  return ['No example matched', 'Try go photos, go pics, go nas, repo waystone, or a search with git or yt.', '']
}

document.querySelector('#command').addEventListener('submit', event => {
  event.preventDefault()
  const [provider, ...words] = address.value.trim().split(/\s+/)
  const query = words.join(' ').toWellFormed()
  const [title, detail, url] = preview(provider.toLowerCase(), query)
  dialog.querySelector('#command-key').textContent = provider || '?'
  dialog.querySelector('#command-query').textContent = query
  dialog.querySelector('h2').textContent = title
  dialog.querySelector('#explanation').textContent = detail
  dialog.querySelector('output').textContent = url
  dialog.querySelector('output').hidden = !url
  dialog.showModal()
})

dialog.querySelector('.close').addEventListener('click', () => dialog.close())
dialog.querySelector('#again').addEventListener('click', () => {
  dialog.close()
  address.focus()
  address.select()
})
document.querySelectorAll('.examples button').forEach(button => {
  button.addEventListener('click', () => {
    address.value = button.textContent
    address.focus()
  })
})

const screenImage = document.querySelector('#screen')
const options = document.querySelectorAll('[data-image]')
options.forEach(button => {
  button.addEventListener('click', () => {
    for (const option of options) option.setAttribute('aria-pressed', String(option === button))
    screenImage.src = button.dataset.image + '.webp'
    screenImage.alt = 'Waystone in the ' + button.textContent + ' theme'
  })
})
