import { writable } from 'svelte/store'

export type ThemeMode = 'auto' | 'light' | 'dark'
const STORAGE_KEY = 'feishu-mcp-theme'

function readTheme(): ThemeMode {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw === 'light' || raw === 'dark' || raw === 'auto') return raw
  } catch {
    // ignore
  }
  return 'auto'
}

export const theme = writable<ThemeMode>(readTheme())

export function applyTheme(mode: ThemeMode) {
  const root = document.documentElement
  if (mode === 'auto') {
    root.removeAttribute('data-theme')
  } else {
    root.setAttribute('data-theme', mode)
  }
  try {
    localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // ignore
  }
}

export function setTheme(mode: ThemeMode) {
  theme.set(mode)
  applyTheme(mode)
}

export function initTheme() {
  let mode: ThemeMode = 'auto'
  theme.subscribe((v) => (mode = v))()
  applyTheme(mode)
}
