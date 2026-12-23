// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { deleteTask, listTasks, updateTask } from '../../../shared/api/tasks.ts'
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
  updateTask: vi.fn(),
}))

const listTasksMock = vi.mocked(listTasks)
const deleteTaskMock = vi.mocked(deleteTask)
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

beforeEach(() => {
  useTasksViewStore.setState({ tab: 'all', page: 1 })
})

afterEach(cleanup)

function renderList() {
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
}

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

    renderList()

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

  it('завершает ресурсную задачу через updateTask и не удаляет её', async () => {
    const user = userEvent.setup()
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
    renderList()

    await screen.findByText('Собрать ресурсы')
    await user.click(await screen.findByRole('button', { name: 'Завершить' }))
    await waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(7, { done: true })
    })
    expect(deleteTaskMock).not.toHaveBeenCalled()
    expect(screen.getByText('Собрать ресурсы')).toBeInTheDocument()
  })

  it('снимает выполнение у завершённой ресурсной задачи', async () => {
    const user = userEvent.setup()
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
    renderList()

    await screen.findByText('Готовая задача')
    await user.click(await screen.findByRole('button', { name: 'Снять выполнение' }))
    await waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(8, { done: false })
    })
    expect(deleteTaskMock).not.toHaveBeenCalled()
  })

  it('переключает завершение checkbox-задачи', async () => {
    const user = userEvent.setup()
    const task = makeTask({ id: 9, name: 'Чекбокс задача' })
    listTasksMock.mockResolvedValue(makePage([task], 1, 1))
    updateTaskMock.mockResolvedValueOnce({ ...task, done: true })
    renderList()

    await screen.findByText('Чекбокс задача')
    await user.click(await screen.findByRole('button', { name: 'Завершить' }))
    await waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(9, { done: true })
    })
    expect(deleteTaskMock).not.toHaveBeenCalled()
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
    renderList()

    await screen.findByText('Недобрана')
    expect(screen.queryByRole('button', { name: 'Завершить' })).not.toBeInTheDocument()
  })
})
