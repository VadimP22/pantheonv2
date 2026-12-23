// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import type { ReactNode } from 'react'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserDTO } from '../../../shared/generated/dto.ts'
import { login, logout } from '../../../shared/api/auth.ts'
import { authKeys, participantKeys, taskKeys } from '../../../shared/api/keys.ts'
import { useLogin } from '../../../pages/LoginPage/hooks/useLogin.ts'
import { useLogout } from './useLogout.ts'

vi.mock('../../../shared/api/auth.ts', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
}))

const loginMock = vi.mocked(login)
const logoutMock = vi.mocked(logout)

function createWrapper(queryClient: QueryClient, initialPath: string) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[initialPath]}>{children}</MemoryRouter>
      </QueryClientProvider>
    )
  }
}

beforeEach(() => {
  logoutMock.mockResolvedValue(undefined)
  loginMock.mockResolvedValue({ id: 2, nickname: 'new-user' } as UserDTO)
})

afterEach(cleanup)

describe('изоляция кэша при смене пользователя', () => {
  it('logout очищает все запросы перед входом другого пользователя', async () => {
    const done = vi.fn()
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

    const { result } = renderHook(
      () => {
        const { mutate } = useLogout()
        const location = useLocation()
        return { mutate, pathname: location.pathname }
      },
      { wrapper: createWrapper(queryClient, '/tasks') },
    )

    act(() => {
      result.current.mutate(undefined, { onSuccess: done })
    })

    await waitFor(
      () => {
        expect(done).toHaveBeenCalledTimes(1)
        expect(result.current.pathname).toBe('/login')
      },
      { timeout: 4_000 },
    )
    expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
    expect(logoutMock).toHaveBeenCalledTimes(1)
  })

  it('login очищает чужие запросы и устанавливает текущего пользователя', async () => {
    const done = vi.fn()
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

    const { result } = renderHook(
      () => {
        const { mutate } = useLogin()
        const location = useLocation()
        return { mutate, pathname: location.pathname }
      },
      { wrapper: createWrapper(queryClient, '/login') },
    )

    act(() => {
      result.current.mutate(
        { nickname: 'new-user', password: 'secret', remember: false },
        { onSuccess: done },
      )
    })

    await waitFor(
      () => {
        expect(done).toHaveBeenCalledTimes(1)
        expect(result.current.pathname).toBe('/')
      },
      { timeout: 4_000 },
    )
    expect(queryClient.getQueryCache().getAll().map((query) => query.queryKey)).toEqual([
      authKeys.me(),
    ])
    expect(queryClient.getQueryData(authKeys.me())).toEqual({ id: 2, nickname: 'new-user' })
    expect(loginMock).toHaveBeenCalledTimes(1)
  })
})
