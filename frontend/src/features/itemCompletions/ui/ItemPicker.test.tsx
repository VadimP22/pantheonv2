// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import ItemPicker from './ItemPicker.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))
vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

const getItemCompletionsMock = vi.mocked(getItemCompletions)
const getItemLocalizationMock = vi.mocked(getItemLocalization)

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

function renderPicker(
  onChange: (itemId: string | null) => void = vi.fn(),
  initialValue: string | null = null,
) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const render = (value: string | null) => {
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <ItemPicker value={value} onChange={onChange} />
        </QueryClientProvider>,
      )
    })
  }
  render(initialValue)
  mountedRoot = root
  mountedContainer = container
  return { container, onChange, render }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function getInput(container: HTMLElement) {
  const input = container.querySelector<HTMLInputElement>('input[role="combobox"]')
  if (input == null) throw new Error('Не найдено поле ItemPicker')
  return input
}

function getOptions(container: HTMLElement) {
  return Array.from(container.querySelectorAll<HTMLElement>('[role="option"]'))
}

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 2000 },
  )
}

beforeEach(() => {
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
})

describe('ItemPicker', () => {
  it('отображает переданное снаружи значение при монтировании', () => {
    const { container } = renderPicker(vi.fn(), 'minecraft:chest')
    expect(getInput(container).value).toBe('minecraft:chest')
  })

  it('обновляет отображаемое значение при внешнем изменении value', () => {
    const { container, render } = renderPicker(vi.fn(), 'minecraft:chest')
    render('minecraft:diamond')
    expect(getInput(container).value).toBe('minecraft:diamond')
  })

  it('не вызывает onChange при вводе текста без выбора варианта', () => {
    const onChange = vi.fn()
    const { container } = renderPicker(onChange)
    const input = getInput(container)
    act(() => {
      setInputValue(input, 'iron')
    })
    expect(onChange).not.toHaveBeenCalled()
  })

  it('показывает имена из item_names и не запрашивает локализацию по строкам', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:oak_log', 'minecraft:oak_planks'],
      count: 2,
      item_names: {
        'minecraft:oak_log': 'Дубовое брёвно',
      },
    })
    const { container } = renderPicker()
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'oak')
    })
    await waitForText(container, 'Дубовое брёвно')
    expect(getOptions(container).map((option) => option.textContent?.trim())).toEqual([
      'Дубовое брёвно',
      'minecraft:oak_planks',
    ])
    expect(getItemLocalizationMock).not.toHaveBeenCalled()
  })

  it('при отсутствии item_names показывает itemId и выбирает вариант', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:stick'],
      count: 1,
    })
    const { container, onChange } = renderPicker()
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'st')
    })
    await waitForText(container, 'minecraft:stick')
    const option = getOptions(container)[0]
    expect(option?.textContent?.trim()).toBe('minecraft:stick')

    act(() => {
      option?.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, cancelable: true }))
    })
    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(input.value).toBe('minecraft:stick')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(getItemLocalizationMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку и пустой результат', async () => {
    getItemCompletionsMock.mockRejectedValueOnce(new Error('boom'))
    const { container } = renderPicker()
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'ошибка')
    })
    await waitForText(container, 'Не удалось загрузить список')

    act(() => {
      setInputValue(input, 'пусто')
    })
    getItemCompletionsMock.mockResolvedValueOnce({ items: [], count: 0 })
    await waitForText(container, 'Ничего не найдено')
  })
})
