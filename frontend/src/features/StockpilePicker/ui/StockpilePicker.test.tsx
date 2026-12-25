// @vitest-environment jsdom

import { useState } from 'react'
import type { ReactElement } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GlobalSearchResponseDTO } from '../../../shared/generated/dto.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import StockpilePicker from './StockpilePicker.tsx'
import type { StockpilePickerProps } from './StockpilePicker.tsx'

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/api/stockpile.ts', () => ({
  listStockpiles: vi.fn(),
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
const listStockpilesMock = vi.mocked(listStockpiles)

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

function renderPicker(element: ReactElement) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const wrap = (node: ReactElement) => (
    <QueryClientProvider client={queryClient}>{node}</QueryClientProvider>
  )
  const result = render(wrap(element))
  const input = screen.getByRole('combobox') as HTMLInputElement
  return {
    ...result,
    input,
    queryClient,
    rerenderPicker: (node: ReactElement) => result.rerender(wrap(node)),
  }
}

function getOptions() {
  return screen.queryAllByRole('option')
}

function getOptionTexts() {
  return getOptions().map((option) => option.textContent?.trim())
}

function changeInput(input: HTMLInputElement, value: string) {
  fireEvent.change(input, { target: { value } })
}

function pressKey(
  input: HTMLInputElement,
  key: string,
  init: { shiftKey?: boolean } = {},
) {
  const notPrevented = fireEvent.keyDown(input, { key, ...init })
  return { defaultPrevented: !notPrevented }
}

function pointerDown(element: Element, button = 0) {
  const notPrevented = fireEvent.pointerDown(element, { button })
  return { defaultPrevented: !notPrevented }
}

function pressMouseAt(
  input: HTMLInputElement,
  position: number,
  button = 0,
) {
  const notPrevented = fireEvent.mouseDown(input, { button })
  if (notPrevented) {
    act(() => {
      input.focus()
      input.setSelectionRange(position, position)
    })
  }
  return { defaultPrevented: !notPrevented }
}

function releaseMouseAndClick(element: Element) {
  fireEvent.mouseUp(element)
  fireEvent.click(element)
}

function blurWithFocusLoss(input: HTMLInputElement) {
  act(() => {
    input.blur()
  })
}

function focusInput(input: HTMLInputElement) {
  act(() => {
    input.focus()
  })
}

function waitForSearchCalls(count: number) {
  return waitFor(
    () => {
      expect(searchGlobalMock).toHaveBeenCalledTimes(count)
    },
    { timeout: 2000 },
  )
}

async function advanceFakeTime(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms)
  })
}

beforeEach(() => {
  searchGlobalMock.mockReset()
  searchGlobalMock.mockResolvedValue({ sections: [] })
  listStockpilesMock.mockReset()
  listStockpilesMock.mockResolvedValue({
    items: [
      {
        id: 7,
        name: 'Северный склад',
        dimension: 'overworld',
        icon_name: 'minecraft:chest',
        x: 0,
        y: 64,
        z: 0,
        updated_at: '2026-01-01T00:00:00Z',
        item_count: 0,
        item_type_count: 0,
      },
      {
        id: 9,
        name: 'Южный склад',
        dimension: 'nether',
        icon_name: 'minecraft:barrel',
        x: 0,
        y: 64,
        z: 0,
        updated_at: '2026-01-01T00:00:00Z',
        item_count: 0,
        item_type_count: 0,
      },
    ],
    total: 2,
    page: 1,
    page_size: 100,
    total_pages: 1,
  })
})

afterEach(cleanup)

afterEach(() => {
  vi.useRealTimers()
})

