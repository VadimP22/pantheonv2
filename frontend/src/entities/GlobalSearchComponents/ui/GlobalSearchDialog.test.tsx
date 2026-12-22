// @vitest-environment jsdom

import { act, useState } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, describe, expect, it, vi } from 'vitest'
import GlobalSearchDialog from './GlobalSearchDialog.tsx'
import type { GlobalSearchFilterId } from './GlobalSearchDialog.tsx'
import type { GlobalSearchSectionDTO } from '../../../shared/generated/dto.ts'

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
  isError = false,
  errorMessage = null,
  onFilterChangeSpy,
}: {
  sections?: readonly GlobalSearchSectionDTO[]
  isLoading?: boolean
  isError?: boolean
  errorMessage?: string | null
  onFilterChangeSpy?: (filter: GlobalSearchFilterId) => void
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
            onFilterChangeSpy?.(filter)
          }}
          sections={sections}
          activeIndex={activeIndex}
          onActiveIndexChange={setActiveIndex}
          onOpenResult={() => setIsOpen(false)}
          onClose={() => setIsOpen(false)}
          returnFocusTarget={returnFocusTarget}
          isLoading={isLoading}
          isFetching={false}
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
    isError?: boolean
    errorMessage?: string | null
    onFilterChangeSpy?: (filter: GlobalSearchFilterId) => void
  } = {},
) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)

  act(() => {
    root.render(<SearchHarness sections={sections} {...options} />)
  })

  const opener = container.querySelector<HTMLButtonElement>('button')
  if (opener == null) throw new Error('Не найдена кнопка открытия поиска')

  return { container, opener, root }
}

function spyOnOptionScroll(id: string) {
  const option = document.getElementById(id)
  if (option == null) throw new Error('Не найдена опция результата')
  const spy = vi.fn()
  Object.defineProperty(option, 'scrollIntoView', {
    configurable: true,
    value: spy,
  })
  return spy
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  document.body.removeAttribute('tabindex')
  mountedRoot = undefined
  mountedContainer = undefined
})

