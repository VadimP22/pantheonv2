// @vitest-environment jsdom

import { Profiler, act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { getProject } from '../../../shared/api/projects.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import ProjectOverviewPage from './ProjectOverviewPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
}))

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
}))

const getProjectMock = vi.mocked(getProject)
const listTasksMock = vi.mocked(listTasks)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderOverview(path = '/projects/42', onRender?: () => void) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route
              path="projects/:id"
              element={
                <Profiler id="project-overview" onRender={() => onRender?.()}>
                  <ProjectOverviewPage />
                </Profiler>
              }
            />
          </Routes>
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  return { container, root }
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

const project: ProjectDTO = {
  id: 42,
  name: 'Северный аванпост',
  description: 'Поселение у горы',
  icon_id: 'minecraft:chest',
  priority: 2,
  task_count: 0,
  progress_percent: 0,
  updated_at: '2026-01-01T00:00:00Z',
}

const emptyTasks: TaskPageDTO = {
  items: [],
  total: 0,
  total_all: 0,
  total_mine: 0,
  page: 1,
  page_size: 100,
  total_pages: 0,
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  getProjectMock.mockResolvedValue(project)
  listTasksMock.mockResolvedValue(emptyTasks)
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

describe('ProjectOverviewPage edit navigation', () => {
  it('navigates to the edit page when "Редактировать" is clicked', async () => {
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.textContent).toContain('Поселение у горы')
      },
      { timeout: 2000 },
    )

    const editButton = getButtonByText(rendered.container, 'Редактировать')
    expect(editButton).toBeDefined()

    act(() => {
      editButton?.click()
    })

    expect(rendered.container.querySelector('[data-testid="pathname"]')?.textContent).toBe(
      '/projects/42/edit',
    )
  })

  it('shows a human-readable not found error without raw sentinel text', async () => {
    getProjectMock.mockRejectedValue(new Error('projects: not found'))
    const rendered = renderOverview('/projects/9999')
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.textContent).toContain('Проект не найден.')
      },
      { timeout: 2000 },
    )
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(rendered.container.querySelector('aside')).toBeNull()
  })

  it('shows a generic human-readable project load error without raw details', async () => {
    getProjectMock.mockRejectedValue(new Error('boom'))
    const rendered = renderOverview('/projects/9999')
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.textContent).toContain(
          'Не удалось загрузить проект. Попробуйте обновить страницу.',
        )
      },
      { timeout: 2000 },
    )
    expect(rendered.container.textContent).not.toContain('boom')
    expect(rendered.container.querySelector('aside')).toBeNull()
  })

  it('disables edit navigation for an invalid project id', () => {
    const rendered = renderOverview('/projects/abc')
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    expect(rendered.container.textContent).toContain('Некорректный идентификатор проекта.')
    expect(getButtonByText(rendered.container, 'Редактировать')?.disabled).toBe(true)
    expect(rendered.container.querySelector('aside')).toBeNull()
  })

  it('показывает единственную вкладку и не перерисовывает страницу при клике по ней', async () => {
    const onRender = vi.fn()
    const rendered = renderOverview('/projects/42', onRender)
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(rendered.container.textContent).toContain('Поселение у горы')
      },
      { timeout: 2000 },
    )

    const tabs = rendered.container.querySelectorAll<HTMLButtonElement>('button[aria-pressed]')
    expect(tabs).toHaveLength(1)
    expect(tabs[0]?.getAttribute('aria-pressed')).toBe('true')
    expect(tabs[0]?.textContent).toContain('Задачи')
    expect(tabs[0]?.textContent).toContain('0')

    onRender.mockClear()
    act(() => {
      tabs[0]?.click()
    })
    expect(onRender).not.toHaveBeenCalled()
  })

  it('показывает информационный сайдбар проекта', async () => {
    getProjectMock.mockResolvedValue({
      ...project,
      priority: 3,
      progress_percent: 75,
      task_count: 4,
      description: 'Поселение у горы',
      updated_at: new Date(2025, 0, 5, 12, 0, 0).toISOString(),
    })
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(
          rendered.container.querySelector('aside[aria-label="Сведения о проекте"]'),
        ).not.toBeNull()
      },
      { timeout: 2000 },
    )

    const aside = rendered.container.querySelector('aside[aria-label="Сведения о проекте"]')
    expect(aside?.textContent).toContain('Высокий')
    expect(aside?.textContent).toContain('Поселение у горы')
    expect(aside?.textContent).toContain('75%')
    expect(aside?.textContent).toContain('Задач')
    expect(aside?.textContent).toContain('4')
    expect(aside?.textContent).toContain('изменено 05.01.2025')
    expect(aside?.querySelector('[role="progressbar"]')).not.toBeNull()
  })

  it('показывает заглушки для пустых и невалидных полей проекта', async () => {
    getProjectMock.mockResolvedValue({
      ...project,
      description: '',
      priority: 0,
      progress_percent: Number.NaN,
      task_count: Number.NaN,
      updated_at: 'not-a-date',
    })
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await vi.waitFor(
      () => {
        expect(
          rendered.container.querySelector('aside[aria-label="Сведения о проекте"]'),
        ).not.toBeNull()
      },
      { timeout: 2000 },
    )

    const aside = rendered.container.querySelector('aside[aria-label="Сведения о проекте"]')
    expect(aside?.textContent).toContain('Описание не задано.')
    expect(aside?.textContent).toContain('Приоритет не указан')
    expect(aside?.textContent).toContain('Дата обновления не указана')
    expect(aside?.textContent).toContain('—')
    expect(aside?.textContent).not.toContain('NaN')
    expect(aside?.textContent).not.toContain('Invalid Date')
    expect(aside?.querySelector('[role="progressbar"]')).toBeNull()
  })

  it('не показывает сайдбар до загрузки данных проекта', () => {
    getProjectMock.mockImplementation(() => new Promise<ProjectDTO>(() => {}))
    const rendered = renderOverview()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    expect(rendered.container.textContent).toContain('Загрузка данных проекта…')
    expect(rendered.container.querySelector('aside')).toBeNull()
  })
})
