// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import { createStockpile } from '../../../shared/api/stockpile.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import CreateStockpilePage from './CreateStockpilePage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/stockpile.ts', () => ({
  createStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const createStockpileMock = vi.mocked(createStockpile)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

function makeStockpile(overrides: Partial<StockpileDTO> = {}): StockpileDTO {
  return {
    id: 1,
    name: 'База',
    dimension: 'the_nether',
    icon_name: 'minecraft:chest',
    x: 10,
    y: 64,
    z: -5,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
    ...overrides,
  }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={['/stockpiles/create']}>
          <Routes>
            <Route path="/stockpiles/create" element={<CreateStockpilePage />} />
            <Route path="/stockpiles" element={<span>Список складов</span>} />
          </Routes>
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  return { container, root, queryClient }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function selectItem(
  container: HTMLElement,
  input: HTMLInputElement,
  query: string,
  itemText: string,
) {
  act(() => {
    setInputValue(input, query)
  })
  const option = await vi.waitFor(
    () => {
      const found = Array.from(container.querySelectorAll<HTMLElement>('[role="option"]')).find(
        (candidate) => candidate.textContent?.trim() === itemText,
      )
      if (found == null) throw new Error(`Не найден вариант ${itemText}`)
      return found
    },
    { timeout: 2000 },
  )
  act(() => {
    option.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, cancelable: true }))
  })
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  createStockpileMock.mockResolvedValue(makeStockpile())
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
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
})

describe('CreateStockpilePage', () => {
  it('не создаёт склад без иконки', () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    expect(alertMock).toHaveBeenCalledWith('Укажите иконку')
    expect(createStockpileMock).not.toHaveBeenCalled()
  })

  it('создаёт склад с выбранной иконкой', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:chest'],
      count: 1,
    })
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    const nameInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="Мой склад"]',
    )
    const dimensionInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="overworld"]',
    )
    const iconInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="minecraft:chest"]',
    )
    const coordinateInputs = Array.from(
      rendered.container.querySelectorAll<HTMLInputElement>('input[type="number"]'),
    )
    if (
      nameInput == null ||
      dimensionInput == null ||
      iconInput == null ||
      coordinateInputs.length !== 3
    ) {
      throw new Error('Не найдены поля формы склада')
    }
    act(() => {
      setInputValue(nameInput, 'База')
      setInputValue(dimensionInput, 'the_nether')
      setInputValue(coordinateInputs[0], '10')
      setInputValue(coordinateInputs[1], '64')
      setInputValue(coordinateInputs[2], '-5')
    })
    await selectItem(rendered.container, iconInput, 'chest', 'minecraft:chest')

    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    await vi.waitFor(
      () => {
        expect(createStockpileMock).toHaveBeenCalledWith({
          name: 'База',
          dimension: 'the_nether',
          icon_name: 'minecraft:chest',
          x: 10,
          y: 64,
          z: -5,
        })
      },
      { timeout: 2000 },
    )
  })
})
