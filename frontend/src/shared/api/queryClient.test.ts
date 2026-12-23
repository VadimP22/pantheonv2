import { describe, expect, it } from 'vitest'
import { ApiError } from './http.ts'
import { queryClient, shouldRetryQuery } from './queryClient.ts'

describe('queryClient', () => {
  it('настраивает кэширование и отключает фоновые перезапросы', () => {
    const defaults = queryClient.getDefaultOptions()
    expect(defaults.queries).toMatchObject({
      staleTime: 30_000,
      gcTime: 300_000,
      refetchOnWindowFocus: false,
      refetchOnReconnect: false,
    })
    expect(defaults.mutations).toMatchObject({ retry: false })
  })

  it.each([400, 401, 403, 404, 409, 422])(
    'не повторяет постоянную клиентскую ошибку ApiError %d',
    (status) => {
      expect(shouldRetryQuery(0, new ApiError('error', status))).toBe(false)
    },
  )

  it.each([408, 429])(
    'повторяет временную ошибку ApiError %d до лимита',
    (status) => {
      expect(shouldRetryQuery(0, new ApiError('error', status))).toBe(true)
      expect(shouldRetryQuery(1, new ApiError('error', status))).toBe(true)
      expect(shouldRetryQuery(2, new ApiError('error', status))).toBe(false)
    },
  )

  it('повторяет сетевые и серверные ошибки до лимита', () => {
    expect(shouldRetryQuery(0, new Error('network'))).toBe(true)
    expect(shouldRetryQuery(1, new ApiError('error', 500))).toBe(true)
    expect(shouldRetryQuery(2, new Error('network'))).toBe(false)
    expect(shouldRetryQuery(2, new ApiError('error', 503))).toBe(false)
  })
})
