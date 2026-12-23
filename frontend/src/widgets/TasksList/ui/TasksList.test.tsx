// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import TasksList from './TasksList.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  useTasksViewStore.setState({ tab: 'all', page: 1 })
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

describe('TasksList', () => {
  it('сохраняет предыдущие задачи при загрузке следующей страницы', async () => {
    const secondPage = createDeferred<TaskPageDTO>()
    listTasksMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(
          makePage([makeTask({ id: 1, name: 'Первая задача' })], 1, 2),
        )
      }
      return secondPage.promise
    })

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
            <TasksList />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    await vi.waitFor(() => {
      expect(container.textContent).toContain('Первая задача')
    })

    act(() => {
      getButtonByText(container, 'Вперёд ›')?.click()
    })

    expect(container.textContent).toContain('Первая задача')
    expect(container.textContent).not.toContain('Загрузка задач…')
    expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 6, mine: false })

    await act(async () => {
      secondPage.resolve(
        makePage([makeTask({ id: 2, name: 'Вторая задача' })], 2, 2),
      )
      await secondPage.promise
    })
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Вторая задача')
    })
  })
})
