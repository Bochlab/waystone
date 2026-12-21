const address = document.querySelector('#address')
const result = document.querySelector('output')

function preview() {
  const [provider, ...words] = address.value.trim().split(/\s+/)
  const query = words.join(' ')
  const encoded = encodeURIComponent(query)
  let url
  switch (provider.toLowerCase()) {
    case 'go':
      if (['photos', 'pics'].includes(words[0]?.toLowerCase())) url = 'https://photos.example.com'
      if (words[0]?.toLowerCase() === 'nas') url = 'https://nas.example.com'
      break
    case 'git': if (query) url = 'https://github.com/search?q=' + encoded; break
    case 'yt': if (query) url = 'https://www.youtube.com/results?search_query=' + encoded; break
    case 'repo': if (/^[a-z0-9][a-z0-9._-]*$/i.test(query)) url = 'https://github.com/bochlab/' + encoded
  }
  result.textContent = url || 'Try go photos, go nas, repo waystone, or a search with git or yt.'
}

document.querySelector('#command').addEventListener('submit', event => {
  event.preventDefault()
  preview()
})
address.addEventListener('input', preview)
document.querySelectorAll('.examples button').forEach(button => {
  button.addEventListener('click', () => {
    address.value = button.textContent
    preview()
    address.focus()
  })
})

const palette = document.querySelector('#palette')
function applyPalette() {
  document.body.dataset.palette = palette.value
}
palette.addEventListener('change', applyPalette)
applyPalette()

const screenImage = document.querySelector('#screen')
const options = document.querySelectorAll('[data-image]')
options.forEach(button => {
  button.addEventListener('click', () => {
    for (const option of options) option.setAttribute('aria-pressed', String(option === button))
    screenImage.src = button.dataset.image + '.webp'
    screenImage.alt = 'Waystone in the ' + button.textContent + ' theme'
  })
})

document.querySelector('#copy').addEventListener('click', async event => {
  const button = event.currentTarget
  const code = document.querySelector('#docker')
  try {
    await navigator.clipboard.writeText(code.textContent)
    button.textContent = 'Copied'
  } catch {
    window.getSelection().selectAllChildren(code)
    button.textContent = 'Selected'
  }
  setTimeout(() => { button.textContent = 'Copy' }, 2000)
})
