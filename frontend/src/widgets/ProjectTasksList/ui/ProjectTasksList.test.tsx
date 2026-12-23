// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { listTasks } from '../../../shared/api/tasks.ts'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import ProjectTasksList from './ProjectTasksList.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
}))

const listTasksMock = vi.mocked(listTasks)

function makeTask(overrides: Partial<TaskDTO> & { id: number; name: string }): TaskDTO {
  return {
    description: '',
    icon_item_name: 'minecraft:stick',
    is_checkbox: true,
    done: false,
    deleted: false,
    item_id: '',
    item_count: 0,
    target_item_count: 0,
    ...overrides,
  }
}

function makePage(items: TaskDTO[]): TaskPageDTO {
  return {
    items,
    total: items.length,
    total_all: items.length,
    total_mine: items.length,
    page: 1,
    page_size: 100,
    total_pages: 1,
  }
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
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
  mountedRoot = undefined
  mountedContainer = undefined
})

function renderList(projectId: number) {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const render = (nextProjectId: number) => {
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>
            <ProjectTasksList projectId={nextProjectId} />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
  }
  render(projectId)
  mountedRoot = root
  mountedContainer = container
  return { container, root, render }
}

describe('ProjectTasksList', () => {
  it('запрашивает задачи проекта с projectId и показывает все задачи из ответа сервера', async () => {
    listTasksMock.mockResolvedValue(
      makePage([
        makeTask({
          id: 1,
          name: 'Задача проекта',
          project_id: 42,
          stockpile_name: 'Северный склад',
          stockpile_id: 7,
        }),
        makeTask({ id: 2, name: 'Задача без project_id' }),
      ]),
    )
    const { container } = renderList(42)

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('Задача проекта')
      },
      { timeout: 2000 },
    )
    expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100, projectId: 42 })
    expect(container.textContent).toContain('Северный склад')
    expect(container.textContent).toContain('Задача без project_id')
  })

  it('показывает загрузку вместо предыдущих задач при смене projectId', async () => {
    const secondPage = createDeferred<TaskPageDTO>()
    listTasksMock.mockImplementation((params = {}) => {
      if (params.projectId === 42) {
        return Promise.resolve(
          makePage([makeTask({ id: 1, name: 'Задача 42', project_id: 42 })]),
        )
      }
      return secondPage.promise
    })
    const { container, render } = renderList(42)

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('Задача 42')
      },
      { timeout: 2000 },
    )

    render(43)
    expect(container.textContent).toContain('Загрузка задач…')
    expect(container.textContent).not.toContain('Задача 42')

    await act(async () => {
      secondPage.resolve(
        makePage([makeTask({ id: 2, name: 'Задача 43', project_id: 43 })]),
      )
      await secondPage.promise
    })
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('Задача 43')
      },
      { timeout: 2000 },
    )
    expect(container.textContent).not.toContain('Задача 42')
  })

  it('shows a human-readable task loading error without raw details', async () => {
    listTasksMock.mockRejectedValue(new Error('projects: invalid input'))
    const { container } = renderList(42)

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain(
          'Не удалось загрузить задачи. Попробуйте обновить страницу.',
        )
      },
      { timeout: 2000 },
    )
    expect(container.textContent).not.toContain('projects:')
  })
})
