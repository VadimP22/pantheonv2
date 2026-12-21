// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.hoisted(() => {
  const values = new Map<string, string>()
  const storage: Storage = {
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
  vi.stubGlobal('localStorage', storage)
})

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function getRequestUrl(input: RequestInfo | URL) {
  if (typeof input === 'string') return input
  if (input instanceof URL) return input.toString()
  return input.url
}

const fetchMock = vi.fn<typeof fetch>()

function stubAuthenticatedFetch() {
  fetchMock.mockImplementation(async (input) => {
    const url = getRequestUrl(input)

    if (url === '/api/auth/me') {
      return jsonResponse({ id: 1, nickname: 'tester' })
    }
    if (url === '/api/users/count') {
      return jsonResponse({ count: 0 })
    }
    if (url.startsWith('/api/projects')) {
      return jsonResponse({ items: [], total: 0, page: 1, page_size: 1 })
    }
    if (url.startsWith('/api/tasks')) {
      return jsonResponse({ items: [], total: 0, page: 1, page_size: 1 })
    }
    if (url.startsWith('/api/stockpiles')) {
      return jsonResponse({ items: [], total: 0, page: 1, page_size: 1 })
    }

    return jsonResponse({ error: 'not found' }, 404)
  })
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

function renderApp(initialPath: string) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[initialPath]}>
          <App />
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  mountedRoot = root
  mountedContainer = container
  return { container, root }
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(() => {
    expect(container.textContent).toContain(text)
  })
}

beforeEach(() => {
  stubAuthenticatedFetch()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
  vi.unstubAllGlobals()
})

describe('App routing', () => {
  it('показывает 404 на неизвестном пути и возвращает на главную', async () => {
    const { container } = renderApp('/missing/deep/path')

    await waitForText(container, 'Страница не найдена')
    expect(container.textContent).toContain('404')
    expect(container.textContent).toContain('/missing/deep/path')
    expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/missing/deep/path',
    )

    const homeButton = getButtonByText(container, 'На главную')
    expect(homeButton).toBeDefined()

    act(() => {
      homeButton?.click()
    })

    await vi.waitFor(() => {
      expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe('/')
    })
    await waitForText(container, 'Сводка по наличию и движению запасов на складах.')
    expect(container.textContent).not.toContain('Страница не найдена')
  })

  it('оставляет /login публичным и не запрашивает текущего пользователя', async () => {
    const { container } = renderApp('/login')

    await waitForText(container, 'Войти в штаб')
    expect(container.textContent).not.toContain('Страница не найдена')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('сохраняет существующий защищённый маршрут', async () => {
    const { container } = renderApp('/projects')

    await waitForText(container, 'Большие планы. Общий мир.')
    expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe('/projects')
    expect(container.textContent).not.toContain('Страница не найдена')
  })

  it('перенаправляет неавторизованного пользователя с неизвестного пути на /login', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = getRequestUrl(input)
      if (url === '/api/auth/me') {
        return jsonResponse({ error: 'unauthorized' }, 401)
      }
      return jsonResponse({ error: 'access denied' }, 403)
    })

    const { container } = renderApp('/unknown')

    await waitForText(container, 'Войти в штаб')
    expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe('/login')
    expect(container.textContent).not.toContain('Страница не найдена')
  })
})
