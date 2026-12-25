// @vitest-environment jsdom

import {
  QueryClient,
  QueryClientProvider,
  focusManager,
  onlineManager,
} from '@tanstack/react-query'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { getProject, replaceProjectTasks, updateProject } from '../../../shared/api/projects.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { editProjectKey } from '../hooks/useEditProject.ts'
import { editProjectTasksKey } from '../hooks/useProjectTasks.ts'
import EditProjectPage from './EditProjectPage.tsx'

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
  updateProject: vi.fn(),
  replaceProjectTasks: vi.fn(),
}))

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const getProjectMock = vi.mocked(getProject)
const updateProjectMock = vi.mocked(updateProject)
const replaceProjectTasksMock = vi.mocked(replaceProjectTasks)
const listTasksMock = vi.mocked(listTasks)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

const conflictMessage =
  'Проект был изменён другим пользователем. Данные обновлены — проверьте форму и попробуйте сохранить ещё раз.'

function makeProject(overrides: Partial<ProjectDTO> = {}): ProjectDTO {
  return {
    id: 42,
    name: 'Северный аванпост',
    description: 'Поселение у горы',
    icon_id: 'minecraft:chest',
    priority: 2,
    task_count: 1,
    progress_percent: 30,
    updated_at: '2026-01-01T00:00:00Z',
    version: 'v1',
    ...overrides,
  }
}

function makeTask(overrides: Partial<TaskDTO> & { id: number; name: string }): TaskDTO {
  return {
    description: '',
    icon_item_name: 'minecraft:stick',
    is_checkbox: false,
    done: false,
    deleted: false,
    item_id: 'minecraft:stick',
    item_count: 0,
    target_item_count: 0,
    stockpile_id: undefined,
    project_id: undefined,
    ...overrides,
  }
}

function makeTaskPage(items: TaskDTO[], overrides: Partial<TaskPageDTO> = {}): TaskPageDTO {
  return {
    items,
    total: items.length,
    total_all: items.length,
    total_mine: items.length,
    page: 1,
    page_size: 100,
    total_pages: items.length === 0 ? 0 : 1,
    ...overrides,
  }
}

const attachedTask = makeTask({ id: 1, name: 'Собрать дерево', project_id: 42 })
const freeTask = makeTask({ id: 2, name: 'Добыть камень' })
const anotherFreeTask = makeTask({ id: 3, name: 'Найти железо' })
const foreignTask = makeTask({ id: 4, name: 'Чужая задача', project_id: 7 })
const allTasks = [attachedTask, freeTask, anotherFreeTask, foreignTask]

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage(path = '/projects/42/edit') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="projects/:id/edit" element={<EditProjectPage />} />
          <Route path="*" element={<span />} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )

  return { queryClient }
}

function getTaskRowAction(
  taskName: string,
  actionText: 'Привязать' | 'Отвязать',
) {
  return screen.queryByRole('button', {
    name: `${actionText} задачу «${taskName}»`,
  })
}

function getPrioritySelect() {
  const label = screen.getByText('Приоритет')
  const field = label.parentElement
  if (field == null) throw new Error('Не найдено поле приоритета')
  return within(field).getByRole('combobox')
}

type User = ReturnType<typeof userEvent.setup>

async function selectItem(
  user: User,
  input: HTMLElement,
  query: string,
  itemText: string,
) {
  await user.clear(input)
  await user.type(input, query)
  const option = await screen.findByRole('option', { name: itemText }, { timeout: 2000 })
  fireEvent.pointerDown(option)
}

function createDeferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

beforeEach(() => {
  getProjectMock.mockResolvedValue(makeProject())
  listTasksMock.mockResolvedValue(makeTaskPage(allTasks))
  updateProjectMock.mockResolvedValue(makeProject())
  replaceProjectTasksMock.mockResolvedValue(makeProject())
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
})

afterEach(cleanup)

afterEach(() => {
  focusManager.setFocused(undefined)
  onlineManager.setOnline(true)
})

