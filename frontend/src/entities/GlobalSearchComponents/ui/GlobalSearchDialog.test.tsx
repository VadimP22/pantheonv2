// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { useState } from 'react'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import GlobalSearchDialog from './GlobalSearchDialog.tsx'
import type { GlobalSearchFilterId } from './GlobalSearchDialog.tsx'
import type {
  GlobalSearchResultDTO,
  GlobalSearchSectionDTO,
} from '../../../shared/generated/dto.ts'

const sampleSections: readonly GlobalSearchSectionDTO[] = [
  {
    id: 'projects',
    title: 'Проекты',
    results: [
      {
        id: 'project-one',
        kind: 'project',
        glyph: 'emerald',
        title: 'Первый проект',
        description: 'Описание проекта',
      },
      {
        id: 'project-two',
        kind: 'project',
        glyph: 'iron-pickaxe',
        title: 'Второй проект',
        description: 'Ещё описание',
      },
    ],
  },
]

function SearchHarness({
  sections = [],
  isLoading = false,
  isFetching = false,
  isError = false,
  errorMessage = null,
  onFilterChangeSpy,
  onOpenResultSpy,
}: {
  sections?: readonly GlobalSearchSectionDTO[]
  isLoading?: boolean
  isFetching?: boolean
  isError?: boolean
  errorMessage?: string | null
  onFilterChangeSpy?: (filter: GlobalSearchFilterId) => void
  onOpenResultSpy?: (result: GlobalSearchResultDTO) => void
}) {
  const [isOpen, setIsOpen] = useState(false)
  const [returnFocusTarget, setReturnFocusTarget] =
    useState<HTMLElement | null>(null)
  const [activeIndex, setActiveIndex] = useState(-1)
  const [activeFilter, setActiveFilter] =
    useState<GlobalSearchFilterId>('everywhere')

  const openDialog = () => {
    setReturnFocusTarget(document.activeElement as HTMLElement | null)
    setIsOpen(true)
  }

  return (
    <>
      <button type="button" onClick={openDialog}>
        Открыть поиск
      </button>
      {isOpen ? (
        <GlobalSearchDialog
          query=""
          onQueryChange={() => undefined}
          activeFilter={activeFilter}
          onFilterChange={(filter) => {
            setActiveFilter(filter)
            setActiveIndex(-1)
            onFilterChangeSpy?.(filter)
          }}
          sections={sections}
          activeIndex={activeIndex}
          onActiveIndexChange={setActiveIndex}
          onOpenResult={(result) => {
            onOpenResultSpy?.(result)
            setIsOpen(false)
          }}
          onClose={() => setIsOpen(false)}
          returnFocusTarget={returnFocusTarget}
          isLoading={isLoading}
          isFetching={isFetching}
          isError={isError}
          errorMessage={errorMessage}
        />
      ) : null}
    </>
  )
}

function renderSearchHarness(
  sections: readonly GlobalSearchSectionDTO[] = [],
  options: {
    isLoading?: boolean
    isFetching?: boolean
    isError?: boolean
    errorMessage?: string | null
    onFilterChangeSpy?: (filter: GlobalSearchFilterId) => void
    onOpenResultSpy?: (result: GlobalSearchResultDTO) => void
  } = {},
) {
  const result = render(<SearchHarness sections={sections} {...options} />)
  const opener = screen.getByRole('button', { name: 'Открыть поиск' })
  return { ...result, opener }
}

function spyOnOptionScroll(option: HTMLElement) {
  const spy = vi.fn()
  Object.defineProperty(option, 'scrollIntoView', {
    configurable: true,
    value: spy,
  })
  return spy
}

function getDialogFocusableElements(dialog: HTMLElement) {
  const filterGroup = within(dialog).getByRole('group', {
    name: 'Фильтр по разделам',
  })
  return [
    within(dialog).getByRole('button', { name: 'Закрыть поиск' }),
    within(dialog).getByRole('combobox', { name: 'Поиск по штабу' }),
    ...within(filterGroup).getAllByRole('button'),
  ]
}

afterEach(cleanup)
afterEach(() => {
  document.body.removeAttribute('tabindex')
  document.body.style.removeProperty('overflow')
  document.body.style.removeProperty('overflow-x')
  document.body.style.removeProperty('overflow-y')
})

