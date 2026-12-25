// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import {
  cleanup,
  configure,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  GlobalSearchResponseDTO,
  ParticipantCountDTO,
  ParticipantStatusDTO,
  ProjectDTO,
  TaskDTO,
  TaskPageDTO,
} from '../../../shared/generated/dto.ts'
import { deleteTask, depositTask, getTask, listTasks, updateTask } from '../../../shared/api/tasks.ts'
import { getStockpile } from '../../../shared/api/stockpile.ts'
import { getProject, listProjects, replaceProjectTasks } from '../../../shared/api/projects.ts'
import {
  getMyParticipation,
  getParticipantCount,
} from '../../../shared/api/participants.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import TaskOverviewPage from './TaskOverviewPage.tsx'

configure({ asyncUtilTimeout: 3000 })

vi.mock('../../../shared/api/tasks.ts', () => ({
  getTask: vi.fn(),
  listTasks: vi.fn(),
  depositTask: vi.fn(),
  updateTask: vi.fn(),
  deleteTask: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
  replaceProjectTasks: vi.fn(),
  listProjects: vi.fn(),
}))

vi.mock('../../../shared/api/participants.ts', () => ({
  getMyParticipation: vi.fn(),
  getParticipantCount: vi.fn(),
  joinTask: vi.fn(),
  leaveTask: vi.fn(),
}))

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

const getTaskMock = vi.mocked(getTask)
const listTasksMock = vi.mocked(listTasks)
const updateTaskMock = vi.mocked(updateTask)
const depositTaskMock = vi.mocked(depositTask)
const deleteTaskMock = vi.mocked(deleteTask)
const getProjectMock = vi.mocked(getProject)
const listProjectsMock = vi.mocked(listProjects)
const replaceProjectTasksMock = vi.mocked(replaceProjectTasks)
const getStockpileMock = vi.mocked(getStockpile)
const getMyParticipationMock = vi.mocked(getMyParticipation)
const getParticipantCountMock = vi.mocked(getParticipantCount)
const getItemLocalizationMock = vi.mocked(getItemLocalization)
const searchGlobalMock = vi.mocked(searchGlobal)

