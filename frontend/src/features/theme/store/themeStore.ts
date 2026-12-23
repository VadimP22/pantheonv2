import { create } from 'zustand'

export type Theme = 'light' | 'dark'

export const THEME_STORAGE_KEY = 'pantheonv2.theme'

interface ThemeState {
  theme: Theme
  setTheme: (theme: Theme) => void
  toggleTheme: () => void
}

function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
}

const initial: Theme =
  window.localStorage.getItem(THEME_STORAGE_KEY) === 'dark' ? 'dark' : 'light'
applyTheme(initial)

export const useThemeStore = create<ThemeState>((set, get) => ({
  theme: initial,
  setTheme: (theme) => {
    if (get().theme === theme) return
    applyTheme(theme)
    window.localStorage.setItem(THEME_STORAGE_KEY, theme)
    set({ theme })
  },
  toggleTheme: () => {
    const next: Theme = get().theme === 'dark' ? 'light' : 'dark'
    applyTheme(next)
    window.localStorage.setItem(THEME_STORAGE_KEY, next)
    set({ theme: next })
  },
}))