// @vitest-environment jsdom

import { act, useState } from 'react'
import type { ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GlobalSearchResponseDTO } from '../../../shared/generated/dto.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import StockpilePicker from './StockpilePicker.tsx'
import type { StockpilePickerProps } from './StockpilePicker.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx', async () => {
  const { createElement } = await import('react')
  return {
    default: ({ name }: { name: string }) =>
      createElement('span', {
        'data-testid': 'minecraft-icon',
        'data-name': name,
      }),
  }
})

const searchGlobalMock = vi.mocked(searchGlobal)

const stockpileResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'projects',
      title: 'Проекты',
      results: [
        {
          id: '1',
          kind: 'project',
          glyph: 'minecraft:map',
          title: 'Проект-обманка',
          description: '',
        },
      ],
    },
    {
      id: 'stockpiles',
      title: 'Склады',
      results: [
        {
          id: '7',
          kind: 'stockpile',
          glyph: 'minecraft:chest',
          title: 'Северный склад',
          description: '',
          meta: 'overworld',
        },
        {
          id: '9',
          kind: 'stockpile',
          glyph: 'minecraft:barrel',
          title: 'Южный склад',
          description: '',
          meta: 'nether',
        },
      ],
    },
  ],
}

const southOnlyResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'stockpiles',
      title: 'Склады',
      results: [
        {
          id: '9',
          kind: 'stockpile',
          glyph: 'minecraft:barrel',
          title: 'Южный склад',
          description: '',
          meta: 'nether',
        },
      ],
    },
  ],
}

const emptyGlyphResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'stockpiles',
      title: 'Склады',
      results: [
        {
          id: '11',
          kind: 'stockpile',
          glyph: '   ',
          title: 'Склад без иконки',
          description: '',
          meta: 'overworld',
        },
      ],
    },
  ],
}

interface ControlledPickerProps
  extends Omit<StockpilePickerProps, 'value' | 'onChange'> {
  initialValue?: string | null
  onChange?: (stockpileId: string | null) => void
}

function ControlledPicker({
  initialValue = null,
  onChange,
  ...props
}: ControlledPickerProps) {
  const [value, setValue] = useState<string | null>(initialValue)
  return (
    <StockpilePicker
      {...props}
      value={value}
      onChange={(next) => {
        onChange?.(next)
        setValue(next)
      }}
    />
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

function mount(element: ReactElement) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>{element}</QueryClientProvider>,
    )
  })
  mountedRoot = root
  mountedContainer = container
  return { container, root, queryClient }
}

function getInput(container: HTMLElement) {
  const input = container.querySelector<HTMLInputElement>('input[role="combobox"]')
  if (input == null) throw new Error('Не найден combobox')
  return input
}

function getOptions(container: HTMLElement) {
  return Array.from(container.querySelectorAll<HTMLElement>('[role="option"]'))
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function typeReplacingSelection(input: HTMLInputElement, text: string) {
  const start = input.selectionStart ?? input.value.length
  const end = input.selectionEnd ?? input.value.length
  const next = `${input.value.slice(0, start)}${text}${input.value.slice(end)}`
  setInputValue(input, next)
}

async function wait(ms: number) {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, ms))
  })
}

async function flushAct(delay = 10) {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, delay))
  })
}

async function waitUntil(check: () => void, timeout = 2000) {
  const deadline = Date.now() + timeout
  let lastError: unknown
  while (true) {
    try {
      await flushAct()
      check()
      return
    } catch (error) {
      lastError = error
      if (Date.now() >= deadline) throw lastError
    }
  }
}

async function waitForSearchCalls(count: number) {
  await waitUntil(() => {
    expect(searchGlobalMock).toHaveBeenCalledTimes(count)
  })
}

async function waitForText(container: HTMLElement, text: string) {
  await waitUntil(() => {
    expect(container.textContent).toContain(text)
  })
}

function pressKey(key: string) {
  return new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })
}

function pointerDown(element: EventTarget, button = 0) {
  const event = new MouseEvent('pointerdown', {
    bubbles: true,
    cancelable: true,
    button,
  })
  element.dispatchEvent(event)
  return event
}

