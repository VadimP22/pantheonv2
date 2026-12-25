// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { act } from 'react'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GlobalSearchResponseDTO } from '../../../shared/generated/dto.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import GlobalSearch from './GlobalSearch.tsx'

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.stubGlobal('jest', vi)

const searchGlobalMock = vi.mocked(searchGlobal)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderGlobalSearch() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <GlobalSearch />
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  const opener = screen.getByRole('button', {
    name: 'Поиск по штабу..., Ctrl K',
  })
  return { ...result, opener }
}

async function advanceSearchDebounce() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(300)
    await vi.advanceTimersByTimeAsync(0)
  })
}

const projectResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'projects',
      title: 'Проекты',
      results: [
        {
          id: '42',
          kind: 'project',
          glyph: 'minecraft:chest',
          title: 'Северный аванпост',
          description: 'Поселение у горы',
        },
      ],
    },
  ],
}

beforeEach(() => {
  vi.useFakeTimers()
  searchGlobalMock.mockResolvedValue({ sections: [] })
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

describe('GlobalSearch shortcut integration', () => {
  it.each([
    { name: 'Ctrl+K', ctrlKey: true, metaKey: false },
    { name: 'Cmd+K', ctrlKey: false, metaKey: true },
  ])('does not replace the opener when $name is pressed while open', async ({
    ctrlKey,
    metaKey,
  }) => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)

    const dialog = screen.getByRole('dialog')
    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    expect(dialog).toBeInTheDocument()
    expect(queryInput).toHaveFocus()

    expect(
      fireEvent.keyDown(window, {
        key: 'k',
        code: 'KeyK',
        ctrlKey,
        metaKey,
        bubbles: true,
        cancelable: true,
      }),
    ).toBe(false)

    expect(screen.getAllByRole('dialog')).toHaveLength(1)
    expect(screen.getByRole('dialog')).toBe(dialog)
    expect(queryInput).toHaveFocus()

    await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()
  })

  it.each([
    { name: 'Ctrl+K', ctrlKey: true, metaKey: false },
    { name: 'Cmd+K', ctrlKey: false, metaKey: true },
  ])('не открывает поиск по $name при открытом модальном диалоге', ({
    ctrlKey,
    metaKey,
  }) => {
    const { container } = renderGlobalSearch()
    const externalModal = document.createElement('div')
    externalModal.setAttribute('role', 'dialog')
    externalModal.setAttribute('aria-modal', 'true')
    const externalInput = document.createElement('input')
    externalModal.append(externalInput)
    document.body.append(externalModal)

    try {
      externalInput.focus()
      expect(
        fireEvent.keyDown(window, {
          key: 'k',
          code: 'KeyK',
          ctrlKey,
          metaKey,
          bubbles: true,
          cancelable: true,
        }),
      ).toBe(false)
      expect(within(container).queryByRole('dialog')).not.toBeInTheDocument()
      expect(
        within(container).queryByRole('combobox', { name: 'Поиск по штабу' }),
      ).not.toBeInTheDocument()
      expect(externalInput).toHaveFocus()
    } finally {
      externalModal.remove()
    }
  })

  it('resets query, filter and active index after close and reopen', async () => {
    searchGlobalMock.mockResolvedValue(projectResponse)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)

    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    expect(queryInput).toBeInTheDocument()
    await user.type(queryInput, 'северный')
    await advanceSearchDebounce()
    await screen.findByRole('option', { name: /Северный аванпост/ })

    const projectsChip = within(
      screen.getByRole('group', { name: 'Фильтр по разделам' }),
    ).getByRole('button', { name: 'Проекты' })
    await user.click(projectsChip)
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    const resultsList = screen.getByRole('listbox', { name: 'Результаты поиска' })
    await within(resultsList).findByRole('option', { name: /Северный аванпост/ })

    await user.keyboard('{ArrowDown}')
    expect(queryInput).toHaveValue('северный')
    expect(projectsChip).toHaveAttribute('aria-pressed', 'true')
    expect(queryInput).toHaveAttribute('aria-activedescendant')

    await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()

    await user.click(opener)
    const reopenedInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    const everywhereChip = within(
      screen.getByRole('group', { name: 'Фильтр по разделам' }),
    ).getByRole('button', { name: 'Везде' })
    expect(reopenedInput).toHaveValue('')
    expect(everywhereChip).toHaveAttribute('aria-pressed', 'true')
    expect(reopenedInput).not.toHaveAttribute('aria-activedescendant')
    expect(reopenedInput).toHaveFocus()
  })

  it('restores focus to the header button when opened by shortcut with nothing focused', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    const active = document.activeElement as HTMLElement | null
    active?.blur()
    expect(document.body).toHaveFocus()

    expect(
      fireEvent.keyDown(window, { key: 'k', code: 'KeyK', ctrlKey: true }),
    ).toBe(false)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()
  })
})