function makeProject(overrides: Partial<ProjectDTO> = {}): ProjectDTO {
  return {
    id: 42,
    name: 'Северный аванпост',
    description: 'Поселение у горы',
    icon_id: 'minecraft:chest',
    priority: 2,
    task_count: 2,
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
    is_checkbox: true,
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

const globalSearchResponse: GlobalSearchResponseDTO = {
  sections: [
    {
      id: 'projects',
      title: 'Проекты',
      results: [
        {
          id: '42',
          kind: 'project',
          glyph: 'minecraft:chest',
          title: 'Северный аванпост',
          description: 'Поселение у горы',
          badge: 'Средний',
        },
      ],
    },
  ],
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

let pageTask: TaskDTO

function renderPage(path = '/tasks/3') {
  const user = userEvent.setup()
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="tasks" element={<span data-testid="tasks-route">{'tasks'}</span>} />
          <Route path="tasks/:id" element={<TaskOverviewPage />} />
          <Route path="tasks/:id/edit" element={<span data-testid="edit-route">{'edit'}</span>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { ...result, queryClient, user }
}

type TestUser = ReturnType<typeof userEvent.setup>

function stubOffsetParent(element: HTMLElement) {
  Object.defineProperty(element, 'offsetParent', {
    configurable: true,
    value: document.body,
  })
}

async function selectProject(dialog: HTMLElement, user: TestUser) {
  const input = within(dialog).getByRole('combobox', { name: 'Проект' })
  await user.type(input, 'север')
  const option = await within(dialog).findByRole(
    'option',
    { name: /Северный аванпост/ },
    { timeout: 3000 },
  )
  fireEvent.click(option)
  return dialog
}

async function expectDetachMutationError(error: Error, expectedMessage: string) {
  pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
  replaceProjectTasksMock.mockRejectedValueOnce(error)
  const rendered = renderPage()
  const { user, queryClient } = rendered
  const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
  const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
  await user.click(trigger)
  const dialog = await screen.findByRole('dialog')
  const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
  await waitFor(() => expect(confirmButton).toBeEnabled())
  const projectCallsBefore = getProjectMock.mock.calls.length
  const taskCallsBefore = listTasksMock.mock.calls.length
  await user.click(confirmButton)
  await waitFor(
    () => {
      expect(within(dialog).getByRole('alert').textContent).toBe(expectedMessage)
    },
    { timeout: 3000 },
  )
  expect(screen.getByRole('dialog')).toBeInTheDocument()
  expect(dialog).not.toHaveTextContent(error.message)
  const isConflict = error instanceof ApiError && error.status === 409
  expect(invalidateSpy).not.toHaveBeenCalled()
  if (isConflict) {
    expect(getProjectMock.mock.calls.length).toBeGreaterThan(projectCallsBefore)
    expect(listTasksMock.mock.calls.length).toBeGreaterThan(taskCallsBefore)
    const projectOrder =
      getProjectMock.mock.invocationCallOrder[getProjectMock.mock.calls.length - 1]
    const taskOrder = listTasksMock.mock.invocationCallOrder[listTasksMock.mock.calls.length - 1]
    expect(projectOrder).toBeLessThan(taskOrder)
  } else {
    expect(getProjectMock.mock.calls.length).toBe(projectCallsBefore)
    expect(listTasksMock.mock.calls.length).toBe(taskCallsBefore)
  }
  await waitFor(
    () => {
      expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeEnabled()
      expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeEnabled()
    },
    { timeout: 3000 },
  )
}

beforeEach(() => {
  vi.clearAllMocks()
  pageTask = makeTask({ id: 3, name: 'Построить аванпост' })
  getTaskMock.mockImplementation(async () => pageTask)
  listTasksMock.mockImplementation(async () => makeTaskPage([pageTask]))
  getProjectMock.mockImplementation(async () => makeProject())
  listProjectsMock.mockResolvedValue({
    items: [makeProject()],
    total: 1,
    page: 1,
    page_size: 100,
    total_pages: 1,
  })
  replaceProjectTasksMock.mockResolvedValue(makeProject())
  getStockpileMock.mockResolvedValue({
    id: 1,
    name: 'Главный склад',
    dimension: 'overworld',
    icon_name: 'minecraft:chest',
    x: 0,
    y: 64,
    z: 0,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
  })
  depositTaskMock.mockImplementation(async () => pageTask)
  deleteTaskMock.mockResolvedValue(undefined)
  getMyParticipationMock.mockResolvedValue({ is_participant: false } as ParticipantStatusDTO)
  getParticipantCountMock.mockResolvedValue({ count: 0 } as ParticipantCountDTO)
  getItemLocalizationMock.mockResolvedValue({
    id: 1,
    lang: 'ru',
    item_id: 'minecraft:stick',
    item_name: 'Палка',
  })
  searchGlobalMock.mockResolvedValue(globalSearchResponse)
})

afterEach(() => {
  cleanup()
})

describe('TaskOverviewPage привязка и отвязка задачи', () => {
  it('показывает кнопку привязки без проекта и кнопку отвязки с проектом в действиях шапки', async () => {
    pageTask = makeTask({ id: 3, name: 'Без проекта' })
    const withoutProject = renderPage()
    const attachButton = await screen.findByRole('button', { name: 'Привязать к проекту' })
    expect(screen.queryByRole('button', { name: 'Отвязать от проекта' })).not.toBeInTheDocument()
    const parent = attachButton.parentElement
    expect(parent).not.toBeNull()
    if (parent == null) throw new Error('Не найден контейнер действий')
    expect(within(parent).getByRole('button', { name: 'Участвовать' })).toBeInTheDocument()
    expect(within(parent).getByRole('button', { name: 'К задачам' })).toBeInTheDocument()

    withoutProject.unmount()

    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    renderPage()
    await screen.findByRole('button', { name: 'Отвязать от проекта' })
    expect(screen.queryByRole('button', { name: 'Привязать к проекту' })).not.toBeInTheDocument()
  })

  it('не показывает кнопку до загрузки задачи', async () => {
    const deferred = createDeferred<TaskDTO>()
    getTaskMock.mockReturnValueOnce(deferred.promise)
    renderPage()

    await new Promise<void>((resolve) => {
      setTimeout(resolve, 0)
    })
    expect(screen.queryByRole('button', { name: 'Привязать к проекту' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Отвязать от проекта' })).not.toBeInTheDocument()

    deferred.resolve(pageTask)
    await deferred.promise
    await screen.findByRole('button', { name: 'Привязать к проекту' })
  })

  it('привязывает задачу к выбранному проекту со всеми страницами задач и инвалидирует кэш', async () => {
    pageTask = makeTask({ id: 3, name: 'Привязать меня' })
    const projectTaskOne = makeTask({ id: 1, name: 'Задача проекта 1', project_id: 42 })
    const projectTaskFive = makeTask({ id: 5, name: 'Задача проекта 5', project_id: 42 })
    const duplicateProjectTaskOne = makeTask({ id: 1, name: 'Дубль задачи 1', project_id: 42 })
    const foreignTask = makeTask({ id: 9, name: 'Чужая задача', project_id: 99 })
    listTasksMock.mockImplementation(async (params = {}) => {
      if ((params.page ?? 1) === 1) {
        return makeTaskPage([projectTaskOne, pageTask], {
          page: 1,
          total: 5,
          total_all: 5,
          total_mine: 5,
          total_pages: 2,
        })
      }
      return makeTaskPage([projectTaskFive, duplicateProjectTaskOne, foreignTask], {
        page: 2,
        total: 5,
        total_all: 5,
        total_mine: 5,
        total_pages: 2,
      })
    })

    const rendered = renderPage()
    const { user, queryClient } = rendered
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    expect(listTasksMock).not.toHaveBeenCalled()
    const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')

    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
        expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
      },
      { timeout: 3000 },
    )

    const confirmButton = within(dialog).getByRole('button', { name: 'Привязать' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    await user.click(confirmButton)

    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [1, 3, 5],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: taskKeys.details() })
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: projectKeys.detail(42) })
  })

  it('отвязывает задачу от проекта, исключая её из задач проекта', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    listTasksMock.mockResolvedValue(
      makeTaskPage([
        makeTask({ id: 7, name: 'Задача 7', project_id: 42 }),
        makeTask({ id: 2, name: 'Задача 2', project_id: 42 }),
        makeTask({ id: 2, name: 'Дубль задачи 2', project_id: 42 }),
        pageTask,
        makeTask({ id: 9, name: 'Чужая', project_id: 99 }),
      ]),
    )
    const { user, queryClient } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    await user.click(confirmButton)
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [2, 7],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: taskKeys.details() })
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: projectKeys.detail(42) })
  })

  it('отвязывает единственную задачу проекта с пустым списком task_ids', async () => {
    pageTask = makeTask({ id: 3, name: 'Единственная в проекте', project_id: 42 })
    listTasksMock.mockResolvedValue(makeTaskPage([pageTask]))
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    await user.click(confirmButton)
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it('закрывает диалог привязки по Отмене без запроса и сбрасывает состояние при повторном открытии', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()

    await user.click(trigger)
    const reopened = await screen.findByRole('dialog')
    const input = within(reopened).getByRole('combobox', { name: 'Проект' })
    expect(input).toHaveValue('')
    expect(within(reopened).getByRole('button', { name: 'Привязать' })).toBeDisabled()
  })

  it('закрывает диалог отвязки по Отмене без запроса', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('Escape сначала закрывает только открытый список ProjectPicker, затем диалог', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const input = within(dialog).getByRole('combobox', { name: 'Проект' })
    await user.type(input, 'север')
    await within(dialog).findByRole('listbox', {}, { timeout: 3000 })

    await user.keyboard('{Escape}')
    expect(within(dialog).queryByRole('listbox')).not.toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('закрывает диалог по клику на оверлей, но не по клику внутри диалога', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await user.click(dialog)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    const backdrop = dialog.parentElement
    expect(backdrop).not.toBeNull()
    if (backdrop == null) throw new Error('Не найден оверлей диалога')
    fireEvent.click(backdrop)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('блокирует подтверждение, отмену, ProjectPicker, Escape и оверлей во время мутации', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    const confirmButton = within(dialog).getByRole('button', { name: 'Привязать' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })

    const deferred = createDeferred<ProjectDTO>()
    replaceProjectTasksMock.mockReturnValueOnce(deferred.promise)
    await user.click(confirmButton)

    await waitFor(
      () => {
        expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeDisabled()
        expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeDisabled()
        expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toBeDisabled()
        expect(dialog).toHaveAttribute('aria-busy', 'true')
        expect(within(dialog).getByRole('status').textContent).toBe('Привязка…')
      },
      { timeout: 3000 },
    )
    expect(dialog).toHaveFocus()
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)

    await user.click(confirmButton)
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)

    fireEvent.keyDown(window, { key: 'Escape' })
    const backdrop = dialog.parentElement
    expect(backdrop).not.toBeNull()
    if (backdrop == null) throw new Error('Не найден оверлей диалога')
    expect(fireEvent.mouseDown(backdrop)).toBe(false)
    expect(dialog).toHaveFocus()

    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur()
    }
    expect(fireEvent.keyDown(document.body, { key: 'Tab' })).toBe(false)
    expect(dialog).toHaveFocus()

    fireEvent.click(backdrop)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    deferred.resolve(makeProject())
    await deferred.promise
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)
  })

  it('показывает статус отвязки и блокирует закрытие во время мутации', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const deferred = createDeferred<ProjectDTO>()
    replaceProjectTasksMock.mockReturnValueOnce(deferred.promise)
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    await user.click(confirmButton)

    await waitFor(
      () => {
        expect(dialog).toHaveAttribute('aria-busy', 'true')
        expect(within(dialog).getByRole('status').textContent).toBe('Отвязка…')
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()
        expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeDisabled()
      },
      { timeout: 3000 },
    )
    fireEvent.keyDown(window, { key: 'Escape' })
    const backdrop = dialog.parentElement
    expect(backdrop).not.toBeNull()
    if (backdrop == null) throw new Error('Не найден оверлей диалога')
    fireEvent.click(backdrop)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    deferred.resolve(makeProject())
    await deferred.promise
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
  })

  it('показывает ошибку загрузки задач, блокирует подтверждение и повторяет запрос', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')

    const input = within(dialog).getByRole('combobox', { name: 'Проект' })
    await user.type(input, 'север')
    const option = await within(dialog).findByRole('option', {}, { timeout: 3000 })
    fireEvent.click(option)
    await within(dialog).findByText('Не удалось загрузить задачи. Попробуйте ещё раз.')
    expect(within(dialog).getByRole('alert').textContent).toBe(
      'Не удалось загрузить задачи. Попробуйте ещё раз.',
    )
    expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeDisabled()

    listTasksMock.mockResolvedValue(
      makeTaskPage([makeTask({ id: 1, name: 'Задача проекта', project_id: 42 }), pageTask]),
    )
    await user.click(within(dialog).getByRole('button', { name: 'Повторить' }))
    await waitFor(
      () => {
        expect(dialog).not.toHaveTextContent('Не удалось загрузить задачи')
        expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Привязать' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [1, 3],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it.each([
    [
      'projects: invalid input: projects: task belongs to another project: 5',
      'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.',
    ],
    [
      'projects: invalid input: projects: task not found: 3',
      'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.',
    ],
    ['projects: not found', 'Проект не найден. Возможно, он был удалён.'],
    ['boom', 'Не удалось изменить привязку задачи к проекту. Попробуйте ещё раз.'],
  ])(
    'показывает человекочитаемую ошибку мутации для "%s" и оставляет диалог открытым',
    async (rawError, expectedMessage) => {
      await expectDetachMutationError(new Error(rawError), expectedMessage)
    },
  )

  it.each([
    [
      new ApiError('projects: invalid input: projects: task not found: 3', 400),
      'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.',
    ],
    [
      new ApiError('projects: not found', 404),
      'Проект не найден. Возможно, он был удалён.',
    ],
    [
      new ApiError('internal failure', 500),
      'Не удалось изменить привязку задачи к проекту. Попробуйте ещё раз.',
    ],
    [
      new ApiError('projects: conflict', 409),
      'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.',
    ],
  ])(
    'классифицирует ApiError по HTTP-статусу "%s" и оставляет диалог открытым',
    async (error, expectedMessage) => {
      await expectDetachMutationError(error, expectedMessage)
    },
  )

  it('показывает конфликт при привязке, обновляет кэш и оставляет диалог открытым', async () => {
    const { user, queryClient } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    const confirmButton = within(dialog).getByRole('button', { name: 'Привязать' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    const projectCallsBefore = getProjectMock.mock.calls.length
    const taskCallsBefore = listTasksMock.mock.calls.length
    replaceProjectTasksMock.mockRejectedValueOnce(new ApiError('projects: conflict', 409))
    await user.click(confirmButton)

    const expectedMessage =
      'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.'
    await waitFor(
      () => {
        expect(within(dialog).getByRole('alert').textContent).toBe(expectedMessage)
      },
      { timeout: 3000 },
    )
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(dialog).not.toHaveTextContent('projects:')
    expect(invalidateSpy).not.toHaveBeenCalled()
    expect(getProjectMock.mock.calls.length).toBeGreaterThan(projectCallsBefore)
    expect(listTasksMock.mock.calls.length).toBeGreaterThan(taskCallsBefore)
    const projectOrder =
      getProjectMock.mock.invocationCallOrder[getProjectMock.mock.calls.length - 1]
    const taskOrder = listTasksMock.mock.invocationCallOrder[listTasksMock.mock.calls.length - 1]
    expect(projectOrder).toBeLessThan(taskOrder)
  })

  it('не запрашивает задачи до получения проекта с версией в диалоге привязки', async () => {
    const projectDeferred = createDeferred<ProjectDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const input = within(dialog).getByRole('combobox', { name: 'Проект' })
    await user.type(input, 'север')
    const option = await within(dialog).findByRole('option', {}, { timeout: 3000 })
    fireEvent.click(option)
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeDisabled()

    projectDeferred.resolve(makeProject())
    await projectDeferred.promise
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
        expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Привязать' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [3],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it('не запрашивает задачи до получения проекта с версией в диалоге отвязки', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const projectDeferred = createDeferred<ProjectDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()

    projectDeferred.resolve(makeProject())
    await projectDeferred.promise
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
  })

  it('после 409 в диалоге отвязки сначала ждёт проект, затем задачи, и отправляет свежие данные', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const otherTask = makeTask({ id: 5, name: 'Другая задача', project_id: 42 })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    const projectDeferred = createDeferred<ProjectDTO>()
    const tasksDeferred = createDeferred<TaskPageDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    listTasksMock.mockReset()
    listTasksMock.mockImplementation(async () => tasksDeferred.promise)
    replaceProjectTasksMock.mockRejectedValueOnce(new ApiError('projects: conflict', 409))

    await user.click(confirmButton)
    await waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalled()
      },
      { timeout: 3000 },
    )
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()

    projectDeferred.resolve(makeProject({ version: 'v2' }))
    await projectDeferred.promise
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
      },
      { timeout: 3000 },
    )
    expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()

    tasksDeferred.resolve(makeTaskPage([pageTask, otherTask]))
    await tasksDeferred.promise
    const expectedMessage =
      'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.'
    await waitFor(
      () => {
        expect(within(dialog).getByRole('alert').textContent).toBe(expectedMessage)
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Подтвердить' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenLastCalledWith(42, {
          task_ids: [5],
          expected_version: 'v2',
        })
      },
      { timeout: 3000 },
    )
  })

  it('обеспечивает доступность диалога, начальный фокус, focus trap и возврат фокуса', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    expect(dialog).toHaveAttribute('role', 'dialog')
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    const labelledBy = dialog.getAttribute('aria-labelledby')
    expect(labelledBy).not.toBeNull()
    const heading = labelledBy == null ? null : document.getElementById(labelledBy)
    expect(heading).not.toBeNull()
    expect(heading?.textContent).toBe('Привязать к проекту')
    expect(heading).toBe(within(dialog).getByRole('heading', { name: 'Привязать к проекту' }))
    expect(dialog).toHaveAccessibleName('Привязать к проекту')

    const input = within(dialog).getByRole('combobox', { name: 'Проект' })
    await waitFor(() => expect(input).toHaveFocus(), { timeout: 3000 })

    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    stubOffsetParent(input)
    stubOffsetParent(cancelButton)
    cancelButton.focus()
    expect(fireEvent.keyDown(cancelButton, { key: 'Tab' })).toBe(false)
    expect(input).toHaveFocus()
    input.focus()
    expect(fireEvent.keyDown(input, { key: 'Tab', shiftKey: true })).toBe(false)
    expect(cancelButton).toHaveFocus()

    await user.click(cancelButton)
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
        expect(trigger).toHaveFocus()
      },
      { timeout: 3000 },
    )
  })

  it('фокусирует кнопку Отмена при открытии диалога отвязки', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    await waitFor(
      () => {
        expect(cancelButton).toHaveFocus()
      },
      { timeout: 3000 },
    )
  })

  it('удерживает фокус в диалоге при Tab, если активный элемент вне диалога', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const input = within(dialog).getByRole('combobox', { name: 'Проект' })
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    stubOffsetParent(input)
    stubOffsetParent(cancelButton)

    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur()
    }
    expect(fireEvent.keyDown(document.body, { key: 'Tab' })).toBe(false)
    expect(input).toHaveFocus()

    trigger.focus()
    expect(fireEvent.keyDown(trigger, { key: 'Tab' })).toBe(false)
    expect(input).toHaveFocus()

    trigger.focus()
    expect(fireEvent.keyDown(trigger, { key: 'Tab', shiftKey: true })).toBe(false)
    expect(cancelButton).toHaveFocus()
  })

  it('показывает ошибку загрузки задач в диалоге отвязки и повторяет запрос', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await within(dialog).findByText('Не удалось загрузить задачи. Попробуйте ещё раз.')
    expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()

    listTasksMock.mockResolvedValue(
      makeTaskPage([
        pageTask,
        makeTask({ id: 5, name: 'Другая задача', project_id: 42 }),
      ]),
    )
    await user.click(within(dialog).getByRole('button', { name: 'Повторить' }))
    await waitFor(
      () => {
        expect(dialog).not.toHaveTextContent('Не удалось загрузить задачи')
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Подтвердить' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [5],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it('блокирует подтверждение, пока все задачи ещё загружаются (page 2)', async () => {
    const deferredPage = createDeferred<TaskPageDTO>()
    const pageOneTask = makeTask({ id: 1, name: 'Задача 1', project_id: 42 })
    listTasksMock.mockImplementation(async (params = {}) => {
      if ((params.page ?? 1) === 1) {
        return makeTaskPage([pageOneTask, pageTask], {
          page: 1,
          total: 3,
          total_all: 3,
          total_mine: 3,
          total_pages: 2,
        })
      }
      return deferredPage.promise
    })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    await waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
      },
      { timeout: 3000 },
    )
    expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeDisabled()

    deferredPage.resolve(
      makeTaskPage(
        [makeTask({ id: 5, name: 'Задача 5', project_id: 42 })],
        {
          page: 2,
          total: 3,
          total_all: 3,
          total_mine: 3,
          total_pages: 2,
        },
      ),
    )
    await deferredPage.promise
    await waitFor(
      () => {
        expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Привязать' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [1, 3, 5],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it('переключает кнопку на «Отвязать от проекта» после привязки и обновления задачи', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    const confirmButton = within(dialog).getByRole('button', { name: 'Привязать' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    pageTask = makeTask({ id: 3, name: pageTask.name, project_id: 42 })
    await user.click(confirmButton)
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
        expect(trigger.textContent?.trim()).toBe('Отвязать от проекта')
        expect(
          screen.queryByRole('button', { name: 'Привязать к проекту' }),
        ).not.toBeInTheDocument()
        expect(trigger).toHaveFocus()
      },
      { timeout: 3000 },
    )
  })

  it('переключает кнопку на «Привязать к проекту» после отвязки и обновления задачи', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const confirmButton = within(dialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: undefined })
    await user.click(confirmButton)
    await waitFor(
      () => {
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
        expect(trigger.textContent?.trim()).toBe('Привязать к проекту')
        expect(
          screen.queryByRole('button', { name: 'Отвязать от проекта' }),
        ).not.toBeInTheDocument()
        expect(trigger).toHaveFocus()
      },
      { timeout: 3000 },
    )
  })

  it('показывает статус загрузки при фоновом обновлении кэшированных задач и блокирует подтверждение', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    listTasksMock.mockResolvedValue(
      makeTaskPage([
        pageTask,
        makeTask({ id: 5, name: 'Задача 5', project_id: 42 }),
      ]),
    )
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Отвязать от проекта' })
    await user.click(trigger)
    const firstDialog = await screen.findByRole('dialog')
    const firstConfirm = within(firstDialog).getByRole('button', { name: 'Подтвердить' })
    await waitFor(() => expect(firstConfirm).toBeEnabled(), { timeout: 3000 })
    await user.click(within(firstDialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    const deferred = createDeferred<TaskPageDTO>()
    listTasksMock.mockReturnValueOnce(deferred.promise)
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await waitFor(
      () => {
        expect(within(dialog).getByRole('status').textContent).toBe('Загрузка задач…')
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeDisabled()
      },
      { timeout: 3000 },
    )

    deferred.resolve(
      makeTaskPage([
        pageTask,
        makeTask({ id: 5, name: 'Задача 5', project_id: 42 }),
        makeTask({ id: 6, name: 'Задача 6', project_id: 42 }),
      ]),
    )
    await deferred.promise
    await waitFor(
      () => {
        expect(within(dialog).queryByRole('status')).not.toBeInTheDocument()
        expect(within(dialog).getByRole('button', { name: 'Подтвердить' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Подтвердить' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [5, 6],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
  })

  it('показывает ошибку мутации в диалоге привязки, сохраняет выбранный проект и позволяет повторить', async () => {
    listTasksMock.mockResolvedValue(
      makeTaskPage([
        makeTask({ id: 1, name: 'Задача проекта', project_id: 42 }),
        pageTask,
      ]),
    )
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Привязать к проекту' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    await selectProject(dialog, user)
    const confirmButton = within(dialog).getByRole('button', { name: 'Привязать' })
    await waitFor(() => expect(confirmButton).toBeEnabled(), { timeout: 3000 })
    replaceProjectTasksMock.mockRejectedValueOnce(
      new Error('projects: invalid input: projects: task not found: 3'),
    )
    await user.click(confirmButton)
    const expectedMessage =
      'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.'
    await waitFor(
      () => {
        expect(within(dialog).getByRole('alert').textContent).toBe(expectedMessage)
      },
      { timeout: 3000 },
    )
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(dialog).not.toHaveTextContent('projects:')
    expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toHaveValue(
      'Северный аванпост',
    )
    await waitFor(
      () => {
        expect(within(dialog).getByRole('button', { name: 'Привязать' })).toBeEnabled()
        expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeEnabled()
        expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toBeEnabled()
      },
      { timeout: 3000 },
    )
    await user.click(within(dialog).getByRole('button', { name: 'Привязать' }))
    await waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenLastCalledWith(42, {
          task_ids: [1, 3],
          expected_version: 'v1',
        })
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      },
      { timeout: 3000 },
    )
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(2)
  })
})

describe('TaskOverviewPage завершение и редактирование', () => {
  it('переходит на страницу редактирования по кнопке Редактировать', async () => {
    const { user } = renderPage()
    await user.click(await screen.findByRole('button', { name: 'Редактировать' }))
    expect(await screen.findByTestId('edit-route')).toBeInTheDocument()
  })

  it('переключает done у checkbox-задачи', async () => {
    pageTask = makeTask({ id: 3, name: 'Чекбокс', done: false })
    updateTaskMock.mockImplementationOnce(async (_id, input) => {
      pageTask = makeTask({ id: 3, name: 'Чекбокс', done: input.done === true })
      return pageTask
    })
    const { user } = renderPage()
    await user.click(await screen.findByRole('button', { name: 'Завершить' }))
    await waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, { done: true })
    })
    expect(
      await screen.findByRole('button', { name: 'Снять выполнение' }),
    ).toBeInTheDocument()
  })

  it('переключает done у ресурсной задачи', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Ресурсная',
      is_checkbox: false,
      done: true,
      item_id: 'minecraft:stick',
      item_count: 10,
      target_item_count: 10,
    })
    updateTaskMock.mockImplementationOnce(async (_id, input) => {
      pageTask = makeTask({
        id: 3,
        name: 'Ресурсная',
        is_checkbox: false,
        done: input.done === true,
        item_id: 'minecraft:stick',
        item_count: 10,
        target_item_count: 10,
      })
      return pageTask
    })
    const { user } = renderPage()
    await user.click(await screen.findByRole('button', { name: 'Снять выполнение' }))
    await waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, { done: false })
    })
    expect(await screen.findByRole('button', { name: 'Завершить' })).toBeInTheDocument()
  })

  it('блокирует переключатель на время мутации и показывает ошибку', async () => {
    const deferred = createDeferred<TaskDTO>()
    updateTaskMock.mockReturnValueOnce(deferred.promise)
    const { user } = renderPage()
    const finishButton = await screen.findByRole('button', { name: 'Завершить' })
    await user.click(finishButton)
    await waitFor(() => {
      expect(finishButton).toBeDisabled()
    })
    deferred.reject(new Error('boom'))
    await deferred.promise.catch(() => {})
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Не удалось сохранить задачу. Попробуйте ещё раз.',
      )
    })
  })
})

