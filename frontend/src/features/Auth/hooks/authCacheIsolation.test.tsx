// @vitest-environment jsdom

import { act, useEffect, useRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserDTO } from '../../../shared/generated/dto.ts'
import { login, logout } from '../../../shared/api/auth.ts'
import { authKeys, participantKeys, taskKeys } from '../../../shared/api/keys.ts'
import { useLogin } from '../../../pages/LoginPage/hooks/useLogin.ts'
import { useLogout } from './useLogout.ts'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/auth.ts', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
}))

const loginMock = vi.mocked(login)
const logoutMock = vi.mocked(logout)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function LogoutProbe({ onDone }: { onDone: () => void }) {
  const { mutate } = useLogout()
  const started = useRef(false)
  useEffect(() => {
    if (started.current) return
    started.current = true
    mutate(undefined, { onSuccess: onDone })
  }, [mutate, onDone])
  return null
}

function LoginProbe({ onDone }: { onDone: () => void }) {
  const { mutate } = useLogin()
  const started = useRef(false)
  useEffect(() => {
    if (started.current) return
    started.current = true
    mutate(
      { nickname: 'new-user', password: 'secret', remember: false },
      { onSuccess: onDone },
    )
  }, [mutate, onDone])
  return null
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  logoutMock.mockResolvedValue(undefined)
  loginMock.mockResolvedValue({ id: 2, nickname: 'new-user' } as UserDTO)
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
})

describe('изоляция кэша при смене пользователя', () => {
  it('logout очищает все запросы перед входом другого пользователя', async () => {
    const done = vi.fn()
    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    queryClient.setQueryData(taskKeys.list({ page: 1, mine: true }), {
      items: [],
      total: 0,
      total_all: 1,
      total_mine: 1,
      page: 1,
      page_size: 6,
      total_pages: 0,
    })
    queryClient.setQueryData(participantKeys.me(3), { is_participant: true })
    queryClient.setQueryData(authKeys.me(), { id: 1, nickname: 'old-user' })
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter initialEntries={['/tasks']}>
            <LogoutProbe onDone={done} />
            <LocationProbe />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    await vi.waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe('/login')
    })
    expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
    expect(logoutMock).toHaveBeenCalledTimes(1)
  })

  it('login очищает чужие запросы и устанавливает текущего пользователя', async () => {
    const done = vi.fn()
    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    queryClient.setQueryData(taskKeys.list({ page: 1, mine: true }), {
      items: [],
      total: 0,
      total_all: 1,
      total_mine: 1,
      page: 1,
      page_size: 6,
      total_pages: 0,
    })
    queryClient.setQueryData(participantKeys.me(3), { is_participant: true })
    queryClient.setQueryData(authKeys.me(), { id: 1, nickname: 'old-user' })
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter initialEntries={['/login']}>
            <LoginProbe onDone={done} />
            <LocationProbe />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    await vi.waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(container.querySelector('[data-testid="pathname"]')?.textContent).toBe('/')
    })
    expect(queryClient.getQueryCache().getAll().map((query) => query.queryKey)).toEqual([
      authKeys.me(),
    ])
    expect(queryClient.getQueryData(authKeys.me())).toEqual({ id: 2, nickname: 'new-user' })
    expect(loginMock).toHaveBeenCalledTimes(1)
  })
})
