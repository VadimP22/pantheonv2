// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { listTasks, updateTask } from '../../../shared/api/tasks.ts'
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
  updateTask: vi.fn(),
}))

const listTasksMock = vi.mocked(listTasks)
const updateTaskMock = vi.mocked(updateTask)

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
  vi.clearAllMocks()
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

function renderList() {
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
  return container
}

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

  it('завершает ресурсную задачу через updateTask и не удаляет её', async () => {
    const task = makeTask({
      id: 7,
      name: 'Собрать ресурсы',
      is_checkbox: false,
      stockpile_id: 3,
      stockpile_name: 'Склад',
      item_count: 10,
      target_item_count: 10,
    })
    listTasksMock.mockResolvedValue(makePage([task], 1, 1))
    updateTaskMock.mockResolvedValueOnce({ ...task, done: true })
    const container = renderList()
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Собрать ресурсы')
    })
    act(() => {
      getButtonByText(container, 'Завершить')?.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(7, { done: true })
    })
  })

  it('снимает выполнение у завершённой ресурсной задачи', async () => {
    const task = makeTask({
      id: 8,
      name: 'Готовая задача',
      is_checkbox: false,
      stockpile_id: 3,
      stockpile_name: 'Склад',
      item_count: 10,
      target_item_count: 10,
      done: true,
    })
    listTasksMock.mockResolvedValue(makePage([task], 1, 1))
    updateTaskMock.mockResolvedValueOnce({ ...task, done: false })
    const container = renderList()
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Готовая задача')
    })
    act(() => {
      getButtonByText(container, 'Снять выполнение')?.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(8, { done: false })
    })
  })

  it('переключает завершение checkbox-задачи', async () => {
    const task = makeTask({ id: 9, name: 'Чекбокс задача' })
    listTasksMock.mockResolvedValue(makePage([task], 1, 1))
    updateTaskMock.mockResolvedValueOnce({ ...task, done: true })
    const container = renderList()
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Чекбокс задача')
    })
    act(() => {
      getButtonByText(container, 'Завершить')?.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(9, { done: true })
    })
  })

  it('не показывает завершение для ресурсной задачи с недобранным количеством', async () => {
    const task = makeTask({
      id: 10,
      name: 'Недобрана',
      is_checkbox: false,
      stockpile_id: 3,
      item_count: 2,
      target_item_count: 10,
    })
    listTasksMock.mockResolvedValue(makePage([task], 1, 1))
    const container = renderList()
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Недобрана')
    })
    expect(getButtonByText(container, 'Завершить')).toBeUndefined()
  })
})
