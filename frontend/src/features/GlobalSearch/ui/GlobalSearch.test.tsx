// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GlobalSearchResponseDTO } from '../../../shared/generated/dto.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import GlobalSearch from './GlobalSearch.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

const searchGlobalMock = vi.mocked(searchGlobal)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderGlobalSearch() {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <GlobalSearch />
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  const opener = container.querySelector<HTMLButtonElement>(
    'button[aria-label="Поиск по штабу..., Ctrl K"]',
  )
  if (opener == null) throw new Error('Не найдена кнопка поиска в шапке')

  return { container, opener, root }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function getQueryInput(container: HTMLElement) {
  return container.querySelector<HTMLInputElement>('input[aria-label="Поиск по штабу"]')
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function waitForSearchCalls(count: number) {
  await vi.waitFor(
    () => {
      expect(searchGlobalMock).toHaveBeenCalledTimes(count)
    },
    { timeout: 2000 },
  )
}

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 2000 },
  )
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

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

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

describe('GlobalSearch shortcut integration', () => {
  it.each([
    { name: 'Ctrl+K', ctrlKey: true, metaKey: false },
    { name: 'Cmd+K', ctrlKey: false, metaKey: true },
  ])('does not replace the opener when $name is pressed while open', ({
    ctrlKey,
    metaKey,
  }) => {
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const dialog = rendered.container.querySelector('[role="dialog"]')
    const queryInput = getQueryInput(rendered.container)
    expect(dialog).not.toBeNull()
    expect(queryInput).not.toBeNull()
    expect(document.activeElement).toBe(queryInput)

    const shortcutEvent = new KeyboardEvent('keydown', {
      key: 'k',
      code: 'KeyK',
      ctrlKey,
      metaKey,
      bubbles: true,
      cancelable: true,
    })
    act(() => {
      window.dispatchEvent(shortcutEvent)
    })

    expect(shortcutEvent.defaultPrevented).toBe(true)
    expect(rendered.container.querySelectorAll('[role="dialog"]')).toHaveLength(1)
    expect(rendered.container.querySelector('[role="dialog"]')).toBe(dialog)
    expect(document.activeElement).toBe(queryInput)

    const closeButton = rendered.container.querySelector<HTMLButtonElement>(
      'button[aria-label="Закрыть поиск"]',
    )
    expect(closeButton).not.toBeNull()
    act(() => {
      closeButton?.click()
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(rendered.opener)
  })

  it.each([
    { name: 'Ctrl+K', ctrlKey: true, metaKey: false },
    { name: 'Cmd+K', ctrlKey: false, metaKey: true },
  ])('не открывает поиск по $name при открытом модальном диалоге', ({ ctrlKey, metaKey }) => {
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    const externalModal = document.createElement('div')
    externalModal.setAttribute('role', 'dialog')
    externalModal.setAttribute('aria-modal', 'true')
    const externalInput = document.createElement('input')
    externalModal.append(externalInput)
    document.body.append(externalModal)

    try {
      act(() => {
        externalInput.focus()
      })
      const shortcutEvent = new KeyboardEvent('keydown', {
        key: 'k',
        code: 'KeyK',
        ctrlKey,
        metaKey,
        bubbles: true,
        cancelable: true,
      })
      act(() => {
        window.dispatchEvent(shortcutEvent)
      })

      expect(shortcutEvent.defaultPrevented).toBe(true)
      expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
      expect(rendered.container.querySelector('input[aria-label="Поиск по штабу"]')).toBeNull()
      expect(document.activeElement).toBe(externalInput)
    } finally {
      externalModal.remove()
    }
  })

  it('resets query, filter and active index after close and reopen', async () => {
    searchGlobalMock.mockResolvedValue(projectResponse)
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.focus()
      rendered.opener.click()
    })

    const queryInput = getQueryInput(rendered.container)
    expect(queryInput).not.toBeNull()

    act(() => {
      if (queryInput != null) setInputValue(queryInput, 'северный')
    })
    await waitForText(rendered.container, 'Северный аванпост')

    const projectsChip = getButtonByText(rendered.container, 'Проекты')
    expect(projectsChip).toBeDefined()
    act(() => {
      projectsChip?.click()
    })
    await waitForText(rendered.container, 'Северный аванпост')

    act(() => {
      queryInput?.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }),
      )
    })

    expect(queryInput?.value).toBe('северный')
    expect(projectsChip?.getAttribute('aria-pressed')).toBe('true')
    expect(queryInput?.getAttribute('aria-activedescendant')).not.toBeNull()

    const closeButton = rendered.container.querySelector<HTMLButtonElement>(
      'button[aria-label="Закрыть поиск"]',
    )
    act(() => {
      closeButton?.click()
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(rendered.opener)

    act(() => {
      rendered.opener.click()
    })

    const reopenedInput = getQueryInput(rendered.container)
    const everywhereChip = getButtonByText(rendered.container, 'Везде')
    expect(reopenedInput?.value).toBe('')
    expect(everywhereChip?.getAttribute('aria-pressed')).toBe('true')
    expect(reopenedInput?.getAttribute('aria-activedescendant')).toBeNull()
    expect(document.activeElement).toBe(reopenedInput)
  })

  it('restores focus to the header button when opened by shortcut with nothing focused', () => {
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      const active = document.activeElement as HTMLElement | null
      active?.blur()
    })
    expect(document.activeElement).toBe(document.body)

    act(() => {
      window.dispatchEvent(
        new KeyboardEvent('keydown', {
          key: 'k',
          code: 'KeyK',
          ctrlKey: true,
          bubbles: true,
          cancelable: true,
        }),
      )
    })

    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    const closeButton = rendered.container.querySelector<HTMLButtonElement>(
      'button[aria-label="Закрыть поиск"]',
    )
    act(() => {
      closeButton?.click()
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(rendered.opener)
  })
})

