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
})
