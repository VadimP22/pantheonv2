// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { act } from 'react'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import ItemPicker from './ItemPicker.tsx'

vi.stubGlobal('jest', vi)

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

function renderItemPicker(
  onChange: (itemId: string | null) => void = vi.fn(),
  initialValue: string | null = null,
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const buildTree = (value: string | null) => (
    <QueryClientProvider client={queryClient}>
      <ItemPicker value={value} onChange={onChange} />
    </QueryClientProvider>
  )
  const result = render(buildTree(initialValue))
  const rerenderWithValue = (value: string | null) => {
    result.rerender(buildTree(value))
  }
  return { onChange, rerender: rerenderWithValue }
}

async function advanceItemPickerDebounce() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(200)
    await vi.advanceTimersByTimeAsync(0)
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

describe('ItemPicker', () => {
  it('отображает переданное снаружи значение при монтировании', () => {
    renderItemPicker(vi.fn(), 'minecraft:chest')
    expect(screen.getByRole('combobox')).toHaveValue('minecraft:chest')
  })

  it('обновляет отображаемое значение при внешнем изменении value', () => {
    const { rerender } = renderItemPicker(vi.fn(), 'minecraft:chest')
    expect(screen.getByRole('combobox')).toHaveValue('minecraft:chest')
    rerender('minecraft:diamond')
    expect(screen.getByRole('combobox')).toHaveValue('minecraft:diamond')
  })

  it('не вызывает onChange при вводе текста без выбора варианта', async () => {
    const onChange = vi.fn()
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    renderItemPicker(onChange)
    const input = screen.getByRole('combobox')
    await user.type(input, 'iron')
    await advanceItemPickerDebounce()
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
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'oak')
    await advanceItemPickerDebounce()
    await screen.findByText('Дубовое брёвно')
    const options = within(screen.getByRole('listbox')).getAllByRole('option')
    expect(options.map((option) => option.textContent?.trim())).toEqual([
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
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByText('minecraft:stick')
    const option = screen.getByRole('option')
    expect(option).toHaveTextContent('minecraft:stick')
    fireEvent.pointerDown(option)
    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(input).toHaveValue('minecraft:stick')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(getItemLocalizationMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку и пустой результат', async () => {
    getItemCompletionsMock.mockRejectedValueOnce(new Error('boom'))
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'ошибка')
    await advanceItemPickerDebounce()
    await screen.findByText('Не удалось загрузить список')
    getItemCompletionsMock.mockResolvedValueOnce({ items: [], count: 0 })
    await user.clear(input)
    await user.type(input, 'пусто')
    await advanceItemPickerDebounce()
    await screen.findByText('Ничего не найдено')
  })
})