describe('StockpilePicker', () => {
  it('не отправляет поиск при пустом и пробельном запросе и открывает список по фокусу', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Северный склад', 'Южный склад'])
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      changeInput(input, '   ')
      await advanceFakeTime(250)
    } finally {
      vi.useRealTimers()
    }
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(getOptionTexts()).toEqual(['Северный склад', 'Южный склад'])
  })

  it('отправляет обрезанный запрос с категорией stockpiles после debounce и показывает только склады', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, '  север  ')
    expect(searchGlobalMock).not.toHaveBeenCalled()

    await waitForSearchCalls(1)
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'север',
      categories: ['stockpiles'],
    })
    await screen.findByText('Северный склад')
    expect(screen.queryByText('Проект-обманка')).not.toBeInTheDocument()
    expect(getOptionTexts()).toEqual(['Северный склад', 'Южный склад'])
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
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')

    changeInput(input, 'южный')
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    expect(screen.queryByText('Северный склад')).not.toBeInTheDocument()
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)

    await waitForSearchCalls(2)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'южный',
      categories: ['stockpiles'],
    })
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    expect(screen.queryByText('Северный склад')).not.toBeInTheDocument()
    expect(getOptions()).toHaveLength(0)

    resolveSecond(southOnlyResponse)
    await screen.findByText('Южный склад')
    expect(screen.queryByText('Поиск…')).not.toBeInTheDocument()
  })

  it('держит статус загрузки до получения ответа', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, 'север')
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')
    await waitForSearchCalls(1)
    expect(screen.getByRole('status')).toHaveTextContent('Поиск…')

    resolveSearch(stockpileResponse)
    await screen.findByText('Северный склад')
    expect(screen.queryByText('Поиск…')).not.toBeInTheDocument()
  })

  it('показывает ошибку и сохраняет «Без склада» в optional-режиме', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    renderPicker(<ControlledPicker optional onChange={vi.fn()} />)

    await user.tab()
    const input = screen.getByRole('combobox') as HTMLInputElement
    expect(screen.getByText('Без склада')).toBeInTheDocument()

    changeInput(input, 'ошибка')
    await screen.findByText('Не удалось загрузить список')
    expect(getOptionTexts()).toEqual(['Без склада'])
    expect(screen.queryByText('Поиск…')).not.toBeInTheDocument()
  })

  it('показывает «Ничего не найдено» и сохраняет «Без склада» в optional-режиме', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValueOnce({ sections: [] })
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'нет')
    await screen.findByText('Ничего не найдено')
    expect(getOptionTexts()).toEqual(['Без склада'])
  })

  it('выбирает склад, показывает название и восстанавливает его после редактирования и blur', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(<ControlledPicker onChange={onChange} />)
    await user.tab()

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(onChange).toHaveBeenCalledWith('7')
    expect(input).toHaveValue('Северный склад')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    changeInput(input, 'южный')
    expect(input).toHaveValue('южный')
    blurWithFocusLoss(input)
    expect(input).toHaveValue('Северный склад')
  })

  it('в optional-режиме открывает «Без склада» по фокусу без запроса и очищает значение', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    renderPicker(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )
    const input = screen.getByRole('combobox') as HTMLInputElement
    expect(input).toHaveValue('7')

    await user.tab()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })

    const noneOption = screen.getByRole('option', { name: 'Без склада' })
    pointerDown(noneOption)
    expect(onChange).toHaveBeenCalledWith(null)
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('в optional-режиме сохраняет выбранное название при фокусе и ищет только после ввода', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    searchGlobalMock.mockResolvedValueOnce(southOnlyResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(
      <ControlledPicker optional onChange={onChange} />,
    )

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')
    searchGlobalMock.mockClear()

    focusInput(input)
    blurWithFocusLoss(input)
    focusInput(input)
    expect(input).toHaveValue('Северный склад')
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    })

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      await advanceFakeTime(250)
    } finally {
      vi.useRealTimers()
    }
    expect(searchGlobalMock).not.toHaveBeenCalled()

    changeInput(input, 'южный')
    await waitForSearchCalls(1)
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'южный',
      categories: ['stockpiles'],
    })
    await screen.findByText('Южный склад')
    expect(getOptionTexts()).toEqual(['Без склада', 'Южный склад'])
  })

  it('показывает внешнее неизвестное значение как есть и очищает поле при null', () => {
    const onChange = vi.fn()
    const view = renderPicker(
      <StockpilePicker value="999" onChange={onChange} />,
    )
    expect(view.input).toHaveValue('999')

    view.rerenderPicker(<StockpilePicker value={null} onChange={onChange} />)
    expect(view.input).toHaveValue('')
  })

  it('навигирует стрелками по результатам и выбирает активную опцию по Enter', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(<ControlledPicker onChange={onChange} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const options = getOptions()
    expect(options).toHaveLength(2)

    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[1]?.id)
    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    pressKey(input, 'ArrowUp')
    expect(input).toHaveAttribute('aria-activedescendant', options[1]?.id)

    pressKey(input, 'Enter')
    expect(onChange).toHaveBeenCalledWith('9')
    expect(input).toHaveValue('Южный склад')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Tab закрывает список и не выбирает первый результат поиска', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(<ControlledPicker onChange={onChange} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const tabEvent = pressKey(input, 'Tab')
    expect(tabEvent.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(input).toHaveValue('')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Tab в optional-режиме закрывает список и не выбирает «Без склада» даже с активной опцией', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const { input } = renderPicker(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )

    await user.tab()
    const firstTab = pressKey(input, 'Tab')
    expect(firstTab.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    blurWithFocusLoss(input)
    focusInput(input)
    pressKey(input, 'ArrowDown')
    const secondTab = pressKey(input, 'Tab')
    expect(secondTab.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(input).toHaveValue('7')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('закрывает список по Escape и восстанавливает отображение', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')

    const escapeEvent = pressKey(input, 'Escape')
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('')
  })

  it('закрывает список и отбрасывает черновик по pointerdown вне пикера', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')

    pointerDown(document.body)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('')
  })

  it('повторно открывает optional-список по клику на уже сфокусированное поле после выбора и Escape', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    input.setSelectionRange('Северный склад'.length, 'Северный склад'.length)
    await user.click(input)
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    })
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    const callsAfterReopen = searchGlobalMock.mock.calls.length
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      await advanceFakeTime(250)
    } finally {
      vi.useRealTimers()
    }
    expect(searchGlobalMock).toHaveBeenCalledTimes(callsAfterReopen)

    pressKey(input, 'Escape')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveFocus()

    await user.click(input)
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    })
  })

  it('реалистичная последовательность мыши заменяет выбранное значение при вводе в optional-режиме', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')
    expect(input).toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    })

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    await user.keyboard('ю')
    expect(input).toHaveValue('ю')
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
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')
    expect(input).toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Северный склад', 'Южный склад'])
    })

    await user.keyboard('ю')
    expect(input).toHaveValue('ю')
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
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    blurWithFocusLoss(input)
    expect(input).not.toHaveFocus()

    const downEvent = pressMouseAt(input, 'Северный склад'.length)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input).toHaveFocus()
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    await user.keyboard('ю')
    expect(input).toHaveValue('ю')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
    ])
  })

  it('в режиме редактирования mousedown не предотвращается и не сбрасывает каретку', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    await user.keyboard('ю')
    expect(input).toHaveValue('ю')
    input.setSelectionRange(0, 0)

    const downEvent = pressMouseAt(input, 0)
    expect(downEvent.defaultPrevented).toBe(false)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)

    releaseMouseAndClick(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)
    expect(input).toHaveValue('ю')

    const nonPrimaryDown = pressMouseAt(input, 0, 2)
    expect(nonPrimaryDown.defaultPrevented).toBe(false)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(0)
    expect(input).toHaveValue('ю')
  })

  it('Escape в режиме редактирования с закрытым списком выделяет восстановленное название', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')

    changeInput(input, '')
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    const escapeEvent = pressKey(input, 'Escape')
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input).toHaveValue('Северный склад')
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)

    await user.keyboard('з')
    expect(input).toHaveValue('з')
    await waitForSearchCalls(2)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'з',
    ])
  })

  it('Escape из открытого списка в optional-режиме выделяет восстановленное название', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')

    await user.keyboard('ю')
    expect(input).toHaveValue('ю')
    await waitForSearchCalls(2)
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    const escapeEvent = pressKey(input, 'Escape')
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input).toHaveValue('Северный склад')
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    await user.keyboard('з')
    expect(input).toHaveValue('з')
    await waitForSearchCalls(3)
    expect(searchGlobalMock.mock.calls.map(([params]) => params.query)).toEqual([
      'север',
      'ю',
      'з',
    ])
  })

  it('связывает combobox со списком и отслеживает активную опцию через aria-activedescendant', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker ariaLabel="Целевой склад" onChange={vi.fn()} />,
    )

    expect(
      screen.getByRole('combobox', { name: 'Целевой склад' }),
    ).toBe(input)
    expect(input).toHaveAttribute('aria-label', 'Целевой склад')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(input).toHaveAttribute('aria-expanded', 'false')
    expect(input).not.toHaveAttribute('aria-controls')
    expect(input).not.toHaveAttribute('aria-activedescendant')

    changeInput(input, 'север')
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).not.toHaveAttribute('aria-controls')

    await screen.findByText('Северный склад')
    const listbox = screen.getByRole('listbox', { name: 'Целевой склад' })
    expect(input).toHaveAttribute('aria-controls', listbox.id)

    const options = getOptions()
    expect(
      options.every((item) => item.getAttribute('aria-selected') === 'false'),
    ).toBe(true)

    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    expect(options[0]).toHaveAttribute('aria-selected', 'false')
    expect(options[1]).toHaveAttribute('aria-selected', 'false')
  })

  it('помечает aria-selected выбранную опцию, не смешивая её с активной', async () => {
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const firstOption = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(firstOption)

    fireEvent.click(input)
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const options = getOptions()
    expect(getOptionTexts()).toEqual([
      'Без склада',
      'Северный склад',
      'Южный склад',
    ])
    expect(options[0]).toHaveAttribute('aria-selected', 'false')
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
    expect(options[2]).toHaveAttribute('aria-selected', 'false')
    expect(input).not.toHaveAttribute('aria-activedescendant')

    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    expect(options[0]).toHaveAttribute('aria-selected', 'false')
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
    expect(options[2]).toHaveAttribute('aria-selected', 'false')
  })

  it('передаёт invalid в aria-invalid', () => {
    const { input } = renderPicker(
      <ControlledPicker invalid ariaLabel="Целевой склад" />,
    )
    expect(input).toHaveAttribute('aria-invalid', 'true')
  })

  it('в disabled-состоянии не открывает список и не делает запрос', async () => {
    const { input } = renderPicker(
      <ControlledPicker optional disabled ariaLabel="Целевой склад" />,
    )

    expect(input).toBeDisabled()
    fireEvent.focusIn(input)
    fireEvent.click(input)
    fireEvent.keyDown(input, { key: 'ArrowDown' })

    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      await advanceFakeTime(250)
    } finally {
      vi.useRealTimers()
    }
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(listStockpilesMock).not.toHaveBeenCalled()
  })

  it('Escape при закрытом списке в режиме редактирования восстанавливает выбранный склад и иконку', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')
    expect(screen.getByTestId('stockpile-picker-icon')).toBeInTheDocument()

    changeInput(input, '')
    expect(input).toHaveValue('')
    expect(
      screen.queryByTestId('stockpile-picker-icon'),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('listbox')).toBeInTheDocument()

    const escapeEvent = pressKey(input, 'Escape')
    expect(escapeEvent.defaultPrevented).toBe(true)
    expect(input).toHaveValue('Северный склад')
    expect(screen.getByTestId('stockpile-picker-icon')).toBeInTheDocument()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Enter без активной опции ничего не выбирает', async () => {
    searchGlobalMock.mockResolvedValueOnce(stockpileResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(<ControlledPicker onChange={onChange} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    expect(input).not.toHaveAttribute('aria-activedescendant')

    const enterEvent = pressKey(input, 'Enter')
    expect(enterEvent.defaultPrevented).toBe(true)
    expect(onChange).not.toHaveBeenCalled()
    expect(input).toHaveValue('север')
    expect(screen.getByRole('listbox')).toBeInTheDocument()
  })

  it('не рендерит иконку для пустого или пробельного glyph', async () => {
    searchGlobalMock.mockResolvedValueOnce(emptyGlyphResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    changeInput(input, 'без')
    await screen.findByText('Склад без иконки')
    const option = screen.getByRole('option', { name: 'Склад без иконки' })
    expect(
      within(option).queryByTestId('stockpile-picker-option-icon'),
    ).not.toBeInTheDocument()

    pointerDown(option)
    expect(input).toHaveValue('Склад без иконки')
    expect(
      screen.queryByTestId('stockpile-picker-icon'),
    ).not.toBeInTheDocument()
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
      const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

      changeInput(input, 'север')
      await screen.findByText('Северный склад')

      pressKey(input, 'ArrowDown')
      await waitFor(() => {
        expect(scrollSpy).toHaveBeenCalledWith({ block: 'nearest' })
      })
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
    const { input } = renderPicker(<ControlledPicker onChange={onChange} />)

    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    pressKey(input, 'ArrowDown')
    expect(input).toHaveAttribute('aria-activedescendant')

    const shiftTabEvent = pressKey(input, 'Tab', { shiftKey: true })
    expect(shiftTabEvent.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('Shift+Tab в optional-режиме не выбирает «Без склада»', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const { input } = renderPicker(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )

    await user.tab()
    pressKey(input, 'ArrowDown')
    expect(getOptions()[0]).toHaveTextContent('Без склада')

    const shiftTabEvent = pressKey(input, 'Tab', { shiftKey: true })
    expect(shiftTabEvent.defaultPrevented).toBe(false)
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('7')
  })

  it('не-основные кнопки мыши не выбирают опции списка и сохраняют фокус, список и черновик', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const onChange = vi.fn()
    const { input } = renderPicker(
      <ControlledPicker initialValue="7" optional onChange={onChange} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const noneOption = screen.getByRole('option', { name: 'Без склада' })
    const stockpileOption = screen.getByRole('option', {
      name: 'Северный склад',
    })

    const noneDown = pointerDown(noneOption, 1)
    if (!noneDown.defaultPrevented) blurWithFocusLoss(input)
    const stockpileDown = pointerDown(stockpileOption, 2)
    if (!stockpileDown.defaultPrevented) blurWithFocusLoss(input)
    expect(noneDown.defaultPrevented).toBe(true)
    expect(stockpileDown.defaultPrevented).toBe(true)
    expect(input).toHaveFocus()
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    expect(input).toHaveValue('север')
  })

  it('не-основные кнопки мыши не меняют выделение и не открывают список в сфокусированном поле', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    expect(input).toHaveValue('Северный склад')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveFocus()

    input.setSelectionRange('Северный склад'.length, 'Северный склад'.length)
    const rightDown = pressMouseAt(input, 'Северный склад'.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe('Северный склад'.length)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const middleDown = pressMouseAt(input, 'Северный склад'.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(input.selectionStart).toBe('Северный склад'.length)
    expect(input.selectionEnd).toBe('Северный склад'.length)
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('не-основные кнопки мыши не фокусируют расфокусированное выбранное поле без optional', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(<ControlledPicker onChange={vi.fn()} />)

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    blurWithFocusLoss(input)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const valueBefore = input.value
    const startBefore = input.selectionStart
    const endBefore = input.selectionEnd

    const rightDown = pressMouseAt(input, valueBefore.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)

    const middleDown = pressMouseAt(input, valueBefore.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)
  })

  it('не-основные кнопки мыши не фокусируют расфокусированное выбранное поле в optional-режиме', async () => {
    const user = userEvent.setup()
    searchGlobalMock.mockResolvedValue(stockpileResponse)
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    changeInput(input, 'север')
    await screen.findByText('Северный склад')
    const option = screen.getByRole('option', { name: 'Северный склад' })
    pointerDown(option)
    blurWithFocusLoss(input)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()

    const valueBefore = input.value
    const startBefore = input.selectionStart
    const endBefore = input.selectionEnd

    const rightDown = pressMouseAt(input, valueBefore.length, 2)
    expect(rightDown.defaultPrevented).toBe(true)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)

    const middleDown = pressMouseAt(input, valueBefore.length, 1)
    expect(middleDown.defaultPrevented).toBe(true)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue(valueBefore)
    expect(input.selectionStart).toBe(startBefore)
    expect(input.selectionEnd).toBe(endBefore)
  })

  it('не-основная кнопка мыши не фокусирует и не открывает пустое optional-поле', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker(
      <ControlledPicker optional onChange={vi.fn()} />,
    )

    await user.tab()
    blurWithFocusLoss(input)
    expect(input).not.toHaveFocus()

    const downEvent = pressMouseAt(input, 0, 2)
    expect(downEvent.defaultPrevented).toBe(true)
    expect(input).not.toHaveFocus()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('открывает список по фокусу и клику для обязательного поля и не вызывает поиск', async () => {
    const user = userEvent.setup()
    const { input } = renderPicker(
      <ControlledPicker ariaLabel="Целевой склад" onChange={vi.fn()} />,
    )

    await user.click(input)
    await waitFor(() => {
      expect(getOptionTexts()).toEqual(['Северный склад', 'Южный склад'])
    })
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(searchGlobalMock).not.toHaveBeenCalled()
  })

  it('для prefilled optional показывает «Без склада», текущее значение и альтернативы', async () => {
    const { input } = renderPicker(
      <StockpilePicker
        value="9"
        valueTitle="Южный склад"
        optional
        onChange={vi.fn()}
      />,
    )
    expect(input).toHaveValue('Южный склад')

    fireEvent.focus(input)
    await screen.findByText('Северный склад')
    const options = getOptions()
    expect(getOptionTexts()).toEqual(['Без склада', 'Южный склад', 'Северный склад'])
    expect(options[0]).toHaveAttribute('aria-selected', 'false')
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
    expect(options[2]).toHaveAttribute('aria-selected', 'false')
  })

  it('синтезирует текущий склад из valueTitle, если его нет в списке', async () => {
    listStockpilesMock.mockResolvedValueOnce({
      items: [
        {
          id: 9,
          name: 'Южный склад',
          dimension: 'nether',
          icon_name: 'minecraft:barrel',
          x: 0,
          y: 64,
          z: 0,
          updated_at: '2026-01-01T00:00:00Z',
          item_count: 0,
          item_type_count: 0,
        },
      ],
      total: 1,
      page: 1,
      page_size: 100,
      total_pages: 1,
    })
    const { input } = renderPicker(
      <StockpilePicker
        value="7"
        valueTitle="Северный склад"
        optional
        onChange={vi.fn()}
      />,
    )
    fireEvent.focus(input)

    await screen.findByText('Южный склад')
    expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
    expect(getOptions()[1]).toHaveAttribute('aria-selected', 'true')
  })

  it('догружает все страницы списка складов', async () => {
    listStockpilesMock
      .mockResolvedValueOnce({
        items: [
          {
            id: 7,
            name: 'Северный склад',
            dimension: 'overworld',
            icon_name: 'minecraft:chest',
            x: 0,
            y: 64,
            z: 0,
            updated_at: '2026-01-01T00:00:00Z',
            item_count: 0,
            item_type_count: 0,
          },
        ],
        total: 2,
        page: 1,
        page_size: 100,
        total_pages: 2,
      })
      .mockResolvedValueOnce({
        items: [
          {
            id: 9,
            name: 'Южный склад',
            dimension: 'nether',
            icon_name: 'minecraft:barrel',
            x: 0,
            y: 64,
            z: 0,
            updated_at: '2026-01-01T00:00:00Z',
            item_count: 0,
            item_type_count: 0,
          },
        ],
        total: 2,
        page: 2,
        page_size: 100,
        total_pages: 2,
      })
    const { input } = renderPicker(<ControlledPicker optional onChange={vi.fn()} />)
    fireEvent.focus(input)

    await screen.findByText('Южный склад')
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(listStockpilesMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
    expect(getOptionTexts()).toEqual(['Без склада', 'Северный склад', 'Южный склад'])
  })
})
