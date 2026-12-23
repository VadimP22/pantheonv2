// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { listTasks } from '../../../shared/api/tasks.ts'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import ProjectTasksList from './ProjectTasksList.tsx'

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

afterEach(cleanup)

function renderList(projectId: number) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const ui = (nextProjectId: number) => (
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <ProjectTasksList projectId={nextProjectId} />
      </MemoryRouter>
    </QueryClientProvider>
  )
  const view = render(ui(projectId))
  return {
    rerender: (nextProjectId: number) => view.rerender(ui(nextProjectId)),
  }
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
    renderList(42)

    await screen.findByText('Задача проекта', {}, { timeout: 2000 })
    expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100, projectId: 42 })
    expect(screen.getByText('Северный склад')).toBeInTheDocument()
    expect(screen.getByText('Задача без project_id')).toBeInTheDocument()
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
    const { rerender } = renderList(42)

    await screen.findByText('Задача 42', {}, { timeout: 2000 })

    rerender(43)
    expect(screen.getByText('Загрузка задач…')).toBeInTheDocument()
    expect(screen.queryByText('Задача 42')).not.toBeInTheDocument()

    secondPage.resolve(
      makePage([makeTask({ id: 2, name: 'Задача 43', project_id: 43 })]),
    )
    await screen.findByText('Задача 43', {}, { timeout: 2000 })
    expect(screen.queryByText('Задача 42')).not.toBeInTheDocument()
  })

  it('shows a human-readable task loading error without raw details', async () => {
    listTasksMock.mockRejectedValue(new Error('projects: invalid input'))
    renderList(42)

    await screen.findByText(
      'Не удалось загрузить задачи. Попробуйте обновить страницу.',
      {},
      { timeout: 2000 },
    )
    expect(screen.queryByText(/projects:/)).not.toBeInTheDocument()
  })
})
