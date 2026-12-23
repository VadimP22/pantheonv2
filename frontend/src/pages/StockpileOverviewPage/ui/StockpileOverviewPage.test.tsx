// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ItemLocalizationDTO, StockpileDTO } from '../../../shared/generated/dto.ts'
import { getStockpile } from '../../../shared/api/stockpile.ts'
import { listStockpileResources } from '../../../shared/api/stockpileResources.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import StockpileOverviewPage from './StockpileOverviewPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  listStockpileResources: vi.fn(),
}))

vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

const getStockpileMock = vi.mocked(getStockpile)
const listStockpileResourcesMock = vi.mocked(listStockpileResources)
const getItemLocalizationMock = vi.mocked(getItemLocalization)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderOverview(path = '/stockpiles/7') {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route path="stockpiles/:id" element={<StockpileOverviewPage />} />
          </Routes>
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  return { container, root }
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

const stockpile: StockpileDTO = {
  id: 7,
  name: 'Главный лагерь',
  dimension: 'Верхний мир',
  icon_name: 'minecraft:chest',
  x: 10,
  y: 20,
  z: -30,
  updated_at: new Date(2025, 0, 5, 12, 0, 0).toISOString(),
  item_count: 128,
  item_type_count: 5,
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  vi.stubGlobal(
    'ResizeObserver',
    class ResizeObserverMock {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
  getStockpileMock.mockResolvedValue(stockpile)
  listStockpileResourcesMock.mockResolvedValue([])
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

describe('StockpileOverviewPage', () => {
  it('показывает заголовок, инвентарь и информационный сайдбар склада', async () => {
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(
          rendered.container.querySelector('aside[aria-label="Сведения о складе"]'),
        ).not.toBeNull()
      },
      { timeout: 2000 },
    )

    const aside = rendered.container.querySelector('aside[aria-label="Сведения о складе"]')
    expect(rendered.container.textContent).toContain('Главный лагерь')
    expect(rendered.container.textContent).toContain('Верхний мир · X / Y / Z')
    expect(rendered.container.textContent).toContain('10 / 20 / -30')
    expect(rendered.container.textContent).toContain('Инвентарь')
    expect(aside?.textContent).toContain('Верхний мир')
    expect(aside?.textContent).toContain('10 / 20 / -30')
    expect(aside?.textContent).toContain('128')
    expect(aside?.textContent).toContain('предметов')
    expect(aside?.textContent).toContain('5')
    expect(aside?.textContent).toContain('типов')
    expect(aside?.textContent).toContain('изменено 05.01.2025')
  })

  it('показывает заглушки для пустых и невалидных полей склада', async () => {
    getStockpileMock.mockResolvedValue({
      ...stockpile,
      icon_name: '',
      dimension: '',
      x: Number.NaN,
      y: Number.NaN,
      z: Number.NaN,
      item_count: Number.NaN,
      item_type_count: Number.NaN,
      updated_at: '',
    })
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(
          rendered.container.querySelector('aside[aria-label="Сведения о складе"]'),
        ).not.toBeNull()
      },
      { timeout: 2000 },
    )

    const aside = rendered.container.querySelector('aside[aria-label="Сведения о складе"]')
    expect(aside?.textContent).toContain('—')
    expect(aside?.textContent).toContain('Дата обновления не указана')
    expect(aside?.textContent).not.toContain('NaN')
    expect(aside?.textContent).not.toContain('undefined')
    expect(aside?.textContent).not.toContain('Invalid Date')
    expect(aside?.querySelector('svg')).toBeNull()
  })

  it('не показывает сайдбар до загрузки данных склада', () => {
    getStockpileMock.mockImplementation(() => new Promise<StockpileDTO>(() => {}))
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    expect(rendered.container.textContent).toContain('Загрузка данных склада…')
    expect(rendered.container.textContent).toContain('Инвентарь')
    expect(rendered.container.querySelector('aside')).toBeNull()
  })

  it('не показывает сайдбар при ошибке загрузки склада', async () => {
    getStockpileMock.mockRejectedValue(new Error('stockpiles: not found'))
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.textContent).toContain('Не удалось загрузить склад')
      },
      { timeout: 2000 },
    )
    expect(rendered.container.querySelector('aside')).toBeNull()
    expect(rendered.container.textContent).toContain('Инвентарь')
  })

  it('не показывает сайдбар и не запрашивает склад при некорректном идентификаторе', () => {
    const rendered = renderOverview('/stockpiles/abc')
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    expect(rendered.container.textContent).toContain('Некорректный идентификатор склада.')
    expect(getStockpileMock).not.toHaveBeenCalled()
    expect(rendered.container.querySelector('aside')).toBeNull()
    expect(rendered.container.textContent).toContain('Инвентарь')
  })

  it('переходит на страницу внесения ресурса при клике «Внести ресурс»', async () => {
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('aside')).not.toBeNull()
      },
      { timeout: 2000 },
    )
    const button = getButtonByText(rendered.container, 'Внести ресурс')
    expect(button).toBeDefined()
    act(() => {
      button?.click()
    })
    expect(rendered.container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/stockpiles/7/deposit',
    )
  })

  it('переходит к списку складов при клике «К складам»', () => {
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    const button = getButtonByText(rendered.container, 'К складам')
    expect(button).toBeDefined()
    act(() => {
      button?.click()
    })
    expect(rendered.container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/stockpiles',
    )
  })
})
