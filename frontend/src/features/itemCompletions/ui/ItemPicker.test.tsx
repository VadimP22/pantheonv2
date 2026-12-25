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
      <button type="button">Следующий</button>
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

async function flushItemPickerUpdates() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0)
    await Promise.resolve()
    await vi.advanceTimersByTimeAsync(0)
    await Promise.resolve()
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

  it('управляет aria-атрибутами, активной и выбранной опцией', async () => {
    getItemCompletionsMock.mockResolvedValue({
      items: ['minecraft:stick', 'minecraft:stone'],
      count: 2,
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:stick')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByRole('listbox')

    expect(input).toHaveAttribute('aria-autocomplete', 'list')
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(input).not.toHaveAttribute('aria-activedescendant')
    const listbox = screen.getByRole('listbox')
    expect(input).toHaveAttribute('aria-controls', listbox.id)
    const options = within(listbox).getAllByRole('option')
    expect(options[0]).toHaveAttribute('aria-selected', 'true')
    expect(options[1]).toHaveAttribute('aria-selected', 'false')

    await user.keyboard('{ArrowDown}')
    expect(input).toHaveAttribute('aria-activedescendant', options[0]?.id)
    expect(options[0]).toHaveAttribute('aria-selected', 'true')
    expect(options[1]).toHaveAttribute('aria-selected', 'false')

    await user.keyboard('{ArrowDown}{ArrowUp}{ArrowUp}{Enter}')
    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
    expect(input).toHaveValue('minecraft:stone')
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).not.toHaveAttribute('aria-activedescendant')
  })

  it('на Tab закрывает список, не выбирает первый вариант и переводит фокус', async () => {
    getItemCompletionsMock.mockResolvedValue({
      items: ['minecraft:stick', 'minecraft:stone'],
      count: 2,
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByRole('listbox')

    await user.tab()

    expect(screen.getByRole('button', { name: 'Следующий' })).toHaveFocus()
    expect(onChange).not.toHaveBeenCalledWith('minecraft:stick')
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
    expect(input).toHaveValue('st')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toHaveTextContent('Выберите предмет из списка')
  })

  it('на Tab с точным itemId коммитит введённый itemId, а не первый вариант', async () => {
    getItemCompletionsMock.mockResolvedValue({
      items: ['minecraft:stick', 'minecraft:stone'],
      count: 2,
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'minecraft:stone')
    await advanceItemPickerDebounce()
    await screen.findByRole('listbox')

    await user.tab()

    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
    expect(input).toHaveValue('minecraft:stone')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('на blur с пустым текстом показывает invalid и сохраняет пустой ввод', () => {
    const onChange = vi.fn()
    renderItemPicker(onChange)
    const input = screen.getByRole('combobox')
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalled()
    expect(input).toHaveValue('')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(input).toHaveAttribute('aria-describedby', screen.getByRole('alert').id)
    expect(screen.getByRole('alert')).toHaveTextContent('Выберите предмет из списка')
  })

  it('на blur с неизвестным текстом вызывает onChange(null) и сохраняет черновик после rerender', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:stick'], count: 1 })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange, rerender } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'неизвестный')
    await advanceItemPickerDebounce()
    fireEvent.blur(input)

    expect(onChange).toHaveBeenCalledWith(null)
    expect(input).toHaveValue('неизвестный')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toBeInTheDocument()

    rerender(null)
    expect(input).toHaveValue('неизвестный')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toBeInTheDocument()

    await user.type(input, '!')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('на blur с точным itemId коммитит itemId', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:stick'], count: 1 })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'minecraft:stick')
    await advanceItemPickerDebounce()
    await screen.findByRole('option')
    fireEvent.blur(input)

    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(input).toHaveValue('minecraft:stick')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('на blur с точным именем предмета коммитит его itemId', async () => {
    getItemCompletionsMock.mockResolvedValue({
      items: ['minecraft:stick'],
      count: 1,
      item_names: { 'minecraft:stick': 'Палка' },
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'палка')
    await advanceItemPickerDebounce()
    await screen.findByText('Палка')
    fireEvent.blur(input)

    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(input).toHaveValue('minecraft:stick')
    expect(input).not.toHaveAttribute('aria-invalid')
  })

  it('откладывает blur при незавершённом debounce и затем коммитит точный itemId', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:stick'], count: 1 })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'minecraft:stick')
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalled()
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    await advanceItemPickerDebounce()
    await flushItemPickerUpdates()

    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:stick')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('не использует устаревшие результаты предыдущего запроса при blur', async () => {
    let resolveSecond!: (value: { items: string[]; count: number }) => void
    const secondPromise = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveSecond = resolve
    })
    getItemCompletionsMock
      .mockResolvedValueOnce({ items: ['minecraft:stick'], count: 1 })
      .mockImplementationOnce(() => secondPromise)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'mine')
    await advanceItemPickerDebounce()
    await screen.findByRole('option')
    await user.type(input, 'craft:stick')
    await advanceItemPickerDebounce()
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalledWith('minecraft:stick')
    expect(onChange).not.toHaveBeenCalled()
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    await act(async () => {
      resolveSecond({ items: ['minecraft:stone'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).toHaveBeenCalledWith(null)
    expect(onChange).not.toHaveBeenCalledWith('minecraft:stick')
    expect(input).toHaveValue('minecraft:stick')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('коммитит точный itemId после blur во время in-flight запроса', async () => {
    let resolveQuery!: (value: { items: string[]; count: number }) => void
    const pending = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveQuery = resolve
    })
    getItemCompletionsMock.mockImplementationOnce(() => pending)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'minecraft:stone')
    await advanceItemPickerDebounce()
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalled()
    expect(input).not.toHaveAttribute('aria-invalid')

    await act(async () => {
      resolveQuery({ items: ['minecraft:stone'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:stone')
    expect(input).not.toHaveAttribute('aria-invalid')
  })

  it('инвалидирует после blur во время in-flight запроса с неизвестным результатом', async () => {
    let resolveQuery!: (value: { items: string[]; count: number }) => void
    const pending = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveQuery = resolve
    })
    getItemCompletionsMock.mockImplementationOnce(() => pending)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'minecraft:nope')
    await advanceItemPickerDebounce()
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalled()
    expect(input).not.toHaveAttribute('aria-invalid')

    await act(async () => {
      resolveQuery({ items: ['minecraft:stone'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:nope')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('повторный blur во время pending-валидации не отменяет её', async () => {
    let resolveQuery!: (value: { items: string[]; count: number }) => void
    const pending = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveQuery = resolve
    })
    getItemCompletionsMock.mockImplementationOnce(() => pending)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker(vi.fn(), 'minecraft:chest')
    const input = screen.getByRole('combobox')
    await user.clear(input)
    await user.type(input, 'minecraft:stone')
    await advanceItemPickerDebounce()
    fireEvent.blur(input)
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalled()
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    await act(async () => {
      resolveQuery({ items: ['minecraft:stone'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).toHaveBeenCalledTimes(1)
    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:stone')
    expect(input).not.toHaveAttribute('aria-invalid')
  })

  it('после внешней смены value ждёт свежую валидацию и сохраняет известное значение', async () => {
    let resolveFresh!: (value: { items: string[]; count: number }) => void
    const freshPromise = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveFresh = resolve
    })
    getItemCompletionsMock
      .mockResolvedValueOnce({ items: ['minecraft:stick'], count: 1 })
      .mockImplementationOnce(() => freshPromise)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange, rerender } = renderItemPicker(vi.fn())
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByRole('option', { name: 'minecraft:stick' })

    rerender('minecraft:chest')
    fireEvent.blur(input)

    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).not.toHaveAttribute('aria-invalid')

    await advanceItemPickerDebounce()
    await flushItemPickerUpdates()
    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).not.toHaveAttribute('aria-invalid')

    await act(async () => {
      resolveFresh({ items: ['minecraft:chest'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:chest')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('не показывает и не выбирает устаревшие placeholder-опции до завершения нового запроса', async () => {
    let resolveSecond!: (value: { items: string[]; count: number }) => void
    const secondPromise = new Promise<{ items: string[]; count: number }>((resolve) => {
      resolveSecond = resolve
    })
    getItemCompletionsMock
      .mockResolvedValueOnce({ items: ['minecraft:stick'], count: 1 })
      .mockImplementationOnce(() => secondPromise)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByRole('option', { name: 'minecraft:stick' })
    expect(input).toHaveAttribute('aria-controls')

    await user.type(input, 'o')
    await advanceItemPickerDebounce()

    expect(screen.queryByRole('option')).not.toBeInTheDocument()
    expect(screen.getByText('Поиск…')).toBeInTheDocument()
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(input).not.toHaveAttribute('aria-activedescendant')
    expect(input).not.toHaveAttribute('aria-controls')

    await user.keyboard('{ArrowDown}{Enter}')
    expect(onChange).not.toHaveBeenCalled()

    await act(async () => {
      resolveSecond({ items: ['minecraft:stone'], count: 1 })
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    const freshOption = screen.getByRole('option', { name: 'minecraft:stone' })
    expect(freshOption).toBeInTheDocument()
    expect(input).toHaveAttribute('aria-controls', screen.getByRole('listbox').id)
    await user.keyboard('{ArrowDown}{Enter}')
    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
  })

  it('не выбирает предыдущие опции в окне до срабатывания debounce', async () => {
    getItemCompletionsMock
      .mockResolvedValueOnce({ items: ['minecraft:stick'], count: 1 })
      .mockResolvedValueOnce({ items: ['minecraft:stone'], count: 1 })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    await screen.findByRole('option', { name: 'minecraft:stick' })

    fireEvent.change(input, { target: { value: 'sto' } })

    expect(screen.queryByRole('option')).not.toBeInTheDocument()
    expect(screen.getByText('Поиск…')).toBeInTheDocument()
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(input).not.toHaveAttribute('aria-controls')
    expect(input).not.toHaveAttribute('aria-activedescendant')

    fireEvent.keyDown(input, { key: 'ArrowDown' })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(onChange).not.toHaveBeenCalled()

    await advanceItemPickerDebounce()
    const freshOption = await screen.findByRole('option', { name: 'minecraft:stone' })
    expect(freshOption).toBeInTheDocument()
    fireEvent.keyDown(input, { key: 'ArrowDown' })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(onChange).toHaveBeenCalledWith('minecraft:stone')
  })

  it('на blur с внешним неизвестным value показывает invalid и вызывает onChange(null)', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:stick'], count: 1 })
    const onChange = vi.fn()
    renderItemPicker(onChange, 'minecraft:unknown')
    const input = screen.getByRole('combobox')
    fireEvent.blur(input)
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:unknown')
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('на blur с внешним известным value остаётся валидным после подтверждения completions', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:chest'], count: 1 })
    const onChange = vi.fn()
    renderItemPicker(onChange, 'minecraft:chest')
    const input = screen.getByRole('combobox')
    fireEvent.blur(input)
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:chest')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('остаётся валидным при немедленном blur сразу после выбора опции', async () => {
    getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:stick'], count: 1 })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { onChange } = renderItemPicker()
    const input = screen.getByRole('combobox')
    await user.type(input, 'st')
    await advanceItemPickerDebounce()
    const option = await screen.findByRole('option', { name: 'minecraft:stick' })

    fireEvent.pointerDown(option)
    expect(onChange).toHaveBeenCalledWith('minecraft:stick')
    expect(onChange).toHaveBeenCalledTimes(1)

    fireEvent.blur(input)

    expect(onChange).toHaveBeenCalledTimes(1)
    expect(onChange).not.toHaveBeenCalledWith(null)
    expect(input).toHaveValue('minecraft:stick')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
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
