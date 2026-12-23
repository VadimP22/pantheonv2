// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ItemLocalizationDTO, StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import { listStockpileResources } from '../../../shared/api/stockpileResources.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import Inventory from './Inventory.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

function renderInventory(onDeposit = vi.fn()) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <Inventory stockpileId={1} onDeposit={onDeposit} />
      </QueryClientProvider>,
    )
  })

  mountedRoot = root
  mountedContainer = container
  return { container, root, onDeposit }
}

function getGrid(container: HTMLElement) {
  const nav = container.querySelector<HTMLElement>('nav[aria-label="Пагинация инвентаря"]')
  return nav?.previousElementSibling as HTMLElement | null
}

function getSlots(container: HTMLElement) {
  return Array.from(getGrid(container)?.children ?? [])
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function clickElement(element: Element | null | undefined) {
  act(() => {
    if (element instanceof HTMLElement) {
      element.click()
    }
  })
}

beforeEach(() => {
  vi.stubGlobal(
    'ResizeObserver',
    class ResizeObserverMock {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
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

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
  vi.unstubAllGlobals()
})

describe('Inventory', () => {
  it('рендерит 27 слотов, переключает страницы и сбрасывает страницу при поиске', async () => {
    const rendered = renderInventory()
    const { container } = rendered

    await vi.waitFor(
      () => {
        expect(getSlots(container)).toHaveLength(27)
        expect(container.textContent).toContain('30 видов')
      },
      { timeout: 3000 },
    )

    const nextButton = getButtonByText(container, 'Вперёд ›')
    clickElement(nextButton)

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('2 / 2')
      },
      { timeout: 3000 },
    )

    const searchInput = container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск предмета"]',
    )
    expect(searchInput).not.toBeNull()
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'item_2')
    })

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('1 / 1')
      },
      { timeout: 3000 },
    )

    clickElement(getSlots(container)[0])
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('minecraft:item_2')
      },
      { timeout: 3000 },
    )
  })

  it('выбирает и снимает выбор слота, сбрасывает выбор пустым слотом и вызывает onDeposit', async () => {
    const onDeposit = vi.fn()
    const rendered = renderInventory(onDeposit)
    const { container } = rendered

    await vi.waitFor(
      () => {
        expect(getSlots(container)).toHaveLength(27)
        expect(container.textContent).toContain('30 видов')
      },
      { timeout: 3000 },
    )

    const firstSlot = getSlots(container)[0]
    clickElement(firstSlot)

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('minecraft:item_1')
        expect(container.textContent).toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )

    clickElement(getButtonByText(container, 'Внести'))
    expect(onDeposit).toHaveBeenCalledWith('minecraft:item_1')

    clickElement(getSlots(container)[0])
    await vi.waitFor(
      () => {
        expect(container.textContent).not.toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )

    clickElement(getSlots(container)[0])
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )

    const searchInput = container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск предмета"]',
    )
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'item_1')
    })
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('1 / 1')
      },
      { timeout: 3000 },
    )
    clickElement(getSlots(container)[20])
    await vi.waitFor(
      () => {
        expect(container.textContent).not.toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )
  })

  it('очищает выбор исчезнувшего item и не восстанавливает его при возврате результатов', async () => {
    const rendered = renderInventory()
    const { container } = rendered

    await vi.waitFor(
      () => {
        expect(getSlots(container)).toHaveLength(27)
        expect(container.textContent).toContain('30 видов')
      },
      { timeout: 3000 },
    )

    clickElement(getSlots(container)[0])
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )

    const searchInput = container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск предмета"]',
    )
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'item_3')
    })

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('1 / 1')
        expect(container.textContent).not.toContain('Локализация minecraft:item_1')
      },
      { timeout: 3000 },
    )

    act(() => {
      if (searchInput != null) setInputValue(searchInput, '')
    })

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('1 / 2')
      },
      { timeout: 3000 },
    )

    expect(container.textContent).not.toContain('Локализация minecraft:item_1')
    expect(container.textContent).not.toContain('стаков')
  })

  it('не перерисовывает грид до истечения debounce и обновляет его после', async () => {
    const deferred = createDeferred<StockpileResourceDTO[]>()
    const rendered = renderInventory()
    const { container } = rendered

    await vi.waitFor(
      () => {
        expect(getSlots(container)).toHaveLength(27)
        expect(container.textContent).toContain('30 видов')
      },
      { timeout: 3000 },
    )

    listStockpileResourcesMock.mockImplementationOnce(() => deferred.promise)
    const searchInput = container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск предмета"]',
    )
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'item_1')
    })

    expect(searchInput?.value).toBe('item_1')
    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(1)

    await vi.waitFor(
      () => {
        expect(listStockpileResourcesMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 3000 },
    )

    await act(async () => {
      deferred.resolve([makeResource(1)])
      await deferred.promise
    })

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('1 / 1')
      },
      { timeout: 3000 },
    )
  })
})
