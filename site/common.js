import { copyText } from './clipboard.js'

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