describe('GlobalSearchDialog focus management', () => {
  it('moves focus into the query field and restores it after Escape from outside the dialog', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness()
    await user.click(opener)

    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    expect(queryInput).toBeInTheDocument()
    expect(queryInput).toHaveFocus()

    opener.focus()
    expect(opener).toHaveFocus()
    await user.keyboard('{Escape}')

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()
  })

  it('restores focus to the opener after a backdrop click', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness()
    await user.click(opener)

    const dialog = screen.getByRole('dialog')
    const backdrop = dialog.parentElement
    if (backdrop == null) throw new Error('Не найден фон диалога')

    await user.click(dialog)
    fireEvent.pointerDown(backdrop)
    expect(screen.getByRole('dialog')).toBe(dialog)

    document.body.setAttribute('tabindex', '-1')
    document.body.focus()
    expect(document.body).toHaveFocus()
    await user.click(backdrop)

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()
  })

  it('keeps Tab and Shift+Tab navigation inside the dialog', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness()
    await user.click(opener)

    const dialog = screen.getByRole('dialog')
    const focusable = getDialogFocusableElements(dialog)
    focusable.forEach((element) => {
      Object.defineProperty(element, 'offsetParent', {
        configurable: true,
        get: () => document.body,
      })
    })

    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    expect(first).toBeDefined()
    expect(last).toBeDefined()

    last.focus()
    await user.keyboard('{Tab}')
    expect(first).toHaveFocus()

    first.focus()
    await user.keyboard('{Shift>}{Tab}{/Shift}')
    expect(last).toHaveFocus()
  })

  it('links the combobox active descendant to the keyboard-selected option', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    expect(queryInput).toHaveAttribute('aria-expanded', 'true')
    const resultsList = screen.getByRole('listbox', { name: 'Результаты поиска' })
    expect(queryInput).toHaveAttribute('aria-controls', resultsList.id)
    expect(queryInput).not.toHaveAttribute('aria-activedescendant')

    await user.keyboard('{ArrowDown}')
    expect(queryInput).toHaveAttribute(
      'aria-activedescendant',
      `${resultsList.id}-option-0`,
    )
    const firstOption = screen.getByRole('option', { name: /Первый проект/ })
    expect(firstOption).toHaveAttribute('id', `${resultsList.id}-option-0`)
    expect(firstOption).toHaveAttribute('aria-selected', 'true')
    expect(firstOption).toHaveAttribute('tabindex', '-1')
    expect(
      screen
        .getAllByRole('option')
        .filter((option) => option.getAttribute('tabindex') === '0'),
    ).toHaveLength(0)

    await user.keyboard('{ArrowDown}')
    expect(queryInput).toHaveAttribute(
      'aria-activedescendant',
      `${resultsList.id}-option-1`,
    )
    const secondOption = screen.getByRole('option', { name: /Второй проект/ })
    expect(secondOption).toHaveAttribute('aria-selected', 'true')
  })

  it('scrolls the keyboard-active option into view', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const firstOption = screen.getByRole('option', { name: /Первый проект/ })
    const secondOption = screen.getByRole('option', { name: /Второй проект/ })
    const firstScroll = spyOnOptionScroll(firstOption)
    const secondScroll = spyOnOptionScroll(secondOption)

    await user.keyboard('{ArrowDown}')
    expect(firstScroll).toHaveBeenCalledWith({ block: 'nearest', inline: 'nearest' })
    expect(secondScroll).not.toHaveBeenCalled()

    await user.keyboard('{ArrowDown}')
    expect(secondScroll).toHaveBeenCalledWith({ block: 'nearest', inline: 'nearest' })

    await user.keyboard('{ArrowUp}')
    expect(firstScroll).toHaveBeenCalledTimes(2)
  })

  it('omits the active descendant when there are no results', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness()
    await user.click(opener)

    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    expect(queryInput).toHaveAttribute('aria-expanded', 'false')
    expect(queryInput).not.toHaveAttribute('aria-activedescendant')
    const resultsList = screen.getByRole('listbox', { name: 'Результаты поиска' })
    expect(queryInput).toHaveAttribute('aria-controls', resultsList.id)
  })

  it('re-scrolls the active option on window resize', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const firstOption = screen.getByRole('option', { name: /Первый проект/ })
    const scroll = spyOnOptionScroll(firstOption)

    await user.keyboard('{ArrowDown}')
    expect(scroll).toHaveBeenCalledTimes(1)
    fireEvent(window, new Event('resize'))
    expect(scroll).toHaveBeenCalledTimes(2)
    expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest', inline: 'nearest' })
  })

  it('keeps the inert sections button visible but out of the Tab order', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const dialog = screen.getByRole('dialog')
    const sectionsButton = within(dialog).getByRole('button', {
      name: 'Все разделы',
    })
    expect(sectionsButton).toHaveTextContent('Все разделы')
    expect(sectionsButton).toHaveAttribute('aria-disabled', 'true')
    expect(sectionsButton).toHaveAttribute('tabindex', '-1')
    expect(sectionsButton).toBeDisabled()
    expect(getDialogFocusableElements(dialog)).not.toContain(sectionsButton)
  })

  it('показывает приглашение при пустом запросе без результатов', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness()
    await user.click(opener)

    expect(screen.getByRole('status')).toHaveTextContent('Введите запрос для поиска.')
  })

  it('показывает состояние загрузки', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness([], { isLoading: true })
    await user.click(opener)

    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')
  })

  it('показывает сообщение об ошибке с role alert', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness([], {
      isError: true,
      errorMessage: 'Ошибка сети',
    })
    await user.click(opener)

    expect(screen.getByRole('alert')).toHaveTextContent('Ошибка сети')
  })

  it('не содержит чипса участников', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    const labels = within(filterGroup)
      .getAllByRole('button')
      .map((button) => button.textContent?.trim())
    expect(labels).toContain('Везде')
    expect(labels).toContain('Проекты')
    expect(labels).toContain('Задачи')
    expect(labels).toContain('Склады')
    expect(labels).not.toContain('Участники')
    expect(
      within(filterGroup).queryByRole('button', { name: 'Участники' }),
    ).not.toBeInTheDocument()
  })

  it('вызывает onFilterChange и переключает aria-pressed при клике по чипсу', async () => {
    const onFilterChangeSpy = vi.fn()
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections, { onFilterChangeSpy })
    await user.click(opener)

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    const everywhereChip = within(filterGroup).getByRole('button', { name: 'Везде' })
    const projectsChip = within(filterGroup).getByRole('button', { name: 'Проекты' })
    const tasksChip = within(filterGroup).getByRole('button', { name: 'Задачи' })
    const stockpilesChip = within(filterGroup).getByRole('button', { name: 'Склады' })

    expect(everywhereChip).toHaveAttribute('aria-pressed', 'true')
    expect(projectsChip).toHaveAttribute('aria-pressed', 'false')
    expect(tasksChip).toHaveAttribute('aria-pressed', 'false')
    expect(stockpilesChip).toHaveAttribute('aria-pressed', 'false')

    await user.click(projectsChip)
    expect(onFilterChangeSpy).toHaveBeenCalledWith('projects')
    expect(projectsChip).toHaveAttribute('aria-pressed', 'true')
    expect(everywhereChip).toHaveAttribute('aria-pressed', 'false')
    expect(tasksChip).toHaveAttribute('aria-pressed', 'false')
    expect(stockpilesChip).toHaveAttribute('aria-pressed', 'false')

    await user.click(everywhereChip)
    expect(onFilterChangeSpy).toHaveBeenLastCalledWith('everywhere')
    expect(everywhereChip).toHaveAttribute('aria-pressed', 'true')
    expect(projectsChip).toHaveAttribute('aria-pressed', 'false')
  })

  it('открывает выделенный результат по Enter с фокуса на чипсе и переводит фокус в поле при ArrowDown', async () => {
    const onFilterChangeSpy = vi.fn()
    const onOpenResultSpy = vi.fn()
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections, {
      onFilterChangeSpy,
      onOpenResultSpy,
    })
    await user.click(opener)

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    const projectsChip = within(filterGroup).getByRole('button', { name: 'Проекты' })
    projectsChip.focus()
    expect(projectsChip).toHaveFocus()

    await user.keyboard('{ArrowDown}')

    const queryInput = screen.getByRole('combobox', { name: 'Поиск по штабу' })
    const resultsList = screen.getByRole('listbox', { name: 'Результаты поиска' })
    const firstOption = screen.getByRole('option', { name: /Первый проект/ })
    expect(queryInput).toHaveFocus()
    expect(queryInput).toHaveAttribute(
      'aria-activedescendant',
      `${resultsList.id}-option-0`,
    )
    expect(firstOption).toHaveAttribute('aria-selected', 'true')

    await user.keyboard('{Enter}')

    expect(onOpenResultSpy).toHaveBeenCalledTimes(1)
    expect(onOpenResultSpy.mock.calls[0]?.[0]).toMatchObject({ id: 'project-one' })
    expect(onFilterChangeSpy).not.toHaveBeenCalled()
  })

  it('сохраняет обычную активацию чипса без выделенного результата', async () => {
    const onFilterChangeSpy = vi.fn()
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections, { onFilterChangeSpy })
    await user.click(opener)

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    const projectsChip = within(filterGroup).getByRole('button', { name: 'Проекты' })
    projectsChip.focus()
    await user.keyboard('{Enter}')

    expect(onFilterChangeSpy).toHaveBeenCalledWith('projects')
  })

  it('сбрасывает выделение после смены фильтра и начинает со следующего ArrowDown', async () => {
    const onFilterChangeSpy = vi.fn()
    const user = userEvent.setup()
    const { opener } = renderSearchHarness(sampleSections, { onFilterChangeSpy })
    await user.click(opener)

    await user.keyboard('{ArrowDown}')
    expect(
      screen.getByRole('option', { name: /Первый проект/ }),
    ).toHaveAttribute('aria-selected', 'true')

    const filterGroup = screen.getByRole('group', { name: 'Фильтр по разделам' })
    const projectsChip = within(filterGroup).getByRole('button', { name: 'Проекты' })
    await user.click(projectsChip)
    expect(onFilterChangeSpy).toHaveBeenCalledWith('projects')
    expect(
      screen.getByRole('option', { name: /Первый проект/ }),
    ).toHaveAttribute('aria-selected', 'false')

    await user.keyboard('{ArrowDown}')
    expect(
      screen.getByRole('option', { name: /Первый проект/ }),
    ).toHaveAttribute('aria-selected', 'true')
  })

  it('не рендерит устаревшие результаты при isFetching и не открывает их', async () => {
    const onOpenResultSpy = vi.fn()
    const user = userEvent.setup()
    const view = renderSearchHarness(sampleSections, {
      isFetching: true,
      onOpenResultSpy,
    })
    await user.click(view.opener)

    expect(screen.queryByRole('option')).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Ищем…')

    await user.keyboard('{ArrowDown}{Enter}')
    expect(onOpenResultSpy).not.toHaveBeenCalled()

    view.rerender(
      <SearchHarness
        sections={sampleSections}
        isFetching={false}
        onOpenResultSpy={onOpenResultSpy}
      />,
    )
    expect(
      screen.getByRole('option', { name: /Первый проект/ }),
    ).toBeInTheDocument()
  })

  it('показывает примечание и ограниченную сводку при 50 результатах в секции', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness([
      makeResultsSection('projects', 'Проекты', 50),
    ])
    await user.click(opener)

    const section = screen.getByRole('group', { name: 'Проекты' })
    const note = within(section).getByText('Показаны первые 50 совпадений')
    expect(note).toBeInTheDocument()
    expect(note.closest('[aria-hidden="true"]')).toBeNull()
    expect(screen.getByText('Показано 50 совпадений · 1 раздел')).toBeInTheDocument()
  })

  it('не показывает примечание и оставляет прежнюю сводку при 49 результатах', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness([
      makeResultsSection('projects', 'Проекты', 49),
    ])
    await user.click(opener)

    expect(screen.queryByText('Показаны первые 50 совпадений')).not.toBeInTheDocument()
    expect(screen.getByText('49 совпадений · 1 раздел')).toBeInTheDocument()
  })

  it('показывает примечание только у секции на лимите в смешанном наборе', async () => {
    const user = userEvent.setup()
    const { opener } = renderSearchHarness([
      makeResultsSection('projects', 'Проекты', 50),
      makeResultsSection('tasks', 'Задачи', 2),
    ])
    await user.click(opener)

    const projectsSection = screen.getByRole('group', { name: 'Проекты' })
    const tasksSection = screen.getByRole('group', { name: 'Задачи' })
    expect(
      within(projectsSection).getByText('Показаны первые 50 совпадений'),
    ).toBeInTheDocument()
    expect(
      within(tasksSection).queryByText('Показаны первые 50 совпадений'),
    ).not.toBeInTheDocument()
    expect(screen.getByText('Показано 52 совпадения · 2 раздела')).toBeInTheDocument()
  })

  it('порталит диалог, изолирует фон, блокирует прокрутку и возвращает фокус', async () => {
    const user = userEvent.setup()
    const { container, opener } = renderSearchHarness(sampleSections)
    await user.click(opener)

    const dialog = screen.getByRole('dialog')
    const backdrop = dialog.parentElement
    expect(backdrop).not.toBeNull()
    expect(backdrop?.parentElement).toBe(document.body)
    expect(container).toHaveAttribute('inert', '')
    expect(container).toHaveAttribute('aria-hidden', 'true')
    expect(dialog.closest('[aria-hidden="true"]')).toBeNull()
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')
    expect(document.body.style.getPropertyPriority('overflow')).toBe('important')

    await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(container).not.toHaveAttribute('inert')
    expect(container).not.toHaveAttribute('aria-hidden')
    expect(document.body.style.getPropertyValue('overflow')).toBe('')
    expect(opener).toHaveFocus()
  })

  it('восстанавливает заранее заданные атрибуты фона и inline-стили body', async () => {
    const extra = document.createElement('div')
    extra.setAttribute('aria-hidden', 'false')
    extra.setAttribute('inert', 'custom')
    document.body.append(extra)
    document.body.style.setProperty('overflow', 'auto', 'important')
    document.body.style.setProperty('overflow-x', 'scroll', 'important')

    try {
      const user = userEvent.setup()
      const { opener } = renderSearchHarness(sampleSections)
      await user.click(opener)

      expect(extra).toHaveAttribute('aria-hidden', 'true')
      expect(extra).toHaveAttribute('inert', '')
      expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')
      expect(document.body.style.getPropertyPriority('overflow')).toBe('important')

      await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))

      expect(extra).toHaveAttribute('aria-hidden', 'false')
      expect(extra).toHaveAttribute('inert', 'custom')
      expect(document.body.style.getPropertyValue('overflow')).toBe('auto')
      expect(document.body.style.getPropertyPriority('overflow')).toBe('important')
      expect(document.body.style.getPropertyValue('overflow-x')).toBe('scroll')
      expect(document.body.style.getPropertyPriority('overflow-x')).toBe('important')
    } finally {
      extra.remove()
      document.body.style.removeProperty('overflow')
      document.body.style.removeProperty('overflow-x')
    }
  })

  it('не оставляет следов изоляции после повторных открытий и закрытий', async () => {
    const user = userEvent.setup()
    const { container, opener } = renderSearchHarness(sampleSections)

    for (let iteration = 0; iteration < 2; iteration += 1) {
      await user.click(opener)

      expect(screen.getByRole('dialog')).toBeInTheDocument()
      expect(container).toHaveAttribute('inert', '')
      expect(container).toHaveAttribute('aria-hidden', 'true')
      expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')

      await user.click(screen.getByRole('button', { name: 'Закрыть поиск' }))

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      expect(container).not.toHaveAttribute('inert')
      expect(container).not.toHaveAttribute('aria-hidden')
      expect(document.body.style.getPropertyValue('overflow')).toBe('')
      expect(opener).toHaveFocus()
    }
  })
})

function makeResultsSection(
  id: string,
  title: string,
  count: number,
): GlobalSearchSectionDTO {
  return {
    id,
    title,
    results: Array.from({ length: count }, (_, index) => ({
      id: `${id}-${index + 1}`,
      kind: id === 'tasks' ? 'task' : 'project',
      glyph: 'emerald',
      title: `${title} ${index + 1}`,
      description: 'Описание результата',
    })),
  }
}