describe('GlobalSearch API integration', () => {
  it('does not send a request when the dialog opens or the query is blank', async () => {
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    expect(searchGlobalMock).not.toHaveBeenCalled()
    expect(rendered.container.textContent).toContain('Введите запрос для поиска.')

    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, '   ')
    })
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 350))
    })

    expect(searchGlobalMock).not.toHaveBeenCalled()
  })

  it('sends the trimmed query with all categories after the debounce', async () => {
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, '  маркер  ')
    })

    expect(rendered.container.textContent).toContain('Ищем…')
    expect(searchGlobalMock).not.toHaveBeenCalled()
    await waitForSearchCalls(1)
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
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'маркер')
    })
    await waitForSearchCalls(1)

    act(() => {
      getButtonByText(rendered.container, chip)?.click()
    })
    await waitForSearchCalls(2)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'маркер',
      categories,
    })

    act(() => {
      getButtonByText(rendered.container, 'Везде')?.click()
    })
    await waitForSearchCalls(3)
    expect(searchGlobalMock).toHaveBeenLastCalledWith({
      query: 'маркер',
      categories: [],
    })
  })

  it('renders the sections returned by the API', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'северный')
    })

    await waitForText(rendered.container, 'Северный аванпост')
    expect(rendered.container.querySelector('[role="option"]')).not.toBeNull()
    expect(rendered.container.textContent).toContain('Проекты')
  })

  it('shows loading during debounce after a completed search', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'северный')
    })
    await waitForText(rendered.container, 'Северный аванпост')

    act(() => {
      if (input != null) setInputValue(input, 'новый запрос')
    })

    expect(rendered.container.textContent).toContain('Ищем…')
    expect(rendered.container.textContent).not.toContain('Северный аванпост')
    expect(searchGlobalMock).toHaveBeenCalledTimes(1)
    await waitForSearchCalls(2)
  })

  it('shows a loading state until the response arrives', async () => {
    let resolveSearch: (value: GlobalSearchResponseDTO) => void = () => undefined
    searchGlobalMock.mockImplementationOnce(
      () =>
        new Promise<GlobalSearchResponseDTO>((resolve) => {
          resolveSearch = resolve
        }),
    )
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'Загрузка')
    })

    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 400))
    })
    expect(rendered.container.querySelector('[role="status"]')?.textContent).toContain('Ищем…')

    await act(async () => {
      resolveSearch({ sections: [] })
      await new Promise((resolve) => setTimeout(resolve, 20))
    })
    expect(rendered.container.textContent).not.toContain('Ищем…')
  })

  it('shows an error state when the request fails', async () => {
    searchGlobalMock.mockRejectedValueOnce(new Error('boom'))
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'ошибка')
    })

    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="alert"]')).not.toBeNull()
      },
      { timeout: 2000 },
    )
    expect(rendered.container.querySelector('[role="alert"]')?.textContent).toContain(
      'Не удалось выполнить поиск',
    )

    act(() => {
      if (input != null) setInputValue(input, 'новый запрос')
    })
    expect(rendered.container.querySelector('[role="alert"]')).toBeNull()
    expect(rendered.container.textContent).toContain('Ищем…')
  })

  it('navigates to the project and closes the dialog when a result is clicked', async () => {
    searchGlobalMock.mockResolvedValueOnce(projectResponse)
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'северный')
    })
    await waitForText(rendered.container, 'Северный аванпост')

    const option = rendered.container.querySelector<HTMLElement>('[role="option"]')
    act(() => {
      option?.click()
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(rendered.container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/projects/42',
    )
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
    const rendered = renderGlobalSearch()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      rendered.opener.click()
    })
    const input = getQueryInput(rendered.container)
    act(() => {
      if (input != null) setInputValue(input, 'алмазы')
    })
    await waitForText(rendered.container, 'Собрать алмазы')

    act(() => {
      input?.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }),
      )
    })
    expect(input?.getAttribute('aria-activedescendant')).not.toBeNull()
    act(() => {
      input?.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
      )
    })

    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(rendered.container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/tasks/9',
    )
  })
})
