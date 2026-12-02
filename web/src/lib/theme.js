// Light/dark theme: the system preference unless the user picked one (stored in localStorage).
import { ref } from 'vue'

const KEY = 'scc-theme' // index.html's pre-paint script repeats this key and the fallback; theme.test.js checks they agree
const THEMES = ['light', 'dark']

function stored() {
  try {
    const v = localStorage.getItem(KEY)
    return THEMES.includes(v) ? v : null
  } catch {
    return null // storage blocked: fall back to the system theme
  }
}

export function initialTheme() {
  return stored() ?? (window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
}

export function setTheme(t) {
  document.documentElement.dataset.theme = t
  try {
    localStorage.setItem(KEY, t)
  } catch {
    /* the choice just won't persist */
  }
}

const theme = ref(initialTheme())

export function useTheme() {
  return {
    theme,
    toggle() {
      theme.value = theme.value === 'dark' ? 'light' : 'dark'
      setTheme(theme.value)
    },
  }
}