describe('GlobalSearchDialog focus management', () => {
  it('moves focus into the query field and restores it after Escape from outside the dialog', () => {
    const rendered = renderSearchHarness()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    expect(queryInput).not.toBeNull()
    expect(document.activeElement).toBe(queryInput)

    act(() => {
      rendered.opener.focus()
      rendered.opener.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }),
      )
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(rendered.opener)
  })

  it('restores focus to the opener after a backdrop click', async () => {
    const rendered = renderSearchHarness()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const dialog = rendered.container.querySelector<HTMLElement>('[role="dialog"]')
    if (dialog == null) throw new Error('Не найден диалог поиска')
    const backdrop = dialog.parentElement
    if (backdrop == null) throw new Error('Не найден фон диалога')

    act(() => {
      dialog.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
      backdrop.dispatchEvent(
        new MouseEvent('pointerdown', { bubbles: true, cancelable: true }),
      )
    })
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    document.body.setAttribute('tabindex', '-1')
    await act(async () => {
      document.body.focus()
      expect(document.activeElement).toBe(document.body)
      backdrop.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(rendered.opener)
  })

  it('keeps Tab and Shift+Tab navigation inside the dialog', () => {
    const rendered = renderSearchHarness()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const dialog = rendered.container.querySelector<HTMLElement>('[role="dialog"]')
    if (dialog == null) throw new Error('Не найден диалог поиска')

    const focusable = Array.from(
      dialog.querySelectorAll<HTMLElement>(
        'button:not([disabled]):not([tabindex="-1"]), input:not([disabled]):not([tabindex="-1"]), [href]:not([tabindex="-1"]), [tabindex]:not([tabindex="-1"])',
      ),
    )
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

    act(() => {
      last.focus()
      last.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }),
      )
    })
    expect(document.activeElement).toBe(first)

    act(() => {
      first.focus()
      first.dispatchEvent(
        new KeyboardEvent('keydown', {
          key: 'Tab',
          shiftKey: true,
          bubbles: true,
          cancelable: true,
        }),
      )
    })
    expect(document.activeElement).toBe(last)
  })

  it('links the combobox active descendant to the keyboard-selected option', () => {
    const rendered = renderSearchHarness(sampleSections)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    expect(queryInput?.getAttribute('role')).toBe('combobox')
    expect(queryInput?.getAttribute('aria-expanded')).toBe('true')

    const resultsListId = queryInput?.getAttribute('aria-controls')
    expect(resultsListId).not.toBeNull()
    const resultsList = document.getElementById(resultsListId ?? '')
    expect(resultsList?.getAttribute('role')).toBe('listbox')
    expect(queryInput?.getAttribute('aria-activedescendant')).toBeNull()

    act(() => {
      queryInput?.dispatchEvent(
        new KeyboardEvent('keydown', {
          key: 'ArrowDown',
          bubbles: true,
          cancelable: true,
        }),
      )
    })

    const firstOptionId = queryInput?.getAttribute('aria-activedescendant')
    expect(firstOptionId).toBe(`${resultsListId}-option-0`)
    const firstOption = firstOptionId == null ? null : document.getElementById(firstOptionId)
    expect(firstOption?.getAttribute('role')).toBe('option')
    expect(firstOption?.getAttribute('aria-selected')).toBe('true')
    expect(firstOption?.getAttribute('tabindex')).toBe('-1')
    expect(
      rendered.container.querySelectorAll('[role="option"][tabindex="0"]'),
    ).toHaveLength(0)

    act(() => {
      queryInput?.dispatchEvent(
        new KeyboardEvent('keydown', {
          key: 'ArrowDown',
          bubbles: true,
          cancelable: true,
        }),
      )
    })

    const secondOptionId = queryInput?.getAttribute('aria-activedescendant')
    expect(secondOptionId).toBe(`${resultsListId}-option-1`)
    expect(document.getElementById(secondOptionId ?? '')?.getAttribute('aria-selected')).toBe(
      'true',
    )
  })

  it('scrolls the keyboard-active option into view', () => {
    const rendered = renderSearchHarness(sampleSections)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    const resultsListId = queryInput?.getAttribute('aria-controls')
    expect(resultsListId).not.toBeNull()

    const firstScroll = spyOnOptionScroll(`${resultsListId}-option-0`)
    const secondScroll = spyOnOptionScroll(`${resultsListId}-option-1`)

    const pressArrow = (key: 'ArrowDown' | 'ArrowUp') => {
      act(() => {
        queryInput?.dispatchEvent(
          new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }),
        )
      })
    }

    pressArrow('ArrowDown')
    expect(firstScroll).toHaveBeenCalledWith({ block: 'nearest', inline: 'nearest' })
    expect(secondScroll).not.toHaveBeenCalled()

    pressArrow('ArrowDown')
    expect(secondScroll).toHaveBeenCalledWith({ block: 'nearest', inline: 'nearest' })

    pressArrow('ArrowUp')
    expect(firstScroll).toHaveBeenCalledTimes(2)
  })

  it('omits the active descendant when there are no results', () => {
    const rendered = renderSearchHarness()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    expect(queryInput?.getAttribute('role')).toBe('combobox')
    expect(queryInput?.getAttribute('aria-expanded')).toBe('false')
    expect(queryInput?.getAttribute('aria-activedescendant')).toBeNull()
    expect(
      document
        .getElementById(queryInput?.getAttribute('aria-controls') ?? '')
        ?.getAttribute('role'),
    ).toBe('listbox')
  })

  it('re-scrolls the active option on window resize', () => {
    const rendered = renderSearchHarness(sampleSections)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по штабу"]',
    )
    const resultsListId = queryInput?.getAttribute('aria-controls')
    expect(resultsListId).not.toBeNull()
    const scroll = spyOnOptionScroll(`${resultsListId}-option-0`)

    act(() => {
      queryInput?.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }),
      )
    })
    expect(scroll).toHaveBeenCalledTimes(1)

    act(() => {
      window.dispatchEvent(new Event('resize'))
    })
    expect(scroll).toHaveBeenCalledTimes(2)
    expect(scroll).toHaveBeenLastCalledWith({ block: 'nearest', inline: 'nearest' })
  })

  it('keeps the inert sections button visible but out of the Tab order', () => {
    const rendered = renderSearchHarness(sampleSections)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const dialog = rendered.container.querySelector<HTMLElement>('[role="dialog"]')
    expect(dialog).not.toBeNull()
    const sectionsButton = Array.from(
      dialog?.querySelectorAll<HTMLButtonElement>('button') ?? [],
    ).find((button) => button.textContent?.includes('Все разделы'))
    expect(sectionsButton).toBeDefined()
    expect(sectionsButton?.textContent).toContain('Все разделы')
    expect(sectionsButton?.getAttribute('aria-disabled')).toBe('true')
    expect(sectionsButton?.getAttribute('tabindex')).toBe('-1')

    const focusable = Array.from(
      dialog?.querySelectorAll<HTMLElement>(
        'button:not([disabled]):not([tabindex="-1"]), input:not([disabled]):not([tabindex="-1"]), [href]:not([tabindex="-1"]), [tabindex]:not([tabindex="-1"])',
      ) ?? [],
    )
    expect(focusable).not.toContain(sectionsButton)
  })

  it('показывает приглашение при пустом запросе без результатов', () => {
    const rendered = renderSearchHarness()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const status = rendered.container.querySelector('[role="status"]')
    expect(status?.textContent).toContain('Введите запрос для поиска.')
  })

  it('показывает состояние загрузки', () => {
    const rendered = renderSearchHarness([], { isLoading: true })
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const status = rendered.container.querySelector('[role="status"]')
    expect(status?.textContent).toContain('Ищем…')
  })

  it('показывает сообщение об ошибке с role alert', () => {
    const rendered = renderSearchHarness([], {
      isError: true,
      errorMessage: 'Ошибка сети',
    })
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const alert = rendered.container.querySelector('[role="alert"]')
    expect(alert?.textContent).toContain('Ошибка сети')
  })

  it('не содержит чипса участников', () => {
    const rendered = renderSearchHarness(sampleSections)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const labels = Array.from(
      rendered.container.querySelectorAll<HTMLButtonElement>('button'),
    ).map((button) => button.textContent?.trim())
    expect(labels).toContain('Везде')
    expect(labels).toContain('Проекты')
    expect(labels).toContain('Задачи')
    expect(labels).toContain('Склады')
    expect(labels).not.toContain('Участники')
  })

  it('вызывает onFilterChange и переключает aria-pressed при клике по чипсу', () => {
    const onFilterChangeSpy = vi.fn()
    const rendered = renderSearchHarness(sampleSections, { onFilterChangeSpy })
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })

    const getChip = (label: string) =>
      Array.from(
        rendered.container.querySelectorAll<HTMLButtonElement>('button'),
      ).find((button) => button.textContent?.trim() === label)

    const everywhereChip = getChip('Везде')
    const projectsChip = getChip('Проекты')
    const tasksChip = getChip('Задачи')
    const stockpilesChip = getChip('Склады')

    expect(everywhereChip?.getAttribute('aria-pressed')).toBe('true')
    expect(projectsChip?.getAttribute('aria-pressed')).toBe('false')
    expect(tasksChip?.getAttribute('aria-pressed')).toBe('false')
    expect(stockpilesChip?.getAttribute('aria-pressed')).toBe('false')

    act(() => {
      projectsChip?.click()
    })

    expect(onFilterChangeSpy).toHaveBeenCalledWith('projects')
    expect(projectsChip?.getAttribute('aria-pressed')).toBe('true')
    expect(everywhereChip?.getAttribute('aria-pressed')).toBe('false')
    expect(tasksChip?.getAttribute('aria-pressed')).toBe('false')
    expect(stockpilesChip?.getAttribute('aria-pressed')).toBe('false')

    act(() => {
      everywhereChip?.click()
    })

    expect(onFilterChangeSpy).toHaveBeenLastCalledWith('everywhere')
    expect(everywhereChip?.getAttribute('aria-pressed')).toBe('true')
    expect(projectsChip?.getAttribute('aria-pressed')).toBe('false')
  })
})
