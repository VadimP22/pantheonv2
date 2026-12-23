// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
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
import { getTask, listTasks, updateTask } from '../../../shared/api/tasks.ts'
import { getProject, replaceProjectTasks } from '../../../shared/api/projects.ts'
import {
  getMyParticipation,
  getParticipantCount,
} from '../../../shared/api/participants.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { ApiError } from '../../../shared/api/http.ts'
import TaskOverviewPage from './TaskOverviewPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/tasks.ts', () => ({
  getTask: vi.fn(),
  listTasks: vi.fn(),
  depositTask: vi.fn(),
  updateTask: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
  replaceProjectTasks: vi.fn(),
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
const getProjectMock = vi.mocked(getProject)
const replaceProjectTasksMock = vi.mocked(replaceProjectTasks)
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
            <Route path="tasks/:id" element={<TaskOverviewPage />} />
            <Route path="tasks/:id/edit" element={<span data-testid="edit-route">{'edit'}</span>} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  mountedRoot = root
  mountedContainer = container
  return { container, root, queryClient }
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function waitForButton(container: HTMLElement, text: string) {
  let button: HTMLButtonElement | undefined
  await vi.waitFor(
    () => {
      button = getButtonByText(container, text)
      expect(button).toBeDefined()
    },
    { timeout: 3000 },
  )
  return button as HTMLButtonElement
}

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 3000 },
  )
}

