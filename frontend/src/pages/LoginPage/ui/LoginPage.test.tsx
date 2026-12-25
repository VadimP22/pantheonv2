// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import AuthGate from '../../../features/Auth/ui/AuthGate.tsx'
import LoginPage from './LoginPage.tsx'

const storage = vi.hoisted(() => {
  const values = new Map<string, string>()
  const localStorageStub: Storage = {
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
  vi.stubGlobal('localStorage', localStorageStub)
  return localStorageStub
})

const fetchMock = vi.fn<typeof fetch>()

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

function stubLoginError(message: string) {
  fetchMock.mockImplementation(async (input) => {
    const url = getRequestUrl(input)
    if (url === '/api/auth/me') return jsonResponse({ error: 'unauthorized' }, 401)
    if (url === '/api/auth/login') return jsonResponse({ error: message }, 401)
    return jsonResponse({ error: 'not found' }, 404)
  })
}

function stubLoginSuccess() {
  fetchMock.mockImplementation(async (input) => {
    const url = getRequestUrl(input)
    if (url === '/api/auth/me') return jsonResponse({ error: 'unauthorized' }, 401)
    if (url === '/api/auth/login') return jsonResponse({ id: 1, nickname: 'admin' })
    return jsonResponse({ error: 'not found' }, 404)
  })
}

function ProtectedStub() {
  const location = useLocation()
  return (
    <div>
      <span>Защищённый маршрут</span>
      <span data-testid="protected-path">{location.pathname}</span>
      <span data-testid="protected-search">{location.search}</span>
      <span data-testid="protected-hash">{location.hash}</span>
    </div>
  )
}

function renderLogin(initialEntry: string | { pathname: string; state?: unknown } = '/login') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialEntry]}>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route element={<AuthGate />}>
            <Route path="/protected" element={<ProtectedStub />} />
          </Route>
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  document.title = ''
  vi.stubGlobal('localStorage', storage)
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
  stubLoginError('Неверный никнейм или пароль')
})

afterEach(cleanup)

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('LoginPage', () => {
  it('связывает подписи с полями и задаёт name/autocomplete', async () => {
    renderLogin()

    const nickname = await screen.findByLabelText('Никнейм')
    const password = screen.getByLabelText('Пароль')
    const remember = screen.getByRole('checkbox', { name: 'Запомнить меня' })

    expect(nickname).toHaveAttribute('name', 'nickname')
    expect(nickname).toHaveAttribute('autocomplete', 'username')
    expect(password).toHaveAttribute('name', 'password')
    expect(password).toHaveAttribute('autocomplete', 'current-password')
    expect(remember).toHaveAttribute('name', 'remember')
  })

  it('показывает доступную ошибку при пустом submit и фокусирует никнейм', async () => {
    stubLoginError('Укажите никнейм и пароль')
    const user = userEvent.setup()
    renderLogin()

    await user.click(await screen.findByRole('button', { name: 'Войти в Pantheon →' }))
    const alert = await screen.findByRole('alert')
    const nickname = screen.getByLabelText('Никнейм')
    const password = screen.getByLabelText('Пароль')

    expect(alert).toHaveAttribute('id', 'login-error')
    expect(alert).toHaveAttribute('role', 'alert')
    expect(alert).toHaveAttribute('aria-live', 'assertive')
    expect(alert).toHaveAttribute('tabindex', '-1')
    expect(alert.parentElement).not.toHaveAttribute('aria-live')
    expect(nickname).toHaveAttribute('aria-invalid', 'true')
    expect(nickname).toHaveAttribute('aria-describedby', 'login-error')
    expect(password).toHaveAttribute('aria-invalid', 'true')
    expect(password).toHaveAttribute('aria-describedby', 'login-error')
    await waitFor(() => {
      expect(document.activeElement).toBe(nickname)
    })
    expect(document.activeElement).not.toBe(document.body)
  })

  it('показывает ошибку при неверных данных и фокусирует пароль', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.type(await screen.findByLabelText('Никнейм'), 'neo')
    await user.type(screen.getByLabelText('Пароль'), 'wrong')
    await user.click(screen.getByRole('button', { name: 'Войти в Pantheon →' }))

    const alert = await screen.findByRole('alert')
    const password = screen.getByLabelText('Пароль')
    expect(alert).toHaveTextContent('Неверный никнейм или пароль')
    expect(alert).toHaveAttribute('aria-live', 'assertive')
    expect(password).toHaveAttribute('aria-invalid', 'true')
    expect(password).toHaveAttribute('aria-describedby', 'login-error')
    await waitFor(() => {
      expect(document.activeElement).toBe(password)
    })
  })

  it('сбрасывает ошибку при редактировании и снова показывает при новой попытке', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.click(await screen.findByRole('button', { name: 'Войти в Pantheon →' }))
    expect(await screen.findByRole('alert')).toBeInTheDocument()

    await user.type(screen.getByLabelText('Никнейм'), 'neo')
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
    expect(screen.getByLabelText('Никнейм')).not.toHaveAttribute('aria-invalid')
    expect(screen.getByLabelText('Пароль')).not.toHaveAttribute('aria-describedby')

    await user.click(screen.getByRole('button', { name: 'Войти в Pantheon →' }))
    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })

  it('устанавливает заголовок и не сбрасывает его при размонтировании', async () => {
    const { unmount } = renderLogin()

    await screen.findByLabelText('Никнейм')
    expect(document.title).toBe('Вход — Pantheon')
    unmount()
    expect(document.title).toBe('Вход — Pantheon')
  })

  it('возвращает на исходный защищённый маршрут после входа', async () => {
    stubLoginSuccess()
    const user = userEvent.setup()
    renderLogin('/protected?x=1#section')

    await user.type(await screen.findByLabelText('Никнейм'), 'admin')
    await user.type(screen.getByLabelText('Пароль'), 'admin')
    await user.click(screen.getByRole('button', { name: 'Войти в Pantheon →' }))

    expect(
      await screen.findByText('Защищённый маршрут', {}, { timeout: 4_000 }),
    ).toBeInTheDocument()
    expect(screen.getByTestId('protected-path')).toHaveTextContent('/protected')
    expect(screen.getByTestId('protected-search')).toHaveTextContent('?x=1')
    expect(screen.getByTestId('protected-hash')).toHaveTextContent('#section')
  })
})
