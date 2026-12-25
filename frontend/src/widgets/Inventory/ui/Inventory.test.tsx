// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ItemLocalizationDTO, StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import {
  listStockpileResources,
  withdrawStockpileResource,
} from '../../../shared/api/stockpileResources.ts'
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
  withdrawStockpileResource: vi.fn(),
}))

vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

const listStockpileResourcesMock = vi.mocked(listStockpileResources)
const withdrawStockpileResourceMock = vi.mocked(withdrawStockpileResource)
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

function getGrid() {
  return screen.getByRole('group', { name: 'Предметы склада' })
}

function getSlots() {
  return Array.from(getGrid().children)
}

async function waitForInitialInventory() {
  await waitFor(
    () => {
      expect(screen.getByRole('group', { name: 'Предметы склада' }).children).toHaveLength(27)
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
  withdrawStockpileResourceMock.mockResolvedValue(undefined)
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
    renderInventory()

    await waitForInitialInventory()
    expect(within(getGrid()).getAllByRole('button')).toHaveLength(27)

    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))
    await screen.findByText('2 / 2', {}, { timeout: 3000 })
    expect(getSlots()).toHaveLength(27)
    expect(within(getGrid()).getAllByRole('button')).toHaveLength(3)

    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_2' } })
    await screen.findByText('1 / 1', {}, { timeout: 3000 })

    const itemTwo = within(getGrid()).getByRole('button', {
      name: 'minecraft:item_2, 20 шт.',
    })
    await user.click(itemTwo)
    await screen.findByText('minecraft:item_2', {}, { timeout: 3000 })
  })

  it('выбирает и снимает выбор слота, не сбрасывает выбор пустым слотом и вызывает onDeposit', async () => {
    const user = userEvent.setup()
    const onDeposit = vi.fn()
    renderInventory(onDeposit)

    await waitForInitialInventory()

    const itemOne = within(getGrid()).getByRole('button', {
      name: 'minecraft:item_1, 10 шт.',
    })
    await user.click(itemOne)
    expect(itemOne).toHaveAttribute('aria-pressed', 'true')
    await screen.findByText('minecraft:item_1', {}, { timeout: 3000 })
    await screen.findByText('Локализация minecraft:item_1', {}, { timeout: 3000 })

    await user.click(screen.getByRole('button', { name: 'Внести' }))
    expect(onDeposit).toHaveBeenCalledWith('minecraft:item_1')

    const searchInput = screen.getByRole('textbox', { name: 'Поиск предмета' })
    fireEvent.change(searchInput, { target: { value: 'item_1' } })
    await screen.findByText('1 / 1', {}, { timeout: 3000 })

    const emptySlot = getSlots()[20]
    expect(emptySlot.tagName).toBe('DIV')
    expect(emptySlot).not.toHaveAttribute('tabindex')
    await user.click(emptySlot)
    expect(screen.getByText('Локализация minecraft:item_1')).toBeInTheDocument()

    const selectedSlot = getSlots()[0]
    expect(selectedSlot.tagName).toBe('BUTTON')
    await user.click(selectedSlot)
    await waitFor(
      () => {
        expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
  })

  it('очищает выбор исчезнувшего item и не восстанавливает его при возврате результатов', async () => {
    const user = userEvent.setup()
    renderInventory()

    await waitForInitialInventory()

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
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
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
  })

  it('не перерисовывает грид до истечения debounce и показывает статус поиска', async () => {
    const deferred = createDeferred<StockpileResourceDTO[]>()
    renderInventory()

    await waitForInitialInventory()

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
    expect(await screen.findByRole('status')).toHaveTextContent('Поиск…')
    expect(within(getGrid()).getAllByRole('button')).toHaveLength(27)

    deferred.resolve([makeResource(1)])
    await waitFor(() => {
      expect(within(getGrid()).getAllByRole('button')).toHaveLength(1)
    })
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('показывает загрузку без ложных нулевых счётчиков', async () => {
    const deferred = createDeferred<StockpileResourceDTO[]>()
    listStockpileResourcesMock.mockImplementationOnce(() => deferred.promise)
    renderInventory()

    expect(screen.getByRole('status')).toHaveTextContent('Загрузка ресурсов…')
    expect(screen.queryByRole('group', { name: 'Предметы склада' })).not.toBeInTheDocument()
    expect(screen.queryByText(/0 видов/)).not.toBeInTheDocument()

    deferred.resolve(resources)
    await waitForInitialInventory()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('показывает ошибку загрузки и повторяет запрос', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock.mockRejectedValueOnce(new Error('fail'))
    renderInventory()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить ресурсы склада.',
    )
    expect(screen.queryByRole('group', { name: 'Предметы склада' })).not.toBeInTheDocument()
    expect(screen.queryByText(/0 видов/)).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    await waitForInitialInventory()
  })

  it('показывает пустой склад без сетки и пагинатора', async () => {
    listStockpileResourcesMock.mockResolvedValue([])
    renderInventory()

    expect(await screen.findByText('На складе пока нет ресурсов.')).toBeInTheDocument()
    expect(screen.getByText('0 видов · 0 предметов')).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Предметы склада' })).not.toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: 'Пагинация инвентаря' })).not.toBeInTheDocument()
  })

  it('показывает «Ничего не найдено» при пустом поиске и сохраняет счётчики склада', async () => {
    renderInventory()
    await waitForInitialInventory()

    fireEvent.change(screen.getByRole('textbox', { name: 'Поиск предмета' }), {
      target: { value: 'zzz' },
    })

    expect(await screen.findByText('Ничего не найдено')).toBeInTheDocument()
    expect(screen.getByText(/30 видов/)).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Предметы склада' })).not.toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: 'Пагинация инвентаря' })).not.toBeInTheDocument()
  })

  it('показывает ошибку поиска и повторяет поисковый запрос', async () => {
    const user = userEvent.setup()
    renderInventory()
    await waitForInitialInventory()

    listStockpileResourcesMock.mockRejectedValueOnce(new Error('search fail'))
    fireEvent.change(screen.getByRole('textbox', { name: 'Поиск предмета' }), {
      target: { value: 'item_1' },
    })

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить ресурсы склада.',
    )
    expect(screen.getByText(/30 видов/)).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Предметы склада' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    await waitFor(() => {
      expect(within(getGrid()).getAllByRole('button').length).toBeGreaterThan(0)
    })
  })

  it('сохраняет 27 ячеек, делает кнопками только заполненные слоты и игнорирует клик по пустому', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock.mockResolvedValue([makeResource(1), makeResource(2)])
    renderInventory()

    await waitFor(() => {
      expect(screen.getByRole('group', { name: 'Предметы склада' }).children).toHaveLength(27)
    })
    expect(within(getGrid()).getAllByRole('button')).toHaveLength(2)
    const emptySlot = getSlots()[2]
    expect(emptySlot.tagName).toBe('DIV')
    expect(emptySlot).not.toHaveAttribute('tabindex')

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')
    await user.click(emptySlot)
    expect(screen.getByText('Локализация minecraft:item_1')).toBeInTheDocument()
  })

  it('поддерживает выбор с клавиатуры и доводит Tab до действия детали', async () => {
    const user = userEvent.setup()
    renderInventory()
    await waitForInitialInventory()

    const firstSlot = within(getGrid()).getByRole('button', {
      name: 'minecraft:item_1, 10 шт.',
    })
    firstSlot.focus()
    expect(firstSlot).toHaveFocus()

    await user.keyboard('{Enter}')
    await screen.findByText('Локализация minecraft:item_1')
    expect(firstSlot).toHaveAttribute('aria-pressed', 'true')

    await user.keyboard(' ')
    await waitFor(() => {
      expect(firstSlot).toHaveAttribute('aria-pressed', 'false')
    })
    expect(screen.queryByText('Локализация minecraft:item_1')).not.toBeInTheDocument()

    await user.keyboard('{Enter}')
    await screen.findByText('Локализация minecraft:item_1')
    const depositButton = screen.getByRole('button', { name: 'Внести' })
    for (let attempt = 0; attempt < 45 && document.activeElement !== depositButton; attempt += 1) {
      await user.tab()
    }
    expect(depositButton).toHaveFocus()
  })

  it('списывает ресурс, обновляет слоты и счётчики после инвалидации', async () => {
    const user = userEvent.setup()
    let current = resources.map((resource) => ({ ...resource }))
    listStockpileResourcesMock.mockImplementation(async (_id, params) => {
      const query = params?.query
      if (!query) return current
      return current.filter((resource) => resource.item_id.includes(query))
    })
    withdrawStockpileResourceMock.mockImplementation(async (_id, input) => {
      current = current.map((resource) =>
        resource.item_id === input.item_id
          ? { ...resource, item_count: resource.item_count - input.count }
          : resource,
      )
    })
    renderInventory()
    await waitForInitialInventory()

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')

    const countInput = screen.getByLabelText('Количество для списания')
    await user.clear(countInput)
    await user.type(countInput, '5')
    await user.click(screen.getByRole('button', { name: 'Списать' }))

    await waitFor(() => {
      expect(
        within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 5 шт.' }),
      ).toBeInTheDocument()
    })
    expect(withdrawStockpileResourceMock).toHaveBeenCalledWith(1, {
      item_id: 'minecraft:item_1',
      count: 5,
    })
    await waitFor(() => {
      const counts = screen.getByText(/видов/)
      expect(counts.textContent?.replace(/\s/g, ' ')).toContain('4 645 предметов')
    })
  })

  it('показывает inline-ошибку 409, сохраняя инвентарь неизменным', async () => {
    const user = userEvent.setup()
    withdrawStockpileResourceMock.mockRejectedValue(
      new ApiError('недостаточно ресурсов для списания', 409),
    )
    renderInventory()
    await waitForInitialInventory()

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')

    const countInput = screen.getByLabelText('Количество для списания')
    await user.clear(countInput)
    await user.type(countInput, '100')
    await user.click(screen.getByRole('button', { name: 'Списать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'недостаточно ресурсов для списания',
    )
    expect(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    ).toBeInTheDocument()
    expect(screen.getByText(/30 видов/).textContent?.replace(/\s/g, ' ')).toContain(
      '4 650 предметов',
    )
  })

  it('блокирует поле и кнопку списания во время запроса', async () => {
    const user = userEvent.setup()
    const deferred = createDeferred<void>()
    withdrawStockpileResourceMock.mockImplementationOnce(() => deferred.promise)
    renderInventory()
    await waitForInitialInventory()

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')

    const countInput = screen.getByLabelText('Количество для списания')
    const submitButton = screen.getByRole('button', { name: 'Списать' })
    await user.click(submitButton)

    expect(countInput).toBeDisabled()
    expect(submitButton).toBeDisabled()

    deferred.resolve(undefined)
    await waitFor(() => {
      expect(countInput).not.toBeDisabled()
      expect(submitButton).not.toBeDisabled()
    })
  })

  it('не отправляет списание с невалидным количеством', async () => {
    const user = userEvent.setup()
    renderInventory()
    await waitForInitialInventory()

    await user.click(
      within(getGrid()).getByRole('button', { name: 'minecraft:item_1, 10 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')

    const countInput = screen.getByLabelText('Количество для списания')
    const submitButton = screen.getByRole('button', { name: 'Списать' })

    for (const value of ['', '0', '-5', '1.9']) {
      fireEvent.change(countInput, { target: { value } })
      expect(await screen.findByRole('alert')).toBeInTheDocument()
      expect(countInput).toHaveAttribute('aria-invalid', 'true')
      expect(submitButton).toBeDisabled()
    }
    expect(withdrawStockpileResourceMock).not.toHaveBeenCalled()
  })

  it('форматирует стаки в детали выбранного предмета', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock.mockResolvedValue([
      { ...makeResource(1), item_count: 70 },
    ])
    renderInventory()

    await user.click(
      await screen.findByRole('button', { name: 'minecraft:item_1, 70 шт.' }),
    )
    await screen.findByText('Локализация minecraft:item_1')
    expect(screen.getByText('1 стак + 6 предметов')).toBeInTheDocument()
  })
})
