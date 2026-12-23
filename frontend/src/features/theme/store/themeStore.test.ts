// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest'

function createStorageStub(): Storage {
  const values = new Map<string, string>()

  return {
    get length() {
      return values.size
    },
    clear() {
      values.clear()
    },
    getItem(key) {
      return values.get(key) ?? null
    },
    key(index) {
      return [...values.keys()][index] ?? null
    },
    removeItem(key) {
      values.delete(key)
    },
    setItem(key, value) {
      values.set(key, String(value))
    },
  }
}

async function loadThemeStore() {
  vi.resetModules()
  return import('./themeStore.ts')
}

describe('themeStore', () => {
  beforeEach(() => {
    vi.stubGlobal('localStorage', createStorageStub())
    document.documentElement.removeAttribute('data-theme')
  })

  it('setTheme применяет тему к DOM и localStorage', async () => {
    const { THEME_STORAGE_KEY, useThemeStore } = await loadThemeStore()

    useThemeStore.getState().setTheme('dark')

    expect(useThemeStore.getState().theme).toBe('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')
  })

  it('toggleTheme переключает тему и сохраняет её', async () => {
    const { THEME_STORAGE_KEY, useThemeStore } = await loadThemeStore()

    useThemeStore.getState().toggleTheme()
    expect(useThemeStore.getState().theme).toBe('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')

    useThemeStore.getState().toggleTheme()
    expect(useThemeStore.getState().theme).toBe('light')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('light')
  })

  it('при импорте читает dark из localStorage и применяет к DOM', async () => {
    const { THEME_STORAGE_KEY } = await loadThemeStore()
    window.localStorage.setItem(THEME_STORAGE_KEY, 'dark')

    const { useThemeStore } = await loadThemeStore()

    expect(useThemeStore.getState().theme).toBe('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')
  })

  it('при импорте без сохранённого значения использует light', async () => {
    const { useThemeStore } = await loadThemeStore()

    expect(useThemeStore.getState().theme).toBe('light')
    expect(document.documentElement.dataset.theme).toBe('light')
  })

  it('setTheme не выполняет побочных эффектов, если тема уже установлена', async () => {
    const { THEME_STORAGE_KEY, useThemeStore } = await loadThemeStore()
    useThemeStore.getState().setTheme('dark')
    const setItemSpy = vi.spyOn(window.localStorage, 'setItem')
    const stateBefore = useThemeStore.getState()

    document.documentElement.dataset.theme = 'light'
    useThemeStore.getState().setTheme('dark')

    expect(useThemeStore.getState()).toBe(stateBefore)
    expect(useThemeStore.getState().theme).toBe('dark')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(setItemSpy).not.toHaveBeenCalled()
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')
  })
})
