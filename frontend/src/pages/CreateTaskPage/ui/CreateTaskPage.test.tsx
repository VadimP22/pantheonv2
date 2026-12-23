// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { createTask } from '../../../shared/api/tasks.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import CreateTaskPage from './CreateTaskPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/tasks.ts', () => ({
  createTask: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const createTaskMock = vi.mocked(createTask)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

function makeTask(overrides: Partial<TaskDTO> = {}): TaskDTO {
  return {
    id: 1,
    name: 'Проверка',
    description: '',
    icon_item_name: 'minecraft:barrier',
    is_checkbox: true,
    done: false,
    deleted: false,
    item_id: '',
    item_count: 0,
    target_item_count: 0,
    ...overrides,
  }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={['/tasks/create']}>
          <Routes>
            <Route path="/tasks/create" element={<CreateTaskPage />} />
            <Route path="/tasks" element={<span>Список задач</span>} />
          </Routes>
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  return { container, root, queryClient }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function selectItem(
  container: HTMLElement,
  input: HTMLInputElement,
  query: string,
  itemText: string,
) {
  act(() => {
    setInputValue(input, query)
  })
  const option = await vi.waitFor(
    () => {
      const found = Array.from(container.querySelectorAll<HTMLElement>('[role="option"]')).find(
        (candidate) => candidate.textContent?.trim() === itemText,
      )
      if (found == null) throw new Error(`Не найден вариант ${itemText}`)
      return found
    },
    { timeout: 2000 },
  )
  act(() => {
    option.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, cancelable: true }))
  })
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  createTaskMock.mockResolvedValue(makeTask())
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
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

describe('CreateTaskPage', () => {
  it('не создаёт чекбокс-задачу без иконки', () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      getButtonByText(rendered.container, 'Чекбокс')?.click()
    })
    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    expect(alertMock).toHaveBeenCalledWith('Укажите иконку (item name)')
    expect(createTaskMock).not.toHaveBeenCalled()
  })

  it('создаёт чекбокс-задачу с выбранной иконкой', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:barrier'],
      count: 1,
    })
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    act(() => {
      getButtonByText(rendered.container, 'Чекбокс')?.click()
    })
    const nameInput = rendered.container.querySelector<HTMLInputElement>('input[placeholder="Название"]')
    const iconInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="minecraft:barrier"]',
    )
    if (nameInput == null || iconInput == null) {
      throw new Error('Не найдены поля формы задачи')
    }
    act(() => {
      setInputValue(nameInput, 'Проверка')
    })
    await selectItem(rendered.container, iconInput, 'barrier', 'minecraft:barrier')

    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    await vi.waitFor(
      () => {
        expect(createTaskMock).toHaveBeenCalledWith({
          name: 'Проверка',
          description: '',
          icon_item_name: 'minecraft:barrier',
          is_checkbox: true,
          item_id: '',
          item_count: 0,
          target_item_count: 0,
          stockpile_id: undefined,
          project_id: undefined,
        })
      },
      { timeout: 2000 },
    )
  })
})
