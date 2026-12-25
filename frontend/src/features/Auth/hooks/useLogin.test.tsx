// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { MemoryRouter, useLocation, useNavigationType } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserDTO } from '../../../shared/generated/dto.ts'
import { login } from '../../../shared/api/auth.ts'
import { authKeys, participantKeys, taskKeys } from '../../../shared/api/keys.ts'
import { useLogin } from '../../../pages/LoginPage/hooks/useLogin.ts'

vi.mock('../../../shared/api/auth.ts', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
}))

const loginMock = vi.mocked(login)

function createWrapper(queryClient: QueryClient, initialEntry: string | { pathname: string; state?: unknown }) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[initialEntry]}>{children}</MemoryRouter>
      </QueryClientProvider>
    )
  }
}

function createQueryClient() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
}

function seedCache(queryClient: QueryClient) {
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
}

async function submitLogin(
  initialEntry: string | { pathname: string; state?: unknown },
  queryClient = createQueryClient(),
) {
  seedCache(queryClient)
  const { result } = renderHook(
    () => {
      const mutation = useLogin()
      const location = useLocation()
      const navigationType = useNavigationType()
      return { mutation, location, navigationType }
    },
    { wrapper: createWrapper(queryClient, initialEntry) },
  )

  act(() => {
    result.current.mutation.mutate({ nickname: 'new-user', password: 'secret', remember: false })
  })

  await waitFor(
    () => {
      expect(result.current.mutation.isSuccess).toBe(true)
    },
    { timeout: 4_000 },
  )
  return { result, queryClient }
}

beforeEach(() => {
  loginMock.mockResolvedValue({ id: 2, nickname: 'new-user' } as UserDTO)
})

afterEach(cleanup)

describe('useLogin', () => {
  it('возвращает на безопасный state.from с replace и сохраняет очистку кэша', async () => {
    const { result, queryClient } = await submitLogin({
      pathname: '/login',
      state: { from: '/tasks/5?tab=1#top' },
    })

    await waitFor(() => {
      expect(result.current.location.pathname).toBe('/tasks/5')
      expect(result.current.location.search).toBe('?tab=1')
      expect(result.current.location.hash).toBe('#top')
      expect(result.current.navigationType).toBe('REPLACE')
    })
    expect(queryClient.getQueryCache().getAll().map((query) => query.queryKey)).toEqual([
      authKeys.me(),
    ])
    expect(queryClient.getQueryData(authKeys.me())).toEqual({ id: 2, nickname: 'new-user' })
    expect(loginMock).toHaveBeenCalledTimes(1)
  })

  it('использует query from при отсутствии state.from', async () => {
    const { result } = await submitLogin('/login?from=%2Fprojects%3Fpage%3D2')

    await waitFor(() => {
      expect(result.current.location.pathname).toBe('/projects')
      expect(result.current.location.search).toBe('?page=2')
      expect(result.current.navigationType).toBe('REPLACE')
    })
  })

  it.each([
    'https://evil.example/path',
    '//evil.example/path',
    '/login',
    '/%6cogin',
    '/%2F%2Fevil.example',
    '/\\evil.example',
  ])('отклоняет небезопасный state.from %s и ведёт на /', async (from) => {
    const { result } = await submitLogin({ pathname: '/login', state: { from } })

    await waitFor(() => {
      expect(result.current.location.pathname).toBe('/')
      expect(result.current.navigationType).toBe('REPLACE')
    })
  })
})