async function waitForDialog(container: HTMLElement) {
  let dialog: HTMLElement | null = null
  await vi.waitFor(
    () => {
      dialog = container.querySelector<HTMLElement>('[role="dialog"]')
      expect(dialog).not.toBeNull()
    },
    { timeout: 3000 },
  )
  return dialog as unknown as HTMLElement
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function pressKey(target: EventTarget, key: string, init: KeyboardEventInit = {}) {
  const event = new KeyboardEvent('keydown', {
    key,
    bubbles: true,
    cancelable: true,
    ...init,
  })
  act(() => {
    target.dispatchEvent(event)
  })
  return event
}

function getProjectPickerInput(container: ParentNode) {
  return container.querySelector<HTMLInputElement>('input[placeholder="Выберите проект…"]')
}

async function selectProject(container: HTMLElement) {
  const dialog = await waitForDialog(container)
  const input = getProjectPickerInput(dialog)
  expect(input).not.toBeNull()
  act(() => {
    if (input != null) setInputValue(input, 'север')
  })
  let option: HTMLElement | null = null
  await vi.waitFor(
    () => {
      option =
        Array.from(dialog.querySelectorAll<HTMLElement>('[role="option"]')).find((item) =>
          item.textContent?.includes('Северный аванпост'),
        ) ?? null
      expect(option).not.toBeNull()
    },
    { timeout: 3000 },
  )
  act(() => {
    option?.click()
  })
  return dialog
}

async function waitForEnabled(button: HTMLButtonElement | undefined) {
  await vi.waitFor(
    () => {
      expect(button).toBeDefined()
      expect(button?.disabled).toBe(false)
    },
    { timeout: 3000 },
  )
}

async function expectDetachMutationError(error: Error, expectedMessage: string) {
  pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
  replaceProjectTasksMock.mockRejectedValueOnce(error)
  const rendered = renderPage()
  const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
  const invalidateSpy = vi.spyOn(rendered.queryClient, 'invalidateQueries')
  act(() => {
    trigger.click()
  })
  const dialog = await waitForDialog(rendered.container)
  const confirmButton = getButtonByText(dialog, 'Подтвердить')
  await waitForEnabled(confirmButton)
  const projectCallsBefore = getProjectMock.mock.calls.length
  const taskCallsBefore = listTasksMock.mock.calls.length
  act(() => {
    confirmButton?.click()
  })

  await vi.waitFor(
    () => {
      expect(dialog.querySelector('[role="alert"]')?.textContent).toBe(expectedMessage)
    },
    { timeout: 3000 },
  )
  expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()
  expect(dialog.textContent).not.toContain(error.message)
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
  await vi.waitFor(
    () => {
      expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(false)
      expect(getButtonByText(dialog, 'Отмена')?.disabled).toBe(false)
    },
    { timeout: 3000 },
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  vi.clearAllMocks()
  pageTask = makeTask({ id: 3, name: 'Построить аванпост' })
  getTaskMock.mockImplementation(async () => pageTask)
  listTasksMock.mockImplementation(async () => makeTaskPage([pageTask]))
  getProjectMock.mockImplementation(async () => makeProject())
  replaceProjectTasksMock.mockResolvedValue(makeProject())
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
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
})

describe('TaskOverviewPage привязка и отвязка задачи', () => {
  it('показывает кнопку привязки без проекта и кнопку отвязки с проектом в действиях шапки', async () => {
    pageTask = makeTask({ id: 3, name: 'Без проекта' })
    const withoutProject = renderPage()
    const attachButton = await waitForButton(withoutProject.container, 'Привязать к проекту')
    expect(getButtonByText(withoutProject.container, 'Отвязать от проекта')).toBeUndefined()
    expect(attachButton.parentElement?.textContent).toContain('Участвовать')
    expect(attachButton.parentElement?.textContent).toContain('К задачам')

    act(() => {
      withoutProject.root.unmount()
    })
    withoutProject.container.remove()
    mountedRoot = undefined
    mountedContainer = undefined

    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const withProject = renderPage()
    await waitForButton(withProject.container, 'Отвязать от проекта')
    expect(getButtonByText(withProject.container, 'Привязать к проекту')).toBeUndefined()
  })

  it('не показывает кнопку до загрузки задачи', async () => {
    const deferred = createDeferred<TaskDTO>()
    getTaskMock.mockReturnValueOnce(deferred.promise)
    const rendered = renderPage()

    await act(async () => {
      await Promise.resolve()
    })
    expect(getButtonByText(rendered.container, 'Привязать к проекту')).toBeUndefined()
    expect(getButtonByText(rendered.container, 'Отвязать от проекта')).toBeUndefined()

    await act(async () => {
      deferred.resolve(pageTask)
      await deferred.promise
    })
    await waitForButton(rendered.container, 'Привязать к проекту')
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
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    expect(listTasksMock).not.toHaveBeenCalled()
    const invalidateSpy = vi.spyOn(rendered.queryClient, 'invalidateQueries')

    act(() => {
      trigger.click()
    })
    const dialog = await selectProject(rendered.container)
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
        expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
      },
      { timeout: 3000 },
    )

    const confirmButton = getButtonByText(dialog, 'Привязать')
    await waitForEnabled(confirmButton)
    act(() => {
      confirmButton?.click()
    })

    await vi.waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [1, 3, 5],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    const invalidateSpy = vi.spyOn(rendered.queryClient, 'invalidateQueries')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Подтвердить')
    await waitForEnabled(confirmButton)
    act(() => {
      confirmButton?.click()
    })
    await vi.waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, {
          task_ids: [2, 7],
          expected_version: 'v1',
        })
      },
      { timeout: 3000 },
    )
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    })
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: taskKeys.details() })
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: projectKeys.detail(42) })
  })

  it('отвязывает единственную задачу проекта с пустым списком task_ids', async () => {
    pageTask = makeTask({ id: 3, name: 'Единственная в проекте', project_id: 42 })
    listTasksMock.mockResolvedValue(makeTaskPage([pageTask]))
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Подтвердить')
    await waitForEnabled(confirmButton)
    act(() => {
      confirmButton?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await selectProject(rendered.container)
    act(() => {
      getButtonByText(dialog, 'Отмена')?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()

    act(() => {
      trigger.click()
    })
    const reopened = await waitForDialog(rendered.container)
    expect(getProjectPickerInput(reopened)?.value).toBe('')
    expect(getButtonByText(reopened, 'Привязать')?.disabled).toBe(true)
  })

  it('закрывает диалог отвязки по Отмене без запроса', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    act(() => {
      getButtonByText(dialog, 'Отмена')?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('Escape сначала закрывает только открытый список ProjectPicker, затем диалог', async () => {
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const input = getProjectPickerInput(dialog)
    expect(input).not.toBeNull()
    act(() => {
      if (input != null) setInputValue(input, 'север')
    })
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="listbox"]')).not.toBeNull()
      },
      { timeout: 3000 },
    )

    if (input != null) pressKey(input, 'Escape')
    expect(dialog.querySelector('[role="listbox"]')).toBeNull()
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    if (input != null) pressKey(input, 'Escape')
    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('закрывает диалог по клику на оверлей, но не по клику внутри диалога', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    act(() => {
      dialog.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    const backdrop = dialog.parentElement
    expect(backdrop).not.toBeNull()
    act(() => {
      backdrop?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('блокирует подтверждение, отмену, ProjectPicker, Escape и оверлей во время мутации', async () => {
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    await selectProject(rendered.container)
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Привязать')
    await waitForEnabled(confirmButton)

    const deferred = createDeferred<ProjectDTO>()
    replaceProjectTasksMock.mockReturnValueOnce(deferred.promise)
    act(() => {
      confirmButton?.click()
    })

    await vi.waitFor(
      () => {
        expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(true)
        expect(getButtonByText(dialog, 'Отмена')?.disabled).toBe(true)
        expect(getProjectPickerInput(dialog)?.disabled).toBe(true)
        expect(dialog.getAttribute('aria-busy')).toBe('true')
        expect(dialog.querySelector('[role="status"]')?.textContent).toBe('Привязка…')
      },
      { timeout: 3000 },
    )
    expect(document.activeElement).toBe(dialog)
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)

    act(() => {
      getButtonByText(dialog, 'Привязать')?.click()
    })
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)

    pressKey(window, 'Escape')
    const backdrop = dialog.parentElement
    const mouseDownEvent = new MouseEvent('mousedown', {
      bubbles: true,
      cancelable: true,
    })
    act(() => {
      backdrop?.dispatchEvent(mouseDownEvent)
    })
    expect(mouseDownEvent.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(dialog)

    act(() => {
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur()
      }
    })
    const tabEvent = new KeyboardEvent('keydown', {
      key: 'Tab',
      bubbles: true,
      cancelable: true,
    })
    act(() => {
      document.body.dispatchEvent(tabEvent)
    })
    expect(tabEvent.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(dialog)

    act(() => {
      backdrop?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    await act(async () => {
      deferred.resolve(makeProject())
      await deferred.promise
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
      },
      { timeout: 3000 },
    )
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)
  })

  it('показывает статус отвязки и блокирует закрытие во время мутации', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const deferred = createDeferred<ProjectDTO>()
    replaceProjectTasksMock.mockReturnValueOnce(deferred.promise)
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Подтвердить')
    await waitForEnabled(confirmButton)
    act(() => {
      confirmButton?.click()
    })

    await vi.waitFor(
      () => {
        expect(dialog.getAttribute('aria-busy')).toBe('true')
        expect(dialog.querySelector('[role="status"]')?.textContent).toBe('Отвязка…')
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)
        expect(getButtonByText(dialog, 'Отмена')?.disabled).toBe(true)
      },
      { timeout: 3000 },
    )
    pressKey(window, 'Escape')
    const backdrop = dialog.parentElement
    act(() => {
      backdrop?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()

    await act(async () => {
      deferred.resolve(makeProject())
      await deferred.promise
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
      },
      { timeout: 3000 },
    )
  })

  it('показывает ошибку загрузки задач, блокирует подтверждение и повторяет запрос', async () => {
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)

    const input = getProjectPickerInput(dialog)
    act(() => {
      if (input != null) setInputValue(input, 'север')
    })
    let option: HTMLElement | null = null
    await vi.waitFor(
      () => {
        option = dialog.querySelector<HTMLElement>('[role="option"]')
        expect(option).not.toBeNull()
      },
      { timeout: 3000 },
    )
    act(() => {
      option?.click()
    })
    await waitForText(dialog, 'Не удалось загрузить задачи. Попробуйте ещё раз.')
    expect(dialog.querySelector('[role="alert"]')?.textContent).toBe(
      'Не удалось загрузить задачи. Попробуйте ещё раз.',
    )
    expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(true)

    listTasksMock.mockResolvedValue(
      makeTaskPage([makeTask({ id: 1, name: 'Задача проекта', project_id: 42 }), pageTask]),
    )
    act(() => {
      getButtonByText(dialog, 'Повторить')?.click()
    })
    await vi.waitFor(
      () => {
        expect(dialog.textContent).not.toContain('Не удалось загрузить задачи')
        expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Привязать')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    const invalidateSpy = vi.spyOn(rendered.queryClient, 'invalidateQueries')
    act(() => {
      trigger.click()
    })
    const dialog = await selectProject(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Привязать')
    await waitForEnabled(confirmButton)
    const projectCallsBefore = getProjectMock.mock.calls.length
    const taskCallsBefore = listTasksMock.mock.calls.length
    replaceProjectTasksMock.mockRejectedValueOnce(new ApiError('projects: conflict', 409))
    act(() => {
      confirmButton?.click()
    })

    const expectedMessage =
      'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.'
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="alert"]')?.textContent).toBe(expectedMessage)
      },
      { timeout: 3000 },
    )
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()
    expect(dialog.textContent).not.toContain('projects:')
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const input = getProjectPickerInput(dialog)
    act(() => {
      if (input != null) setInputValue(input, 'север')
    })
    let option: HTMLElement | null = null
    await vi.waitFor(
      () => {
        option = dialog.querySelector<HTMLElement>('[role="option"]')
        expect(option).not.toBeNull()
      },
      { timeout: 3000 },
    )
    act(() => {
      option?.click()
    })
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(true)

    await act(async () => {
      projectDeferred.resolve(makeProject())
      await projectDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
        expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Привязать')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)

    await act(async () => {
      projectDeferred.resolve(makeProject())
      await projectDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
  })

  it('после 409 в диалоге отвязки сначала ждёт проект, затем задачи, и отправляет свежие данные', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const otherTask = makeTask({ id: 5, name: 'Другая задача', project_id: 42 })
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Подтвердить')
    await waitForEnabled(confirmButton)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    const projectDeferred = createDeferred<ProjectDTO>()
    const tasksDeferred = createDeferred<TaskPageDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    listTasksMock.mockReset()
    listTasksMock.mockImplementation(async () => tasksDeferred.promise)
    replaceProjectTasksMock.mockRejectedValueOnce(new ApiError('projects: conflict', 409))

    act(() => {
      confirmButton?.click()
    })
    await vi.waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalled()
      },
      { timeout: 3000 },
    )
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)

    await act(async () => {
      projectDeferred.resolve(makeProject({ version: 'v2' }))
      await projectDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalled()
      },
      { timeout: 3000 },
    )
    expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)

    await act(async () => {
      tasksDeferred.resolve(makeTaskPage([pageTask, otherTask]))
      await tasksDeferred.promise
    })
    const expectedMessage =
      'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.'
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="alert"]')?.textContent).toBe(expectedMessage)
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Подтвердить')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    expect(dialog.getAttribute('role')).toBe('dialog')
    expect(dialog.getAttribute('aria-modal')).toBe('true')
    const labelledBy = dialog.getAttribute('aria-labelledby')
    expect(labelledBy).not.toBeNull()
    const heading = labelledBy == null ? null : document.getElementById(labelledBy)
    expect(heading?.textContent).toBe('Привязать к проекту')

    const input = getProjectPickerInput(dialog)
    await vi.waitFor(
      () => {
        expect(document.activeElement).toBe(input)
      },
      { timeout: 3000 },
    )

    const cancelButton = getButtonByText(dialog, 'Отмена')
    expect(cancelButton).toBeDefined()
    if (input != null && cancelButton != null) {
      Object.defineProperty(input, 'offsetParent', {
        configurable: true,
        value: document.body,
      })
      Object.defineProperty(cancelButton, 'offsetParent', {
        configurable: true,
        value: document.body,
      })
      act(() => {
        cancelButton.focus()
      })
      pressKey(cancelButton, 'Tab')
      expect(document.activeElement).toBe(input)
      act(() => {
        input.focus()
      })
      pressKey(input, 'Tab', { shiftKey: true })
      expect(document.activeElement).toBe(cancelButton)
    }

    act(() => {
      cancelButton?.click()
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
        expect(document.activeElement).toBe(trigger)
      },
      { timeout: 3000 },
    )
  })

  it('фокусирует кнопку Отмена при открытии диалога отвязки', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    await vi.waitFor(
      () => {
        expect(document.activeElement).toBe(getButtonByText(dialog, 'Отмена'))
      },
      { timeout: 3000 },
    )
  })

  it('удерживает фокус в диалоге при Tab, если активный элемент вне диалога', async () => {
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const input = getProjectPickerInput(dialog)
    const cancelButton = getButtonByText(dialog, 'Отмена')
    expect(input).not.toBeNull()
    expect(cancelButton).toBeDefined()
    if (input == null || cancelButton == null) return
    for (const element of [input, cancelButton]) {
      Object.defineProperty(element, 'offsetParent', {
        configurable: true,
        value: document.body,
      })
    }

    act(() => {
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur()
      }
    })
    const tabFromBody = pressKey(document.body, 'Tab')
    expect(tabFromBody.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(input)

    act(() => {
      trigger.focus()
    })
    const tabFromTrigger = pressKey(trigger, 'Tab')
    expect(tabFromTrigger.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(input)

    act(() => {
      trigger.focus()
    })
    const shiftTabFromTrigger = pressKey(trigger, 'Tab', { shiftKey: true })
    expect(shiftTabFromTrigger.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(cancelButton)
  })

  it('показывает ошибку загрузки задач в диалоге отвязки и повторяет запрос', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    await waitForText(dialog, 'Не удалось загрузить задачи. Попробуйте ещё раз.')
    expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)

    listTasksMock.mockResolvedValue(
      makeTaskPage([
        pageTask,
        makeTask({ id: 5, name: 'Другая задача', project_id: 42 }),
      ]),
    )
    act(() => {
      getButtonByText(dialog, 'Повторить')?.click()
    })
    await vi.waitFor(
      () => {
        expect(dialog.textContent).not.toContain('Не удалось загрузить задачи')
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Подтвердить')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await selectProject(rendered.container)
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
      },
      { timeout: 3000 },
    )
    expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(true)

    await act(async () => {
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
    })
    await vi.waitFor(
      () => {
        expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Привязать')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    await selectProject(rendered.container)
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Привязать')
    await waitForEnabled(confirmButton)
    pageTask = makeTask({ id: 3, name: pageTask.name, project_id: 42 })
    act(() => {
      confirmButton?.click()
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
        expect(trigger.textContent?.trim()).toBe('Отвязать от проекта')
        expect(getButtonByText(rendered.container, 'Привязать к проекту')).toBeUndefined()
        expect(document.activeElement).toBe(trigger)
      },
      { timeout: 3000 },
    )
  })

  it('переключает кнопку на «Привязать к проекту» после отвязки и обновления задачи', async () => {
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: 42 })
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Подтвердить')
    await waitForEnabled(confirmButton)
    pageTask = makeTask({ id: 3, name: 'В проекте', project_id: undefined })
    act(() => {
      confirmButton?.click()
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
        expect(trigger.textContent?.trim()).toBe('Привязать к проекту')
        expect(getButtonByText(rendered.container, 'Отвязать от проекта')).toBeUndefined()
        expect(document.activeElement).toBe(trigger)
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Отвязать от проекта')
    act(() => {
      trigger.click()
    })
    const firstDialog = await waitForDialog(rendered.container)
    const firstConfirm = getButtonByText(firstDialog, 'Подтвердить')
    await waitForEnabled(firstConfirm)
    act(() => {
      getButtonByText(firstDialog, 'Отмена')?.click()
    })
    expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()

    const deferred = createDeferred<TaskPageDTO>()
    listTasksMock.mockReturnValueOnce(deferred.promise)
    act(() => {
      trigger.click()
    })
    const dialog = await waitForDialog(rendered.container)
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="status"]')?.textContent).toBe('Загрузка задач…')
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(true)
      },
      { timeout: 3000 },
    )

    await act(async () => {
      deferred.resolve(
        makeTaskPage([
          pageTask,
          makeTask({ id: 5, name: 'Задача 5', project_id: 42 }),
          makeTask({ id: 6, name: 'Задача 6', project_id: 42 }),
        ]),
      )
      await deferred.promise
    })
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="status"]')).toBeNull()
        expect(getButtonByText(dialog, 'Подтвердить')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Подтвердить')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    const trigger = await waitForButton(rendered.container, 'Привязать к проекту')
    act(() => {
      trigger.click()
    })
    const dialog = await selectProject(rendered.container)
    const confirmButton = getButtonByText(dialog, 'Привязать')
    await waitForEnabled(confirmButton)
    replaceProjectTasksMock.mockRejectedValueOnce(
      new Error('projects: invalid input: projects: task not found: 3'),
    )
    act(() => {
      confirmButton?.click()
    })
    const expectedMessage =
      'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.'
    await vi.waitFor(
      () => {
        expect(dialog.querySelector('[role="alert"]')?.textContent).toBe(expectedMessage)
      },
      { timeout: 3000 },
    )
    expect(rendered.container.querySelector('[role="dialog"]')).not.toBeNull()
    expect(dialog.textContent).not.toContain('projects:')
    expect(getProjectPickerInput(dialog)?.value).toBe('Северный аванпост')
    await vi.waitFor(
      () => {
        expect(getButtonByText(dialog, 'Привязать')?.disabled).toBe(false)
        expect(getButtonByText(dialog, 'Отмена')?.disabled).toBe(false)
        expect(getProjectPickerInput(dialog)?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    act(() => {
      getButtonByText(dialog, 'Привязать')?.click()
    })
    await vi.waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenLastCalledWith(42, {
          task_ids: [1, 3],
          expected_version: 'v1',
        })
        expect(rendered.container.querySelector('[role="dialog"]')).toBeNull()
      },
      { timeout: 3000 },
    )
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(2)
  })
})

describe('TaskOverviewPage завершение и редактирование', () => {
  it('переходит на страницу редактирования по кнопке Редактировать', async () => {
    const rendered = renderPage()
    const editButton = await waitForButton(rendered.container, 'Редактировать')
    act(() => {
      editButton.click()
    })
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[data-testid="edit-route"]')).not.toBeNull()
    })
  })

  it('переключает done у checkbox-задачи', async () => {
    pageTask = makeTask({ id: 3, name: 'Чекбокс', done: false })
    updateTaskMock.mockImplementationOnce(async (_id, input) => {
      pageTask = makeTask({ id: 3, name: 'Чекбокс', done: input.done === true })
      return pageTask
    })
    const rendered = renderPage()
    const finishButton = await waitForButton(rendered.container, 'Завершить')
    act(() => {
      finishButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, { done: true })
    })
    await waitForButton(rendered.container, 'Снять выполнение')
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
    const rendered = renderPage()
    const reopenButton = await waitForButton(rendered.container, 'Снять выполнение')
    act(() => {
      reopenButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, { done: false })
    })
    await waitForButton(rendered.container, 'Завершить')
  })

  it('блокирует переключатель на время мутации и показывает ошибку', async () => {
    const deferred = createDeferred<TaskDTO>()
    updateTaskMock.mockReturnValueOnce(deferred.promise)
    const rendered = renderPage()
    const finishButton = await waitForButton(rendered.container, 'Завершить')
    act(() => {
      finishButton.click()
    })
    await vi.waitFor(() => {
      expect(finishButton.disabled).toBe(true)
    })
    await act(async () => {
      deferred.reject(new Error('boom'))
      await deferred.promise.catch(() => {})
    })
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[role="alert"]')?.textContent).toBe(
        'Ошибка: boom',
      )
    })
  })
})