function click(element: EventTarget) {
  element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
}

function pressMouseAt(input: HTMLInputElement, position: number, button = 0) {
  const downEvent = new MouseEvent('mousedown', {
    bubbles: true,
    cancelable: true,
    button,
  })
  act(() => {
    input.dispatchEvent(downEvent)
    if (!downEvent.defaultPrevented) {
      input.focus()
      input.setSelectionRange(position, position)
    }
  })
  return downEvent
}

function releaseMouseAndClick(element: HTMLElement) {
  act(() => {
    element.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, cancelable: true }))
    element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
  })
}

beforeEach(() => {
  searchGlobalMock.mockResolvedValue({ sections: [] })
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

describe('StockpilePicker', () => {
  it('не отправляет запрос при пустом и пробельном запросе и не открывается по фокусу без optional', async () => {
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      setInputValue(input, '   ')
    })
    await wait(250)
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('отправляет обрезанный запрос с категорией stockpiles после debounce и показывает только склады', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, '  север  ')
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()

    await waitForSearchCalls(1)
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'север',
      categories: ['stockpiles'],
    })
    await waitForText(container, 'Северный склад')
    expect(container.textContent).not.toContain('Проект-обманка')
    expect(getOptions(container).map((option) => option.textContent?.trim())).toEqual([
      'Северный склад',
      'Южный склад',
    ])
  })

  it('показывает загрузку и скрывает устаревшие результаты, пока второй запрос в полёте', async () => {
    let resolveSecond: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSecond = resolve
        }),
    )
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')

    act(() => {
      setInputValue(input, 'южный')
    })
    expect(container.textContent).toContain('Поиск…')
    expect(container.textContent).not.toContain('Северный склад')
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)

    await waitForSearchCalls(2)
    await flushAct()
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'южный',
      categories: ['stockpiles'],
    })
    expect(container.textContent).toContain('Поиск…')
    expect(container.textContent).not.toContain('Северный склад')
    expect(getOptions(container)).toHaveLength(0)

    await act(async () => {
      resolveSecond(southOnlyResponse)
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
    await waitForText(container, 'Южный склад')
    expect(container.textContent).not.toContain('Поиск…')
  })

  it('держит статус загрузки до получения ответа', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await wait(250)
    expect(container.textContent).toContain('Поиск…')

    await act(async () => {
      resolveSearch(stockpileResponse)
      await new Promise((resolve) => setTimeout(resolve, 20))
    })
    expect(container.textContent).not.toContain('Поиск…')
    expect(container.textContent).toContain('Северный склад')
  })

  it('показывает ошибку и сохраняет «Без склада» в optional-режиме', async () => {
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    expect(container.textContent).toContain('Без склада')

    act(() => {
      setInputValue(input, 'ошибка')
    })
    await waitForText(container, 'Не удалось загрузить список')
    expect(getOptions(container).map((option) => option.textContent?.trim())).toEqual([
      'Без склада',
    ])
    expect(container.textContent).not.toContain('Поиск…')
  })

  it('показывает «Ничего не найдено» и сохраняет «Без склада» в optional-режиме', async () => {
    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })

    act(() => {
      setInputValue(input, 'нет')
    })
    await waitForText(container, 'Ничего не найдено')
    expect(getOptions(container).map((option) => option.textContent?.trim())).toEqual([
      'Без склада',
    ])
  })

  it('выбирает склад, показывает название и восстанавливает его после редактирования и blur', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker onChange={onChange} />,
    )
    const input = getInput(container)
    act(() => {
      input.focus()
    })

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    expect(option).toBeDefined()

    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(onChange).toHaveBeenCalledWith('7')
    expect(input.value).toBe('Северный склад')
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      setInputValue(input, 'южный')
    })
    expect(input.value).toBe('южный')
    act(() => {
      input.blur()
    })
    expect(input.value).toBe('Северный склад')
  })

  it('в optional-режиме открывает «Без склада» по фокусу без запроса и очищает значение', () => {
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )
    const input = getInput(container)
    expect(input.value).toBe('7')

    act(() => {
      input.focus()
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()
    const options = getOptions(container)
    expect(options.map((option) => option.textContent?.trim())).toEqual(['Без склада'])

    act(() => {
      const noneOption = options[0]
      if (noneOption != null) pointerDown(noneOption)
    })
    expect(onChange).toHaveBeenCalledWith(null)
    expect(input.value).toBe('')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('в optional-режиме сохраняет выбранное название при фокусе и ищет только после ввода', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    searchGlobalMock.mockResolvedValueOnce(southOnlyResponse)
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker optional onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')
    searchGlobalMock.mockClear()

    act(() => {
      input.blur()
    })
    act(() => {
      input.focus()
    })
    expect(input.value).toBe('Северный склад')
    expect(getOptions(container).map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
    ])
    await wait(250)
    expect(searchGlobalMock).not.toHaveBeenCalled()

    act(() => {
      setInputValue(input, 'южный')
    })
    await waitForSearchCalls(1)
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'южный',
      categories: ['stockpiles'],
    })
    await waitForText(container, 'Южный склад')
    expect(getOptions(container).map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
      'Южный склад',
    ])
  })

  it('показывает внешнее неизвестное значение как есть и очищает поле при null', () => {
    const onChange = vi.fn()
    const { container, root, queryClient } = mount(
      <StockpilePicker value="999" onChange={onChange} />,
    )
    const input = getInput(container)
    expect(input.value).toBe('999')

    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <StockpilePicker value={null} onChange={onChange} />
        </QueryClientProvider>,
      )
    })
    expect(input.value).toBe('')
  })

  it('навигирует стрелками по результатам и выбирает активную опцию по Enter', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const options = getOptions(container)
    expect(options).toHaveLength(2)

    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[1]?.id)
    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    act(() => {
      input.dispatchEvent(pressKey('ArrowUp'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[1]?.id)

    act(() => {
      input.dispatchEvent(pressKey('Enter'))
    })
    expect(onChange).toHaveBeenCalledWith('9')
    expect(input.value).toBe('Южный склад')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('Tab выбирает первый результат поиска, если активная опция не выбрана', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const tabEvent = pressKey('Tab')
    act(() => {
      input.dispatchEvent(tabEvent)
    })
    expect(tabEvent.defaultPrevented).toBe(true)
    expect(onChange).toHaveBeenCalledWith('7')
    expect(input.value).toBe('Северный склад')
  })

  it('Tab в optional-режиме без активной опции закрывает список и не выбирает «Без склада», а с активной — выбирает', () => {
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    const firstTab = pressKey('Tab')
    act(() => {
      input.dispatchEvent(firstTab)
    })
    expect(firstTab.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      input.blur()
      input.focus()
    })
    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    const secondTab = pressKey('Tab')
    act(() => {
      input.dispatchEvent(secondTab)
    })
    expect(secondTab.defaultPrevented).toBe(true)
    expect(onChange).toHaveBeenCalledWith(null)
    expect(input.value).toBe('')
  })

  it('закрывает список по Escape и восстанавливает отображение', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')

    const escapeEvent = pressKey('Escape')
    act(() => {
      input.dispatchEvent(escapeEvent)
    })
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe('')
  })

  it('закрывает список и отбрасывает черновик по pointerdown вне пикера', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')

    act(() => {
      pointerDown(document.body)
    })
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe('')
  })

  it('повторно открывает optional-список по клику на уже сфокусированное поле после выбора и Escape', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(document.activeElement).toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    input.setSelectionRange('Северный склад'.length, 'Северный склад'.length)
    act(() => {
      click(input)
    })
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
    expect(getOptions(container).map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
    ])
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    const callsAfterReopen = searchGlobalMock.mock.calls.length
    await wait(250)
    expect(searchGlobalMock).toHaveBeenCalledTimes(callsAfterReopen)

    act(() => {
      input.dispatchEvent(pressKey('Escape'))
    })
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(document.activeElement).toBe(input)

    act(() => {
      click(input)
    })
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
    expect(getOptions(container).map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
    ])
  })

  it('реалистичная последовательность мыши заменяет выбранное значение при вводе в optional-режиме', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')
    expect(document.activeElement).toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
    expect(getOptions(container).map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
    ])

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()

    act(() => {
      typeReplacingSelection(input, 'ю')
    })
    expect(input.value).toBe('ю')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
    ])
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'ю',
      categories: ['stockpiles'],
    })
  })

  it('реалистичная последовательность мыши заменяет выбранное значение при вводе без optional', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')
    expect(document.activeElement).toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      typeReplacingSelection(input, 'ю')
    })
    expect(input.value).toBe('ю')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
    ])
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'ю',
      categories: ['stockpiles'],
    })
  })

  it('mousedown на расфокусированном выбранном поле фокусирует и выделяет значение', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    act(() => {
      input.blur()
    })
    expect(document.activeElement).not.toBe(input)

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    act(() => {
      typeReplacingSelection(input, 'ю')
    })
    expect(input.value).toBe('ю')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
    ])
  })

  it('в режиме редактирования mousedown не предотвращается и не сбрасывает каретку', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    act(() => {
      typeReplacingSelection(input, 'ю')
    })
    expect(input.value).toBe('ю')
    act(() => {
      input.setSelectionRange(0, 0)
    })

    const downEvent = pressMouseAt(input, 0)
    expect(downEvent.defaultPrevented).toBe(false)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)
    expect(input.value).toBe('ю')

    const nonPrimaryDown = pressMouseAt(input, 0, 2)
    expect(nonPrimaryDown.defaultPrevented).toBe(false)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)
    expect(input.value).toBe('ю')
  })

  it('Escape в режиме редактирования с закрытым списком выделяет восстановленное название', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')

    act(() => {
      setInputValue(input, '')
    })
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const escapeEvent = pressKey('Escape')
    act(() => {
      input.dispatchEvent(escapeEvent)
    })
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input.value).toBe('Северный склад')
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    act(() => {
      typeReplacingSelection(input, 'з')
    })
    expect(input.value).toBe('з')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'з',
    ])
  })

  it('Escape из открытого списка в optional-режиме выделяет восстановленное название', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')

    act(() => {
      typeReplacingSelection(input, 'ю')
    })
    expect(input.value).toBe('ю')
    await waitForSearchCalls(2)
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()

    const escapeEvent = pressKey('Escape')
    act(() => {
      input.dispatchEvent(escapeEvent)
    })
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input.value).toBe('Северный склад')
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    act(() => {
      typeReplacingSelection(input, 'з')
    })
    expect(input.value).toBe('з')
    await waitForSearchCalls(3)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
      'з',
    ])
  })

  it('связывает combobox со списком и отслеживает активную опцию через aria-activedescendant', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { container } = mount(
      <ControlledPicker ariaLabel="Целевой склад" onChange={vi.fn()} />,
    )
    const input = getInput(container)

    expect(input.getAttribute('aria-label')).toBe('Целевой склад')
    expect(input.getAttribute('aria-invalid')).toBeNull()
    expect(input.getAttribute('aria-expanded')).toBe('false')
    expect(input.getAttribute('aria-controls')).toBeNull()
    expect(input.getAttribute('aria-activedescendant')).toBeNull()

    act(() => {
      setInputValue(input, 'север')
    })
    expect(input.getAttribute('aria-expanded')).toBe('true')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.getAttribute('aria-controls')).toBeNull()

    await waitForText(container, 'Северный склад')
    const listbox = container.querySelector<HTMLElement>('[role="listbox"]')
    expect(listbox).not.toBeNull()
    expect(listbox?.getAttribute('aria-label')).toBe('Целевой склад')
    expect(input.getAttribute('aria-controls')).toBe(listbox?.id)

    const options = getOptions(container)
    expect(options.every((item) => item.getAttribute('aria-selected') === 'false')).toBe(true)

    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    expect(options[0]?.getAttribute('aria-selected')).toBe('false')
    expect(options[1]?.getAttribute('aria-selected')).toBe('false')
  })

  it('помечает aria-selected выбранную опцию, не смешивая её с активной', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const firstOption = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (firstOption != null) pointerDown(firstOption)
    })

    act(() => {
      click(input)
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const options = getOptions(container)
    expect(options.map((item) => item.textContent?.trim())).toEqual([
      'Без склада',
      'Северный склад',
      'Южный склад',
    ])
    expect(options[0]?.getAttribute('aria-selected')).toBe('false')
    expect(options[1]?.getAttribute('aria-selected')).toBe('true')
    expect(options[2]?.getAttribute('aria-selected')).toBe('false')
    expect(input.getAttribute('aria-activedescendant')).toBeNull()

    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0]?.id)
    expect(options[0]?.getAttribute('aria-selected')).toBe('false')
    expect(options[1]?.getAttribute('aria-selected')).toBe('true')
    expect(options[2]?.getAttribute('aria-selected')).toBe('false')
  })

  it('передаёт invalid в aria-invalid', () => {
    const { container } = mount(
      <ControlledPicker invalid ariaLabel="Целевой склад" />,
    )
    const input = getInput(container)
    expect(input.getAttribute('aria-invalid')).toBe('true')
  })

  it('в disabled-состоянии не открывает список и не делает запрос', async () => {
    const { container } = mount(
      <ControlledPicker optional disabled ariaLabel="Целевой склад" />,
    )
    const input = getInput(container)

    expect(input.disabled).toBe(true)
    act(() => {
      input.focus()
      click(input)
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    await wait(250)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(searchGlobalMock).not.toHaveBeenCalled()
  })

  it('Escape при закрытом списке в режиме редактирования восстанавливает выбранный склад и иконку', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')
    expect(container.querySelector('[data-testid="stockpile-picker-icon"]')).not.toBeNull()

    act(() => {
      setInputValue(input, '')
    })
    expect(input.value).toBe('')
    expect(container.querySelector('[data-testid="stockpile-picker-icon"]')).toBeNull()
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const escapeEvent = pressKey('Escape')
    act(() => {
      input.dispatchEvent(escapeEvent)
    })
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input.value).toBe('Северный склад')
    expect(container.querySelector('[data-testid="stockpile-picker-icon"]')).not.toBeNull()
  })

  it('Enter без активной опции ничего не выбирает', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(<ControlledPicker onChange={onChange} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    expect(input.getAttribute('aria-activedescendant')).toBeNull()

    const enterEvent = pressKey('Enter')
    act(() => {
      input.dispatchEvent(enterEvent)
    })
    expect(enterEvent.defaultPrevented).toBe(true)
    expect(onChange).not.toHaveBeenCalled()
    expect(input.value).toBe('север')
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
  })

  it('не рендерит иконку для пустого или пробельного glyph', async () => {
    searchGlobalMock.mockResolvedValueOnce(emptyGlyphResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'без')
    })
    await waitForText(container, 'Склад без иконки')
    const option = getOptions(container)[0]
    expect(option).toBeDefined()
    expect(
      option?.querySelector('[data-testid="stockpile-picker-option-icon"]'),
    ).toBeNull()

    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Склад без иконки')
    expect(container.querySelector('[data-testid="stockpile-picker-icon"]')).toBeNull()
  })

  it('прокручивает активную опцию в видимую область', async () => {
    const original = Object.getOwnPropertyDescriptor(
      HTMLElement.prototype,
      'scrollIntoView',
    )
    const scrollSpy = vi.fn()
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      value: scrollSpy,
    })
    try {
      searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
      const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
      const input = getInput(container)

      act(() => {
        setInputValue(input, 'север')
      })
      await waitForText(container, 'Северный склад')

      act(() => {
        input.dispatchEvent(pressKey('ArrowDown'))
      })
      await flushAct()
      expect(scrollSpy).toHaveBeenCalledWith({ block: 'nearest' })
    } finally {
      if (original != null) {
        Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', original)
      } else {
        Reflect.deleteProperty(HTMLElement.prototype, 'scrollIntoView')
      }
    }
  })

  it('Shift+Tab не выбирает активную опцию и не блокирует обратный переход фокуса', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(<ControlledPicker onChange={onChange} />)
    const input = getInput(container)

    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(input.getAttribute('aria-activedescendant')).not.toBeNull()

    const shiftTabEvent = new KeyboardEvent('keydown', {
      key: 'Tab',
      shiftKey: true,
      bubbles: true,
      cancelable: true,
    })
    act(() => {
      input.dispatchEvent(shiftTabEvent)
    })
    expect(shiftTabEvent.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('Shift+Tab в optional-режиме не выбирает «Без склада»', () => {
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      input.dispatchEvent(pressKey('ArrowDown'))
    })
    expect(getOptions(container)[0]?.textContent?.trim()).toBe('Без склада')

    const shiftTabEvent = new KeyboardEvent('keydown', {
      key: 'Tab',
      shiftKey: true,
      bubbles: true,
      cancelable: true,
    })
    act(() => {
      input.dispatchEvent(shiftTabEvent)
    })
    expect(shiftTabEvent.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe('7')
  })

  it('не-основные кнопки мыши не выбирают опции списка и сохраняют фокус, список и черновик', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const onChange = vi.fn()
    const { container } = mount(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const options = getOptions(container)
    const noneOption = options.find((item) => item.textContent?.trim() === 'Без склада')
    const stockpileOption = options.find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )

    let noneDown: MouseEvent | undefined
    let stockpileDown: MouseEvent | undefined
    act(() => {
      if (noneOption != null) {
        noneDown = pointerDown(noneOption, 1)
        if (!noneDown.defaultPrevented) input.blur()
      }
      if (stockpileOption != null) {
        stockpileDown = pointerDown(stockpileOption, 2)
        if (!stockpileDown.defaultPrevented) input.blur()
      }
    })
    expect(noneDown?.defaultPrevented).toBe(true)
    expect(stockpileDown?.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(input)
    expect(onChange).not.toHaveBeenCalled()
    expect(container.querySelector('[role="listbox"]')).not.toBeNull()
    expect(input.value).toBe('север')
  })

  it('не-основные кнопки мыши не меняют выделение и не открывают список в сфокусированном поле', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    expect(input.value).toBe('Северный склад')
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(document.activeElement).toBe(input)

    input.setSelectionRange('Северный склад'.length, 'Северный склад'.length)
    const rightDown = pressMouseAt(input, 'Северный склад'.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe('Северный склад'.length)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const middleDown = pressMouseAt(input, 'Северный склад'.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe('Северный склад'.length)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })

  it('не-основные кнопки мыши не фокусируют расфокусированное выбранное поле без optional', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    act(() => {
      input.blur()
    })
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const valueBefore = input.value
    const startBefore = input.selectionStart
    const endBefore = input.selectionEnd

    const rightDown = pressMouseAt(input, valueBefore.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)

    const middleDown = pressMouseAt(input, valueBefore.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)
  })

  it('не-основные кнопки мыши не фокусируют расфокусированное выбранное поле в optional-режиме', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      setInputValue(input, 'север')
    })
    await waitForText(container, 'Северный склад')
    const option = getOptions(container).find(
      (item) => item.textContent?.trim() === 'Северный склад',
    )
    act(() => {
      if (option != null) pointerDown(option)
    })
    act(() => {
      input.blur()
    })
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()

    const valueBefore = input.value
    const startBefore = input.selectionStart
    const endBefore = input.selectionEnd

    const rightDown = pressMouseAt(input, valueBefore.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)

    const middleDown = pressMouseAt(input, valueBefore.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
    expect(input.value).toBe(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)
  })

  it('не-основная кнопка мыши не фокусирует и не открывает пустое optional-поле', () => {
    const { container } = mount(<ControlledPicker optional onChange={vi.fn()} />)
    const input = getInput(container)

    act(() => {
      input.focus()
    })
    act(() => {
      input.blur()
    })
    expect(document.activeElement).not.toBe(input)

    const downEvent = pressMouseAt(input, 0, 2)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(input)
    expect(container.querySelector('[role="listbox"]')).toBeNull()
  })
})
