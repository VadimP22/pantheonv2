// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { getItemCompletions } from './itemCompletions.ts'
import { searchGlobal } from './globalSearch.ts'
import { useGlobalSearch } from '../../features/GlobalSearch/hooks/useGlobalSearch.ts'
import { useStockpileSearch } from '../../features/StockpilePicker/hooks/useStockpileSearch.ts'
import { useProjectSuggestions } from '../../features/ProjectPicker/hooks/useProjectSuggestions.ts'
import { useItemCompletions } from '../../features/itemCompletions/hooks/useItemCompletions.ts'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

function SearchProbe() {
  useGlobalSearch('запрос', 'everywhere')
  useStockpileSearch('запрос')
  useProjectSuggestions('проект')
  useItemCompletions('предмет', 10)
  return null
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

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

function renderProbe(queryClient: QueryClient) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <SearchProbe />
      </QueryClientProvider>,
    )
  })
  return { container, root }
}

describe('поисковые хуки', () => {
  it('не кэшируют результаты между монтированиями (staleTime 0)', async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { staleTime: 30_000, retry: false } },
    })

    const first = renderProbe(queryClient)
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 400))
    })
    expect(searchGlobalMock).toHaveBeenCalledTimes(3)
    expect(getItemCompletionsMock).toHaveBeenCalledTimes(1)
    act(() => {
      first.root.unmount()
    })
    first.container.remove()

    const second = renderProbe(queryClient)
    mountedRoot = second.root
    mountedContainer = second.container
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 400))
    })
    expect(searchGlobalMock).toHaveBeenCalledTimes(6)
    expect(getItemCompletionsMock).toHaveBeenCalledTimes(2)
  })
})
