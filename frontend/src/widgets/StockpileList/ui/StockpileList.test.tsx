// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO, StockpilePageDTO } from '../../../shared/generated/dto.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import StockpileList from './StockpileList.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

vi.mock('../../../shared/api/stockpile.ts', () => ({
  listStockpiles: vi.fn(),
}))

const listStockpilesMock = vi.mocked(listStockpiles)

function makeStockpile(id: number, name: string): StockpileDTO {
  return {
    id,
    name,
    dimension: 'overworld',
    icon_name: 'minecraft:chest',
    x: 0,
    y: 64,
    z: 0,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
  }
}

function makePage(items: StockpileDTO[], page: number, totalPages: number): StockpilePageDTO {
  return {
    items,
    total: items.length,
    page,
    page_size: 6,
    total_pages: totalPages,
  }
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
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

describe('StockpileList', () => {
  it('сохраняет предыдущие склады при загрузке следующей страницы', async () => {
    const secondPage = createDeferred<StockpilePageDTO>()
    listStockpilesMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(makePage([makeStockpile(1, 'Северный склад')], 1, 2))
      }
      return secondPage.promise
    })

    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>
            <StockpileList />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    await vi.waitFor(() => {
      expect(container.textContent).toContain('Северный склад')
    })

    act(() => {
      getButtonByText(container, 'Вперёд ›')?.click()
    })

    expect(container.textContent).toContain('Северный склад')
    expect(container.textContent).not.toContain('Загрузка складов…')
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 2, pageSize: 6 })

    await act(async () => {
      secondPage.resolve(makePage([makeStockpile(2, 'Южный склад')], 2, 2))
      await secondPage.promise
    })
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Южный склад')
    })
  })
})
