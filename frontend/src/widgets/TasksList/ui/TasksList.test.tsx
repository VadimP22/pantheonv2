// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import TasksList from './TasksList.tsx'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
  deleteTask: vi.fn(),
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

function makePage(items: TaskDTO[], page: number, totalPages: number): TaskPageDTO {
  return {
    items,
    total: items.length,
    total_all: items.length,
    total_mine: items.length,
    page,
    page_size: 6,
    total_pages: totalPages,
  }
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

beforeEach(() => {
  useTasksViewStore.setState({ tab: 'all', page: 1 })
})

afterEach(cleanup)

describe('TasksList', () => {
  it('сохраняет предыдущие задачи при загрузке следующей страницы', async () => {
    const user = userEvent.setup()
    const secondPage = createDeferred<TaskPageDTO>()
    listTasksMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(
          makePage([makeTask({ id: 1, name: 'Первая задача' })], 1, 2),
        )
      }
      return secondPage.promise
    })

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <TasksList />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await screen.findByText('Первая задача')
    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))

    expect(screen.getByText('Первая задача')).toBeInTheDocument()
    expect(screen.queryByText('Загрузка задач…')).not.toBeInTheDocument()
    expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 6, mine: false })

    secondPage.resolve(
      makePage([makeTask({ id: 2, name: 'Вторая задача' })], 2, 2),
    )
    await screen.findByText('Вторая задача')
  })
})
