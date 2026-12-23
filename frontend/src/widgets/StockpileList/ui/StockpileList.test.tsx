// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO, StockpilePageDTO } from '../../../shared/generated/dto.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import StockpileList from './StockpileList.tsx'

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

afterEach(cleanup)

describe('StockpileList', () => {
  it('сохраняет предыдущие склады при загрузке следующей страницы', async () => {
    const user = userEvent.setup()
    const secondPage = createDeferred<StockpilePageDTO>()
    listStockpilesMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(makePage([makeStockpile(1, 'Северный склад')], 1, 2))
      }
      return secondPage.promise
    })

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <StockpileList />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await screen.findByText('Северный склад')
    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))

    expect(screen.getByText('Северный склад')).toBeInTheDocument()
    expect(screen.queryByText('Загрузка складов…')).not.toBeInTheDocument()
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 2, pageSize: 6 })

    secondPage.resolve(makePage([makeStockpile(2, 'Южный склад')], 2, 2))
    await screen.findByText('Южный склад')
  })
})
