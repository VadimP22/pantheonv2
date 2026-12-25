// @vitest-environment jsdom

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.tsx'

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

function renderApp(initialPath: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialPath]}>
        <App />
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  stubAuthenticatedFetch()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(cleanup)

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('App routing', () => {
  it('показывает 404 на неизвестном пути и возвращает на главную', async () => {
    const user = userEvent.setup()
    renderApp('/missing/deep/path')

    const notFound = await screen.findByRole(
      'region',
      { name: 'Страница не найдена' },
      { timeout: 5000 },
    )
    expect(within(notFound).getByText('404')).toBeInTheDocument()
    expect(within(notFound).getByText('/missing/deep/path')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/missing/deep/path')

    const homeButton = within(notFound).getByRole('button', { name: 'На главную' })
    await user.click(homeButton)

    expect(
      await screen.findByText(
        'Сводка по наличию и движению запасов на складах.',
        {},
        { timeout: 5000 },
      ),
    ).toBeInTheDocument()
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/')
    })
    expect(document.body).not.toHaveTextContent('Страница не найдена')
  })

  it('проверяет login-маршрут по контракту авторизации', async () => {
    renderApp('/login')

    await waitFor(
      () => {
        expect(screen.getByTestId('pathname').textContent).toBe('/')
      },
      { timeout: 5000 },
    )
    expect(fetchMock).toHaveBeenCalledWith('/api/auth/me', undefined)

    cleanup()
    fetchMock.mockClear()
    fetchMock.mockImplementation(async (input) => {
      const url = getRequestUrl(input)
      if (url === '/api/auth/me') {
        return jsonResponse({ error: 'unauthorized' }, 401)
      }
      return jsonResponse({ error: 'not found' }, 404)
    })
    renderApp('/login')

    expect(await screen.findByText('Войти в штаб', {}, { timeout: 5000 })).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/login')
    expect(fetchMock).toHaveBeenCalledWith('/api/auth/me', undefined)

    cleanup()
    fetchMock.mockClear()
    fetchMock.mockImplementation(async (input) => {
      const url = getRequestUrl(input)
      if (url === '/api/auth/me') {
        return jsonResponse({ error: 'server error' }, 500)
      }
      return jsonResponse({ error: 'not found' }, 404)
    })
    renderApp('/login')

    expect(await screen.findByText('Войти в штаб', {}, { timeout: 5000 })).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/login')
    expect(fetchMock).toHaveBeenCalledWith('/api/auth/me', undefined)

    cleanup()
    stubAuthenticatedFetch()
    fetchMock.mockClear()
    renderApp('/login?from=%2Fprojects')

    await waitFor(
      () => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
      },
      { timeout: 5000 },
    )
    expect(fetchMock).toHaveBeenCalledWith('/api/auth/me', undefined)
  })

  it('сохраняет существующий защищённый маршрут', async () => {
    renderApp('/projects')

    expect(
      await screen.findByText('Большие планы. Общий мир.', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
    expect(document.body).not.toHaveTextContent('Страница не найдена')
  })

  it('перенаправляет неавторизованного пользователя с неизвестного пути на /login', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = getRequestUrl(input)
      if (url === '/api/auth/me') {
        return jsonResponse({ error: 'unauthorized' }, 401)
      }
      return jsonResponse({ error: 'access denied' }, 403)
    })

    renderApp('/unknown')

    expect(await screen.findByText('Войти в штаб', {}, { timeout: 5000 })).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/login')
    expect(document.body).not.toHaveTextContent('Страница не найдена')
  })
})
