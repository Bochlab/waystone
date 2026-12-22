export const themes = { materia: 'Materia', light: 'Modern light', dark: 'Modern dark' }
export type Theme = keyof typeof themes
export const palettes = ['Classic', 'Mako', 'Crimson', 'Amethyst', 'Midnight', 'Gold']

export function read(key: string) {
  try { return localStorage.getItem('waystone.' + key) } catch { return null }
}

export function save(key: string, value: string) {
  try { localStorage.setItem('waystone.' + key, value) } catch { /* Private browsing can block storage. */ }
}

const saved = read('theme')
export const initialTheme: Theme = saved === 'light' || saved === 'dark' ? saved : 'materia'
const windowColor = read('palette')
export const initialPalette = windowColor && palettes.includes(windowColor) ? windowColor : 'Classic'
export const initialSound = read('sound') === 'on'

let audio: AudioContext | undefined
export function chime() {
  try {
    audio ??= new AudioContext()
    const note = audio.createOscillator()
    const gain = audio.createGain()
    const time = audio.currentTime
    note.frequency.setValueAtTime(660, time)
    note.frequency.setValueAtTime(990, time + 0.05)
    gain.gain.setValueAtTime(0.045, time)
    gain.gain.exponentialRampToValueAtTime(0.0001, time + 0.18)
    note.connect(gain).connect(audio.destination)
    note.start(time)
    note.stop(time + 0.2)
  } catch { /* Sound is optional on unsupported devices. */ }
}
