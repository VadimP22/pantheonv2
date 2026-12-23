// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ItemLocalizationDTO, StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import { listStockpileResources } from '../../../shared/api/stockpileResources.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import Inventory from './Inventory.tsx'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  listStockpileResources: vi.fn(),
}))

vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

const listStockpileResourcesMock = vi.mocked(listStockpileResources)
const getItemLocalizationMock = vi.mocked(getItemLocalization)

function makeResource(id: number): StockpileResourceDTO {
  return {
    id,
    stockpile_id: 1,
    item_id: `minecraft:item_${id}`,
    item_count: id * 10,
  }
}

const resources = Array.from({ length: 30 }, (_, index) => makeResource(index + 1))

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function renderInventory(onDeposit = vi.fn()) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const { container } = render(
    <QueryClientProvider client={queryClient}>
      <Inventory stockpileId={1} onDeposit={onDeposit} />
    </QueryClientProvider>,
  )
  return { container, onDeposit }
}

function getSlots(container: HTMLElement) {
  const nav = within(container).getByRole('navigation', {
    name: 'Пагинация инвентаря',
  })
  const grid = nav.previousElementSibling
  return grid == null ? [] : Array.from(grid.children)
}

async function waitForInitialInventory(container: HTMLElement) {
  await waitFor(
    () => {
      expect(getSlots(container)).toHaveLength(27)
      expect(screen.getByText(/30 видов/)).toBeInTheDocument()
    },
    { timeout: 3000 },
  )
}

beforeEach(() => {
  listStockpileResourcesMock.mockImplementation(async (_id, params) => {
    const query = params?.query
    if (!query) return resources
    return resources.filter((resource) => resource.item_id.includes(query))
  })
  getItemLocalizationMock.mockImplementation(async (lang, itemId) => {
    const localization: ItemLocalizationDTO = {
      id: 1,
      lang,
      item_id: itemId,
      item_name: `Локализация ${itemId}`,
    }
    return localization
  })
})

afterEach(cleanup)

describe('Inventory', () => {
  it('рендерит 27 слотов, переключает страницы и сбрасывает страницу при поиске', async () => {
    const user = userEvent.setup()
    const { container } = renderInventory()

    await waitForInitialInventory(container)

    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))
    await screen.findByText('2 / 2', {}, { timeout: 3000 })

    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_2' } })
    await screen.findByText('1 / 1', {}, { timeout: 3000 })

    await user.click(getSlots(container)[0])
    await screen.findByText('minecraft:item_2', {}, { timeout: 3000 })
  })

  it('выбирает и снимает выбор слота, сбрасывает выбор пустым слотом и вызывает onDeposit', async () => {
    const user = userEvent.setup()
    const onDeposit = vi.fn()
    const { container } = renderInventory(onDeposit)

    await waitForInitialInventory(container)

    await user.click(getSlots(container)[0])
    await screen.findByText('minecraft:item_1', {}, { timeout: 3000 })
    await screen.findByText('Локализация minecraft:item_1', {}, { timeout: 3000 })

    await user.click(screen.getByRole('button', { name: 'Внести' }))
    expect(onDeposit).toHaveBeenCalledWith('minecraft:item_1')

    await user.click(getSlots(container)[0])
    await waitFor(
      () => {
        expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )

    await user.click(getSlots(container)[0])
    await screen.findByText('Локализация minecraft:item_1', {}, { timeout: 3000 })

    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_1' } })
    await screen.findByText('1 / 1', {}, { timeout: 3000 })

    await user.click(getSlots(container)[20])
    await waitFor(
      () => {
        expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
  })

  it('очищает выбор исчезнувшего item и не восстанавливает его при возврате результатов', async () => {
    const user = userEvent.setup()
    const { container } = renderInventory()

    await waitForInitialInventory(container)

    await user.click(getSlots(container)[0])
    await screen.findByText('Локализация minecraft:item_1', {}, { timeout: 3000 })

    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_3' } })

    await waitFor(
      () => {
        expect(screen.getByText('1 / 1')).toBeInTheDocument()
        expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )

    fireEvent.change(searchInput, { target: { value: '' } })
    await screen.findByText('1 / 2', {}, { timeout: 3000 })

    expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()
    expect(screen.queryByText(/стаков/)).not.toBeInTheDocument()
  })

  it('не перерисовывает грид до истечения debounce и обновляет его после', async () => {
    const deferred = createDeferred<StockpileResourceDTO[]>()
    const { container } = renderInventory()

    await waitForInitialInventory(container)

    listStockpileResourcesMock.mockImplementationOnce(() => deferred.promise)
    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_1' } })

    expect(searchInput).toHaveValue('item_1')
    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(1)

    await waitFor(
      () => {
        expect(listStockpileResourcesMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 3000 },
    )

    deferred.resolve([makeResource(1)])
    await screen.findByText('1 / 1', {}, { timeout: 3000 })
  })
})
