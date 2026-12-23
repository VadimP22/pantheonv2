// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import type { ReactNode } from 'react'
import { cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { getItemCompletions } from './itemCompletions.ts'
import { searchGlobal } from './globalSearch.ts'
import { useGlobalSearch } from '../../features/GlobalSearch/hooks/useGlobalSearch.ts'
import { useStockpileSearch } from '../../features/StockpilePicker/hooks/useStockpileSearch.ts'
import { useProjectSuggestions } from '../../features/ProjectPicker/hooks/useProjectSuggestions.ts'
import { useItemCompletions } from '../../features/itemCompletions/hooks/useItemCompletions.ts'

vi.mock('./globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))
vi.mock('./itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const searchGlobalMock = vi.mocked(searchGlobal)
const getItemCompletionsMock = vi.mocked(getItemCompletions)
searchGlobalMock.mockResolvedValue({ sections: [] })
getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })

function useSearchProbes() {
  useGlobalSearch('запрос', 'everywhere')
  useStockpileSearch('запрос')
  useProjectSuggestions('проект')
  useItemCompletions('предмет', 10)
}

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

afterEach(cleanup)

describe('поисковые хуки', () => {
  it('не кэшируют результаты между монтированиями (staleTime 0)', async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { staleTime: 30_000, retry: false } },
    })
    const wrapper = createWrapper(queryClient)

    const first = renderHook(() => useSearchProbes(), { wrapper })
    await waitFor(
      () => {
        expect(searchGlobalMock).toHaveBeenCalledTimes(3)
        expect(getItemCompletionsMock).toHaveBeenCalledTimes(1)
      },
      { timeout: 4_000 },
    )
    first.unmount()

    renderHook(() => useSearchProbes(), { wrapper })
    await waitFor(
      () => {
        expect(searchGlobalMock).toHaveBeenCalledTimes(6)
        expect(getItemCompletionsMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 4_000 },
    )
  })
})
