/** @param {string} text */
export async function copyText(text) {
  try {
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Some browsers expose the API but reject writes.
  }

  // Plain HTTP needs the selection-based command. Keep highlighted code plain text.
  const previous = document.activeElement
  const field = document.createElement('textarea')
  field.readOnly = true
  field.value = text
  field.style.position = 'fixed'
  field.style.opacity = '0'
  const parent = document.querySelector('dialog[open]') ?? document.body
  parent.append(field)
  try {
    field.focus({ preventScroll: true })
    field.select()
    return document.execCommand('copy')
  } catch {
    return false
  } finally {
    field.remove()
    if (previous instanceof HTMLElement) previous.focus({ preventScroll: true })
  }
}
