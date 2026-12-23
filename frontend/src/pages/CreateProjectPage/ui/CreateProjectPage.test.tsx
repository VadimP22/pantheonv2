// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import { createProject } from '../../../shared/api/projects.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import CreateProjectPage from './CreateProjectPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/projects.ts', () => ({
  createProject: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const createProjectMock = vi.mocked(createProject)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

function makeProject(overrides: Partial<ProjectDTO> = {}): ProjectDTO {
  return {
    id: 1,
    name: 'Проект',
    description: '',
    icon_id: 'minecraft:iron',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
    updated_at: '2026-01-01T00:00:00Z',
    version: 'v1',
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
        <MemoryRouter initialEntries={['/projects/create']}>
          <Routes>
            <Route path="/projects/create" element={<CreateProjectPage />} />
            <Route path="/projects" element={<span>Список проектов</span>} />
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
  createProjectMock.mockResolvedValue(makeProject())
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

describe('CreateProjectPage', () => {
  it('не создаёт проект без иконки', () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    const nameInput = rendered.container.querySelector<HTMLInputElement>('input[placeholder="Название"]')
    if (nameInput == null) throw new Error('Не найдено поле названия')
    act(() => {
      setInputValue(nameInput, 'Проект')
    })
    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    expect(alertMock).toHaveBeenCalledWith('Укажите иконку')
    expect(createProjectMock).not.toHaveBeenCalled()
  })

  it('создаёт проект с выбранной иконкой', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:iron'],
      count: 1,
    })
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    const nameInput = rendered.container.querySelector<HTMLInputElement>('input[placeholder="Название"]')
    const descriptionInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="Описание"]',
    )
    const iconInput = rendered.container.querySelector<HTMLInputElement>(
      'input[placeholder="minecraft:iron"]',
    )
    if (nameInput == null || descriptionInput == null || iconInput == null) {
      throw new Error('Не найдены поля формы проекта')
    }
    act(() => {
      setInputValue(nameInput, '  Проект  ')
      setInputValue(descriptionInput, '  Описание  ')
    })
    await selectItem(rendered.container, iconInput, 'iron', 'minecraft:iron')

    act(() => {
      getButtonByText(rendered.container, 'Создать')?.click()
    })

    await vi.waitFor(
      () => {
        expect(createProjectMock).toHaveBeenCalledWith({
          name: 'Проект',
          description: 'Описание',
          icon_id: 'minecraft:iron',
          priority: 1,
        })
      },
      { timeout: 2000 },
    )
  })
})