describe('EditProjectPage', () => {
  it('fills the form and shows attached, available and hidden foreign tasks', async () => {
    renderPage()
    await screen.findByPlaceholderText('Название')

    expect(screen.getByPlaceholderText('Название')).toHaveValue('Северный аванпост')
    expect(screen.getByPlaceholderText('Описание')).toHaveValue('Поселение у горы')
    expect(screen.getByPlaceholderText('minecraft:iron')).toHaveValue('minecraft:chest')
    expect(getPrioritySelect()).toHaveValue('2')
    expect(screen.getByText('Собрать дерево')).toBeInTheDocument()
    expect(screen.getByText('Добыть камень')).toBeInTheDocument()
    expect(screen.getByText('Найти железо')).toBeInTheDocument()
    expect(screen.queryByText('Чужая задача')).not.toBeInTheDocument()
  })

  it('unbinds attached tasks, allows returning them and binds free tasks', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const unbindButton = getTaskRowAction('Собрать дерево', 'Отвязать')
    expect(unbindButton).toBeInTheDocument()
    if (unbindButton != null) await user.click(unbindButton)

    expect(screen.getByText('К проекту пока не привязаны задачи')).toBeInTheDocument()
    const restoreButton = getTaskRowAction('Собрать дерево', 'Привязать')
    expect(restoreButton).toBeInTheDocument()
    if (restoreButton != null) await user.click(restoreButton)
    expect(getTaskRowAction('Собрать дерево', 'Отвязать')).toBeInTheDocument()

    const bindFreeButton = getTaskRowAction('Добыть камень', 'Привязать')
    expect(bindFreeButton).toBeInTheDocument()
    if (bindFreeButton != null) await user.click(bindFreeButton)
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()
  })

  it('filters only available tasks by name case-insensitively', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const searchInput = screen.getByLabelText('Поиск по задачам')
    expect(searchInput).toBeInTheDocument()

    await user.type(searchInput, 'КАМ')
    expect(screen.getByText('Добыть камень')).toBeInTheDocument()
    expect(screen.queryByText('Найти железо')).not.toBeInTheDocument()
    expect(screen.getByText('Собрать дерево')).toBeInTheDocument()

    await user.clear(searchInput)
    await user.type(searchInput, 'нет-такого')
    expect(screen.getByText('Ничего не найдено')).toBeInTheDocument()
    expect(screen.queryByText('Добыть камень')).not.toBeInTheDocument()
    expect(screen.getByText('Собрать дерево')).toBeInTheDocument()
  })

  it('loads all task pages and saves the complete task set atomically', async () => {
    const pageOneTask = makeTask({ id: 10, name: 'Страница один', project_id: 42 })
    const pageTwoTask = makeTask({ id: 11, name: 'Страница два' })
    listTasksMock.mockImplementation(async (params = {}) => {
      const page = params.page ?? 1
      if (page === 1) {
        return makeTaskPage([pageOneTask], {
          page: 1,
          total: 2,
          total_all: 2,
          total_mine: 2,
          total_pages: 2,
        })
      }
      return makeTaskPage([pageTwoTask], {
        page: 2,
        total: 2,
        total_all: 2,
        total_mine: 2,
        total_pages: 2,
      })
    })

    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
    expect(screen.getByText('Страница два')).toBeInTheDocument()

    const bindButton = getTaskRowAction('Страница два', 'Привязать')
    if (bindButton != null) await user.click(bindButton)
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledWith(42, {
          name: 'Северный аванпост',
          description: 'Поселение у горы',
          icon_id: 'minecraft:chest',
          priority: 2,
          task_ids: [10, 11],
          expected_version: 'v1',
        })
      },
      { timeout: 2000 },
    )
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('saves project fields and task ids in one request and navigates to overview', async () => {
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:diamond'],
      count: 1,
    })
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const nameInput = screen.getByPlaceholderText('Название')
    const descriptionInput = screen.getByPlaceholderText('Описание')
    const iconInput = screen.getByPlaceholderText('minecraft:iron')
    await user.clear(nameInput)
    await user.type(nameInput, '  Новое имя  ')
    await user.clear(descriptionInput)
    await user.type(descriptionInput, '  Новое описание  ')
    await user.selectOptions(getPrioritySelect(), '3')
    await selectItem(user, iconInput, 'diamond', 'minecraft:diamond')

    const bindButton = getTaskRowAction('Добыть камень', 'Привязать')
    if (bindButton != null) await user.click(bindButton)

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledTimes(1)
        expect(updateProjectMock).toHaveBeenCalledWith(42, {
          name: 'Новое имя',
          description: 'Новое описание',
          icon_id: 'minecraft:diamond',
          priority: 3,
          task_ids: [1, 2],
          expected_version: 'v1',
        })
      },
      { timeout: 2000 },
    )
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    await waitFor(
      () => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
      },
      { timeout: 2000 },
    )
  })

  it('shows a human-readable error and stops saving when project save fails with 400', async () => {
    updateProjectMock.mockRejectedValueOnce(new ApiError('projects: invalid input', 400))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось сохранить параметры проекта: проверьте введённые данные и привязку задач.',
    )
    expect(document.body).not.toHaveTextContent('projects:')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42/edit')
  })

  it('shows not found error when project save fails with 404', async () => {
    updateProjectMock.mockRejectedValueOnce(new ApiError('projects: not found', 404))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Проект не найден. Возможно, он был удалён.',
    )
    expect(document.body).not.toHaveTextContent('projects:')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('shows a generic error without raw details when project save fails unexpectedly', async () => {
    updateProjectMock.mockRejectedValueOnce(new Error('boom'))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось сохранить параметры проекта. Попробуйте ещё раз.',
    )
    expect(document.body).not.toHaveTextContent('boom')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('не загружает задачи до получения проекта с версией', async () => {
    const projectDeferred = createDeferred<ProjectDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    listTasksMock.mockClear()
    renderPage()

    expect(listTasksMock).not.toHaveBeenCalled()
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()

    await act(async () => {
      projectDeferred.resolve(makeProject({ version: 'v1' }))
      await projectDeferred.promise
    })
    await screen.findByPlaceholderText('Название')
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
      },
      { timeout: 2000 },
    )
  })

  it('после 409 сбрасывает форму на свежие поля и связи и не resurrect-ит отвязанную задачу', async () => {
    const refreshedProject = makeProject({
      version: 'v2',
      description: 'Серверное описание',
    })
    const refreshedTasks = [
      makeTask({ id: 1, name: 'Собрать дерево' }),
      freeTask,
      makeTask({ id: 3, name: 'Найти железо', project_id: 42 }),
      foreignTask,
    ]
    getProjectMock.mockReset()
    getProjectMock
      .mockResolvedValueOnce(makeProject({ version: 'v1' }))
      .mockResolvedValue(refreshedProject)
    listTasksMock.mockReset()
    listTasksMock
      .mockResolvedValueOnce(makeTaskPage(allTasks))
      .mockResolvedValue(makeTaskPage(refreshedTasks))
    updateProjectMock.mockReset()
    updateProjectMock
      .mockRejectedValueOnce(new ApiError('projects: conflict', 409))
      .mockResolvedValueOnce(makeProject({ version: 'v3' }))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const nameInput = screen.getByPlaceholderText('Название')
    await user.clear(nameInput)
    await user.type(nameInput, 'Пользовательское имя')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(
      () => {
        expect(screen.getByPlaceholderText('Описание')).toHaveValue('Серверное описание')
        expect(getTaskRowAction('Найти железо', 'Отвязать')).toBeInTheDocument()
        expect(getTaskRowAction('Собрать дерево', 'Привязать')).toBeInTheDocument()
      },
      { timeout: 3000 },
    )
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Северный аванпост')
    expect(await screen.findByRole('alert')).toHaveTextContent(conflictMessage)
    expect(document.body).not.toHaveTextContent('projects:')
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42/edit')

    const freshNameInput = screen.getByPlaceholderText('Название')
    await user.clear(freshNameInput)
    await user.type(freshNameInput, 'Новое имя')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledTimes(2)
        expect(updateProjectMock).toHaveBeenLastCalledWith(
          42,
          expect.objectContaining({
            name: 'Новое имя',
            description: 'Серверное описание',
            task_ids: [3],
            expected_version: 'v2',
          }),
        )
      },
      { timeout: 2000 },
    )
    await waitFor(
      () => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
      },
      { timeout: 2000 },
    )
  })

  it('после 409 сначала ждёт перезапроса проекта, затем задач, и блокирует форму', async () => {
    const projectDeferred = createDeferred<ProjectDTO>()
    const tasksDeferred = createDeferred<TaskPageDTO>()
    const refreshedProject = makeProject({
      version: 'v2',
      description: 'Серверное описание',
    })
    const refreshedTasks = [
      makeTask({ id: 1, name: 'Собрать дерево' }),
      freeTask,
      makeTask({ id: 3, name: 'Найти железо', project_id: 42 }),
      foreignTask,
    ]
    getProjectMock.mockReset()
    getProjectMock
      .mockResolvedValueOnce(makeProject({ version: 'v1' }))
      .mockReturnValueOnce(projectDeferred.promise)
    let taskCall = 0
    listTasksMock.mockReset()
    listTasksMock.mockImplementation(async () => {
      taskCall += 1
      if (taskCall === 1) {
        return makeTaskPage(allTasks)
      }
      return tasksDeferred.promise
    })
    updateProjectMock.mockReset()
    updateProjectMock.mockRejectedValueOnce(new ApiError('projects: conflict', 409))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 2000 },
    )
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(screen.getByPlaceholderText('Название')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await act(async () => {
      projectDeferred.resolve(refreshedProject)
      await projectDeferred.promise
    })
    await waitFor(
      () => {
        expect(listTasksMock.mock.calls.length).toBeGreaterThanOrEqual(2)
      },
      { timeout: 3000 },
    )
    expect(screen.getByPlaceholderText('Название')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await act(async () => {
      tasksDeferred.resolve(makeTaskPage(refreshedTasks))
      await tasksDeferred.promise
    })
    await waitFor(
      () => {
        expect(screen.getByPlaceholderText('Описание')).toHaveValue('Серверное описание')
      },
      { timeout: 3000 },
    )
    expect(await screen.findByRole('alert')).toHaveTextContent(conflictMessage)
  })

  it('сохраняет черновик при 409 с той же версией проекта', async () => {
    const projectDeferred = createDeferred<ProjectDTO>()
    const tasksDeferred = createDeferred<TaskPageDTO>()
    let taskCall = 0
    getProjectMock.mockReset()
    getProjectMock.mockResolvedValue(makeProject({ version: 'v1' }))
    listTasksMock.mockReset()
    listTasksMock.mockImplementation(async () => {
      taskCall += 1
      if (taskCall === 1) {
        return makeTaskPage(allTasks)
      }
      return tasksDeferred.promise
    })
    updateProjectMock.mockReset()
    updateProjectMock
      .mockRejectedValueOnce(new ApiError('projects: conflict', 409))
      .mockResolvedValueOnce(makeProject({ version: 'v2' }))
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const nameInput = screen.getByPlaceholderText('Название')
    await user.clear(nameInput)
    await user.type(nameInput, 'Черновик')
    const bindButton = getTaskRowAction('Добыть камень', 'Привязать')
    if (bindButton != null) await user.click(bindButton)
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    getProjectMock.mockReturnValueOnce(projectDeferred.promise)
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 2000 },
    )
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await act(async () => {
      projectDeferred.resolve(makeProject({ version: 'v1' }))
      await projectDeferred.promise
    })
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 3000 },
    )
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await act(async () => {
      tasksDeferred.resolve(makeTaskPage(allTasks))
      await tasksDeferred.promise
    })
    await waitFor(
      () => {
        expect(screen.getByRole('alert')).toHaveTextContent(conflictMessage)
        expect(screen.getByRole('button', { name: 'Сохранить' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Черновик')
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledTimes(2)
        expect(updateProjectMock).toHaveBeenLastCalledWith(
          42,
          expect.objectContaining({
            name: 'Черновик',
            task_ids: [1, 2],
            expected_version: 'v1',
          }),
        )
      },
      { timeout: 2000 },
    )
  })

  it('не теряет черновик и выбор задач при фоновом focus/reconnect', async () => {
    const { queryClient } = renderPage()
    await screen.findByPlaceholderText('Название')
    expect(getProjectMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    const user = userEvent.setup()
    const nameInput = screen.getByPlaceholderText('Название')
    await user.clear(nameInput)
    await user.type(nameInput, 'Черновик')
    const bindButton = getTaskRowAction('Добыть камень', 'Привязать')
    if (bindButton != null) await user.click(bindButton)
    const searchInput = screen.getByLabelText('Поиск по задачам')
    await user.type(searchInput, 'кам')

    await act(async () => {
      focusManager.setFocused(false)
      focusManager.setFocused(true)
      onlineManager.setOnline(false)
      onlineManager.setOnline(true)
      await Promise.resolve()
    })
    await act(async () => {
      await Promise.resolve()
    })

    expect(getProjectMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Черновик')
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()
    expect(screen.getByLabelText('Поиск по задачам')).toHaveValue('кам')

    await act(async () => {
      await queryClient.refetchQueries({ queryKey: editProjectKey(42) })
      await queryClient.refetchQueries({ queryKey: editProjectTasksKey(42) })
    })
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Черновик')
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()
    expect(screen.getByLabelText('Поиск по задачам')).toHaveValue('кам')
  })

  it('does not show the form or save when project version is missing', async () => {
    getProjectMock.mockResolvedValue(makeProject({ version: '' }))
    renderPage()

    expect(
      await screen.findByText('Не удалось определить версию проекта. Обновите страницу.'),
    ).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
    expect(updateProjectMock).not.toHaveBeenCalled()
  })

  it('hides the stale form and disables saving when project refetch fails with cached data', async () => {
    const { queryClient } = renderPage()
    await screen.findByPlaceholderText('Название')

    getProjectMock.mockRejectedValueOnce(new Error('boom'))
    await act(async () => {
      await queryClient.refetchQueries({ queryKey: editProjectKey(42) })
    })

    expect(
      await screen.findByText(
        'Не удалось загрузить проект. Попробуйте обновить страницу.',
      ),
    ).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
  })

  it('hides the stale form and disables saving when tasks refetch fails with cached data', async () => {
    const { queryClient } = renderPage()
    await screen.findByPlaceholderText('Название')

    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    await act(async () => {
      await queryClient.refetchQueries({ queryKey: editProjectTasksKey(42) })
    })

    expect(
      await screen.findByText(
        'Не удалось загрузить задачи. Попробуйте обновить страницу.',
      ),
    ).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
  })

  it('navigates back to overview on cancel without saving', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    await user.click(screen.getByRole('button', { name: 'Отмена' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
    })
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('shows an inline error, focuses the name field and does not send requests when the name is empty', async () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const nameInput = screen.getByLabelText('Название проекта')
    await user.clear(nameInput)
    await user.type(nameInput, '   ')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    const error = screen.getByRole('alert')
    expect(error).toHaveTextContent('Название проекта не может быть пустым')
    expect(nameInput).toHaveAttribute('aria-invalid', 'true')
    expect(nameInput).toHaveAttribute('aria-describedby', error.id)
    expect(nameInput).toHaveFocus()
    expect(alertMock).not.toHaveBeenCalled()
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42/edit')
  })

  it('shows an inline error, focuses the icon field and does not send requests when the icon is empty', async () => {
    getProjectMock.mockResolvedValue(makeProject({ icon_id: '' }))
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const iconInput = screen.getByLabelText('Иконка')
    expect(iconInput).toHaveValue('')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    const error = await screen.findByRole('alert')
    expect(error).toHaveTextContent('Укажите иконку')
    expect(iconInput).toHaveAttribute('aria-invalid', 'true')
    expect(iconInput).toHaveAttribute('aria-describedby', error.id)
    expect(iconInput).toHaveFocus()
    expect(alertMock).not.toHaveBeenCalled()
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42/edit')
  })

  for (const rawId of ['abc', '042', '999999999999999999999']) {
    it(`shows invalid id state without loading anything for ${rawId}`, async () => {
      const user = userEvent.setup()
      renderPage(`/projects/${rawId}/edit`)

      expect(screen.getByText('Некорректный идентификатор проекта.')).toBeInTheDocument()
      expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
      expect(getProjectMock).not.toHaveBeenCalled()
      expect(listTasksMock).not.toHaveBeenCalled()

      await user.click(screen.getByRole('button', { name: 'Отмена' }))
      await waitFor(() => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
      })
    })
  }

  it('shows project not found error, hides the form, disables saving and cancels to the projects list', async () => {
    getProjectMock.mockRejectedValue(new Error('projects: not found'))
    const user = userEvent.setup()
    renderPage()

    expect(await screen.findByText('Проект не найден.')).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('projects:')
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Отмена' }))
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
    })
  })

  it('shows a generic project loading error without raw details', async () => {
    getProjectMock.mockRejectedValue(new Error('boom'))
    renderPage()

    expect(
      await screen.findByText(
        'Не удалось загрузить проект. Попробуйте обновить страницу.',
      ),
    ).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('boom')
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
  })

  it('shows a human-readable task loading error and disables saving', async () => {
    listTasksMock.mockRejectedValue(new Error('boom'))
    renderPage()

    expect(
      await screen.findByText(
        'Не удалось загрузить задачи. Попробуйте обновить страницу.',
      ),
    ).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('boom')
    expect(screen.queryByPlaceholderText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
  })

  it('сохраняет порядок выбора при поиске и отправляет отсортированные task_ids', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByPlaceholderText('Название')

    const bindFreeButton = getTaskRowAction('Добыть камень', 'Привязать')
    if (bindFreeButton != null) await user.click(bindFreeButton)
    const bindAnotherButton = getTaskRowAction('Найти железо', 'Привязать')
    if (bindAnotherButton != null) await user.click(bindAnotherButton)

    const searchInput = screen.getByLabelText('Поиск по задачам')
    await user.type(searchInput, 'КАМ')
    expect(getTaskRowAction('Собрать дерево', 'Отвязать')).toBeInTheDocument()
    expect(getTaskRowAction('Добыть камень', 'Отвязать')).toBeInTheDocument()
    expect(getTaskRowAction('Найти железо', 'Привязать')).not.toBeInTheDocument()
    expect(screen.queryByText('Чужая задача')).not.toBeInTheDocument()

    const unbindButton = getTaskRowAction('Собрать дерево', 'Отвязать')
    if (unbindButton != null) await user.click(unbindButton)
    await user.clear(searchInput)
    const restoreButton = getTaskRowAction('Собрать дерево', 'Привязать')
    if (restoreButton != null) await user.click(restoreButton)
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledWith(
          42,
          expect.objectContaining({ task_ids: [1, 2, 3] }),
        )
      },
      { timeout: 2000 },
    )
  })

  it('associates visible labels with every form field and task search', async () => {
    renderPage()
    await screen.findByLabelText('Название проекта')

    expect(screen.getByLabelText('Название проекта')).toHaveValue('Северный аванпост')
    expect(screen.getByLabelText('Описание')).toHaveValue('Поселение у горы')
    expect(screen.getByLabelText('Иконка')).toHaveValue('minecraft:chest')
    expect(screen.getByLabelText('Приоритет')).toHaveValue('2')
    expect(screen.getByLabelText('Поиск по задачам')).toHaveValue('')
  })

  it('shows an inline priority error and focuses the select for an invalid priority', async () => {
    getProjectMock.mockResolvedValue(makeProject({ priority: 0 }))
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Название проекта')

    const prioritySelect = screen.getByLabelText('Приоритет')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    const error = screen.getByRole('alert')
    expect(error).toHaveTextContent('Выберите приоритет')
    expect(prioritySelect).toHaveAttribute('aria-invalid', 'true')
    expect(prioritySelect).toHaveAttribute('aria-describedby', error.id)
    expect(prioritySelect).toHaveFocus()
    expect(updateProjectMock).not.toHaveBeenCalled()
  })

  it('clears the icon error and aria attributes after selecting an icon', async () => {
    getProjectMock.mockResolvedValue(makeProject({ icon_id: '' }))
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:diamond'],
      count: 1,
    })
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Название проекта')

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Укажите иконку')
    const iconInput = screen.getByLabelText('Иконка')
    await selectItem(user, iconInput, 'diamond', 'minecraft:diamond')

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(iconInput).not.toHaveAttribute('aria-invalid')
    expect(iconInput).not.toHaveAttribute('aria-describedby')
    expect(iconInput).toHaveValue('minecraft:diamond')
  })

  it('gives task action buttons unique accessible names with task context', async () => {
    renderPage()
    await screen.findByLabelText('Название проекта')

    const unbindButton = screen.getByRole('button', {
      name: 'Отвязать задачу «Собрать дерево»',
    })
    const bindFreeButton = screen.getByRole('button', {
      name: 'Привязать задачу «Добыть камень»',
    })
    const bindAnotherButton = screen.getByRole('button', {
      name: 'Привязать задачу «Найти железо»',
    })

    expect(unbindButton).toHaveTextContent('Отвязать')
    expect(bindFreeButton).toHaveTextContent('Привязать')
    expect(bindAnotherButton).toHaveTextContent('Привязать')
  })

  it('does not refetch project or tasks after saving before navigation', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Название проекта')
    expect(getProjectMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
    })
    await new Promise((resolve) => setTimeout(resolve, 50))

    expect(getProjectMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)
  })
})