describe('GlobalSearch API integration', () => {
  it('does not send a request when the dialog opens or the query is blank', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(screen.getByRole('status')).toHaveTextContent('Введите запрос для поиска.')

    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, '   ')
    await advanceSearchDebounce()
    expect(searchGlobalMock).not.toHaveBeenCalled()
  })

  it('sends the trimmed query with all categories after the debounce', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, '  маркер  ')
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')
    expect(searchGlobalMock).not.toHaveBeenCalled()
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(1))
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'маркер',
      categories: [],
    })
  })

  it.each([
    { chip: 'Проекты', categories: ['projects'] },
    { chip: 'Задачи', categories: ['tasks'] },
    { chip: 'Склады', categories: ['stockpiles'] },
  ])('sends $chip as the selected category', async ({ chip, categories }) => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'маркер')
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(1))

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: chip }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'маркер',
      categories,
    })

    await user.click(within(filterGroup).getByRole('button', { name: 'Везде' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(3))
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'маркер',
      categories: [],
    })
  })

  it('renders the sections returned by the API', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'северный')
    await advanceSearchDebounce()

    const resultsList = screen.getByRole('listbox', { name: 'Результаты поиска' })
    const projectsSection = await within(resultsList).findByRole('group', {
      name: 'Проекты',
    })
    expect(projectsSection).toBeInTheDocument()
    expect(
      within(projectsSection).getByRole('option', { name: /Северный аванпост/ }),
    ).toBeInTheDocument()
  })

  it('shows loading during debounce after a completed search', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'северный')
    await advanceSearchDebounce()
    await screen.findByRole('option', { name: /Северный аванпост/ })

    await user.clear(input)
    await user.type(input, 'новый запрос')
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')
    expect(screen.queryByText('Северный аванпост')).not.toBeInTheDocument()
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
  })

  it('shows a loading state until the response arrives', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'Загрузка')
    await advanceSearchDebounce()
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')

    await act(async () => {
      resolveSearch({ sections: [] })
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(screen.queryByText('Ищем…')).not.toBeInTheDocument())
  })

  it('shows an error state when the request fails', async () => {
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'ошибка')
    await advanceSearchDebounce()
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Не удалось выполнить поиск')

    await user.clear(input)
    await user.type(input, 'новый запрос')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')
  })

  it('navigates to the project and closes the dialog when a result is clicked', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'северный')
    await advanceSearchDebounce()
    const option = await screen.findByRole('option', { name: /Северный аванпост/ })
    await user.click(option)

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
  })

  it('navigates to the task when Enter is pressed on the active result', async () => {
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'tasks',
          title: 'Задачи',
          results: [
            {
              id: '9',
              kind: 'task',
              glyph: 'minecraft:pickaxe',
              title: 'Собрать алмазы',
              description: '',
            },
          ],
        },
      ],
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'алмазы')
    await advanceSearchDebounce()
    await screen.findByRole('option', { name: /Собрать алмазы/ })

    await user.keyboard('{ArrowDown}')
    expect(input).toHaveAttribute('aria-activedescendant')
    await user.keyboard('{Enter}')

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks/9')
  })

  it('скрывает устаревшие результаты при смене фильтра и открывает результат нового набора', async () => {
    const stockpileResponse: GlobalSearchResponseDTO = {
      sections: [
        {
          id: 'stockpiles',
          title: 'Склады',
          results: [
            {
              id: '1',
              kind: 'stockpile',
              glyph: 'minecraft:chest',
              title: 'Алмазный склад',
              description: '',
              meta: 'Верхний мир',
            },
          ],
        },
      ],
    }
    let resolveSecond: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSecond = resolve
        }),
    )
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'северный')
    await advanceSearchDebounce()
    await screen.findByRole('option', { name: /Северный аванпост/ })

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: 'Склады' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))

    expect(
      screen.queryByRole('option', { name: /Северный аванпост/ }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')

    await user.keyboard('{ArrowDown}{Enter}')
    expect(searchGlobalMock).toHaveBeenCalledTimes(2)
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/')

    await act(async () => {
      resolveSecond(stockpileResponse)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    const newOption = await screen.findByRole('option', { name: /Алмазный склад/ })
    await user.keyboard('{ArrowDown}')
    expect(newOption).toHaveAttribute('aria-selected', 'true')
    await user.keyboard('{Enter}')

    await waitFor(() =>
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/1'),
    )
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('скрывает результаты старого запроса во время загрузки нового и открывает новый результат', async () => {
    const oldResponse: GlobalSearchResponseDTO = {
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: [
            {
              id: '1',
              kind: 'project',
              glyph: 'minecraft:diamond',
              title: 'Старый проект',
              description: '',
            },
          ],
        },
      ],
    }
    const newResponse: GlobalSearchResponseDTO = {
      sections: [
        {
          id: 'projects',
          title: 'Проекты',
          results: [
            {
              id: '7',
              kind: 'project',
              glyph: 'minecraft:chest',
              title: 'Новый проект',
              description: '',
            },
          ],
        },
      ],
    }
    let resolveSecond: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockResolvedValueOnce(oldResponse)
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSecond = resolve
        }),
    )
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'старый')
    await advanceSearchDebounce()
    await screen.findByRole('option', { name: /Старый проект/ })

    await user.clear(input)
    await user.type(input, 'новый')
    expect(screen.queryByRole('option', { name: /Старый проект/ })).not.toBeInTheDocument()
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
    expect(screen.queryByRole('option', { name: /Старый проект/ })).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')

    await user.keyboard('{ArrowDown}{Enter}')
    expect(searchGlobalMock).toHaveBeenCalledTimes(2)
    expect(screen.getByTestId('pathname')).toHaveTextContent('/')

    await act(async () => {
      resolveSecond(newResponse)
      await Promise.resolve()
      await vi.advanceTimersByTimeAsync(0)
    })

    const newOption = await screen.findByRole('option', { name: /Новый проект/ })
    await user.keyboard('{ArrowDown}')
    expect(newOption).toHaveAttribute('aria-selected', 'true')
    await user.keyboard('{Enter}')

    await waitFor(() =>
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/7'),
    )
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('не отправляет запрос после закрытия диалога с активным фильтром', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    searchGlobalMock.mockResolvedValueOnce({
      sections: [
        {
          id: 'tasks',
          title: 'Задачи',
          results: [
            {
              id: '9',
              kind: 'task',
              glyph: 'minecraft:pickaxe',
              title: 'Собрать алмазы',
              description: '',
            },
          ],
        },
      ],
    })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'алмаз')
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(1))

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: 'Задачи' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
    await screen.findByRole('option', { name: /Собрать алмазы/ })

    await user.keyboard('{Escape}')
    await advanceSearchDebounce()

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(searchGlobalMock).toHaveBeenCalledTimes(2)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'алмаз',
      categories: ['tasks'],
    })
  })

  it('не отправляет запрос после закрытия во время незавершённого дебаунса с активным фильтром', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: 'Задачи' }))
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'алмаз')
    await user.keyboard('{Escape}')
    await advanceSearchDebounce()

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(searchGlobalMock).not.toHaveBeenCalled()
  })

  it('не отправляет запрос после очистки и быстрого переключения фильтра', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'алмаз')
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(1))
    await screen.findByRole('option', { name: /Северный аванпост/ })

    await user.click(screen.getByRole('button', { name: 'Очистить запрос' }))
    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: 'Проекты' }))
    await advanceSearchDebounce()

    expect(searchGlobalMock).toHaveBeenCalledTimes(1)
    expect(input).toHaveValue('')

    await user.type(input, 'новый')
    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(2))
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'новый',
      categories: ['projects'],
    })
  })

  it('не отправляет запрос со старым query при смене фильтра во время дебаунса', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'алмаз')

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    await user.click(within(filterGroup).getByRole('button', { name: 'Задачи' }))
    expect(searchGlobalMock).not.toHaveBeenCalled()

    await advanceSearchDebounce()
    await waitFor(() => expect(searchGlobalMock).toHaveBeenCalledTimes(1))
    expect(searchGlobalMock).toHaveBeenCalledWith({
      query: 'алмаз',
      categories: ['tasks'],
    })
  })

  it('показывает примечание о лимите и ограниченную сводку для 50 результатов', async () => {
    const section = makeResultsSection(50)
    searchGlobalMock.mockResolvedValueOnce({ sections: [section] })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const { opener } = renderGlobalSearch()
    await user.click(opener)
    const input = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    await user.type(input, 'массовый')
    await advanceSearchDebounce()

    await screen.findByRole('option', { name: /Проект 01/ })
    expect(screen.getByText('Показаны первые 50 совпадений')).toBeInTheDocument()
    expect(screen.getByText('Показано 50 совпадений · 1 раздел')).toBeInTheDocument()
  })
})

function makeResultsSection(count: number): NonNullable<GlobalSearchResponseDTO['sections']>[number] {
  return {
    id: 'projects',
    title: 'Проекты',
    results: Array.from({ length: count }, (_, index) => ({
      id: String(index + 1),
      kind: 'project',
      glyph: 'minecraft:chest',
      title: `Проект ${String(index + 1).padStart(2, '0')}`,
      description: 'Массовый поиск',
    })),
  }
}
