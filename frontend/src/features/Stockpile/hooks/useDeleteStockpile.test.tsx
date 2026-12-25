// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deleteStockpile } from '../../../shared/api/stockpile.ts'
import {
  globalSearchKeys,
  stockpileKeys,
  stockpileResourceKeys,
  taskKeys,
} from '../../../shared/api/keys.ts'
import { useDeleteStockpile } from './useDeleteStockpile.ts'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  deleteStockpile: vi.fn(),
}))

const deleteStockpileMock = vi.mocked(deleteStockpile)

beforeEach(() => {
  deleteStockpileMock.mockResolvedValue(undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function renderDeleteHook() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(() => useDeleteStockpile(), { wrapper })
  return { result, invalidateSpy }
}

describe('useDeleteStockpile', () => {
  it('удаляет склад и инвалидирует склады, ресурсы, задачи и глобальный поиск', async () => {
    const { result, invalidateSpy } = renderDeleteHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate(7, { onSuccess: done })
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(9)
    })
    expect(deleteStockpileMock).toHaveBeenCalledWith(7)
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      stockpileKeys.lists(),
      stockpileKeys.detail(7),
      stockpileResourceKeys.forStockpile(7),
      taskKeys.lists(),
      taskKeys.details(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      globalSearchKeys.all,
    ])
  })
})