describe('TaskOverviewPage inline-внесение, удаление и строгий id', () => {
  it('валидирует количество inline-внесения, скрывает некорректный caption и отправляет валидное', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Собрать ресурс',
      is_checkbox: false,
      item_id: 'minecraft:stick',
      item_count: 5,
      target_item_count: 64,
      stockpile_id: 1,
    })
    const { user } = renderPage()
    const input = await screen.findByLabelText('Количество')
    const submit = screen.getByRole('button', { name: 'Внести' })

    fireEvent.change(input, { target: { value: '-5' } })
    expect(submit).toBeDisabled()
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(screen.queryByText(/-5 предметов/)).not.toBeInTheDocument()
    expect(screen.queryByText(/-1 стак/)).not.toBeInTheDocument()
    expect(screen.getByText('Количество должно быть целым числом от 1 до 1 000 000 000.')).toBeInTheDocument()
    expect(depositTaskMock).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: '+64' }))
    expect(input).toHaveValue(64)
    expect(submit).toBeEnabled()
    expect(screen.getByText('64 предмета = 1 стак')).toBeInTheDocument()

    fireEvent.change(input, { target: { value: '1.9' } })
    expect(submit).toBeDisabled()
    expect(screen.queryByText(/1\.9/)).not.toBeInTheDocument()
    fireEvent.submit(input.closest('form') as HTMLFormElement)
    expect(depositTaskMock).not.toHaveBeenCalled()

    fireEvent.change(input, { target: { value: '2' } })
    await user.click(submit)
    await waitFor(() => {
      expect(depositTaskMock).toHaveBeenCalledWith(3, { count: 2 })
    })
  })

  it('показывает в шапке 5 действий после загрузки задачи', async () => {
    renderPage()
    expect(await screen.findByRole('button', { name: 'Редактировать' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Привязать к проекту' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Участвовать' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Удалить' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'К задачам' })).toBeInTheDocument()
  })

  it('удаляет задачу после подтверждения, сбрасывает страницу и переходит к списку', async () => {
    useTasksViewStore.setState({ tab: 'all', page: 3 })
    const { user, queryClient } = renderPage()
    await screen.findByRole('button', { name: 'Удалить' })
    const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog', { name: 'Удалить задачу?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteTaskMock).toHaveBeenCalledWith(3)
      expect(screen.getByTestId('tasks-route')).toBeInTheDocument()
    })
    expect(useTasksViewStore.getState().page).toBe(1)
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: taskKeys.lists() })
  })

  it('закрывает диалог удаления без запроса и возвращает фокус', async () => {
    const { user } = renderPage()
    const trigger = await screen.findByRole('button', { name: 'Удалить' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const cancel = within(dialog).getByRole('button', { name: 'Отмена' })
    await waitFor(() => expect(cancel).toHaveFocus())
    await user.click(cancel)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    await waitFor(() => expect(trigger).toHaveFocus())
    expect(deleteTaskMock).not.toHaveBeenCalled()
  })

  it('показывает friendly-ошибку удаления и оставляет диалог открытым', async () => {
    deleteTaskMock.mockRejectedValueOnce(new ApiError('conflict', 409))
    const { user } = renderPage()
    await user.click(await screen.findByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(within(dialog).getByRole('alert')).toHaveTextContent(
        'Не удалось удалить задачу из-за конфликта. Попробуйте ещё раз.',
      )
    })
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(deleteTaskMock).toHaveBeenCalledWith(3)
  })

  it.each(['1.5', 'abc', '0'])('не запрашивает задачу для невалидного id %s', async (rawId) => {
    renderPage(`/tasks/${rawId}`)
    expect(
      await screen.findByText('Некорректный идентификатор задачи.'),
    ).toBeInTheDocument()
    expect(getTaskMock).not.toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: 'Редактировать' })).not.toBeInTheDocument()
  })

  it('показывает понятную ошибку для несуществующей задачи', async () => {
    getTaskMock.mockRejectedValueOnce(new ApiError('Задача не найдена', 404))
    renderPage('/tasks/999')
    expect(
      await screen.findByText('Задача не найдена. Возможно, она была удалена.'),
    ).toBeInTheDocument()
  })
})
