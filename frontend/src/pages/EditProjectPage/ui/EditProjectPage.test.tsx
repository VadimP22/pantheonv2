// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import {
  QueryClient,
  QueryClientProvider,
  focusManager,
  onlineManager,
} from '@tanstack/react-query'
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

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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
            <Route path="projects/:id/edit" element={<EditProjectPage />} />
            <Route path="*" element={<span />} />
          </Routes>
          <LocationProbe />
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })

  return { container, root, queryClient }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function setSelectValue(select: HTMLSelectElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set
  setter?.call(select, value)
  select.dispatchEvent(new Event('change', { bubbles: true }))
}

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

function getTaskRowAction(container: HTMLElement, taskName: string, actionText: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) =>
      button.textContent?.trim() === actionText &&
      button.parentElement?.textContent?.includes(taskName),
  )
}

function getInputByPlaceholder(container: HTMLElement, placeholder: string) {
  return container.querySelector<HTMLInputElement>(`input[placeholder="${placeholder}"]`)
}

async function selectItem(
  container: HTMLElement,
  input: HTMLInputElement,
  query: string,
  itemText: string,
) {
  act(() => {
    setInputValue(input, query)
  })
  const option = await vi.waitFor(
    () => {
      const found = Array.from(container.querySelectorAll<HTMLElement>('[role="option"]')).find(
        (candidate) => candidate.textContent?.trim() === itemText,
      )
      if (found == null) throw new Error(`Не найден вариант ${itemText}`)
      return found
    },
    { timeout: 2000 },
  )
  act(() => {
    option.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, cancelable: true }))
  })
}

function getPathname(container: HTMLElement) {
  return container.querySelector('[data-testid="pathname"]')?.textContent
}

async function waitForForm(container: HTMLElement) {
  await vi.waitFor(
    () => {
      expect(container.querySelector('form')).not.toBeNull()
    },
    { timeout: 2000 },
  )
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

async function waitForText(container: HTMLElement, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 2000 },
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  getProjectMock.mockResolvedValue(makeProject())
  listTasksMock.mockResolvedValue(makeTaskPage(allTasks))
  updateProjectMock.mockResolvedValue(makeProject())
  replaceProjectTasksMock.mockResolvedValue(makeProject())
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
})

afterEach(() => {
  focusManager.setFocused(undefined)
  onlineManager.setOnline(true)
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
})

describe('EditProjectPage', () => {
  it('fills the form and shows attached, available and hidden foreign tasks', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    expect(getInputByPlaceholder(rendered.container, 'Название')?.value).toBe('Северный аванпост')
    expect(getInputByPlaceholder(rendered.container, 'Описание')?.value).toBe('Поселение у горы')
    expect(getInputByPlaceholder(rendered.container, 'minecraft:iron')?.value).toBe('minecraft:chest')
    expect(rendered.container.querySelector<HTMLSelectElement>('select')?.value).toBe('2')
    expect(rendered.container.textContent).toContain('Собрать дерево')
    expect(rendered.container.textContent).toContain('Добыть камень')
    expect(rendered.container.textContent).toContain('Найти железо')
    expect(rendered.container.textContent).not.toContain('Чужая задача')
  })

  it('unbinds attached tasks, allows returning them and binds free tasks', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const unbindButton = getTaskRowAction(rendered.container, 'Собрать дерево', 'Отвязать')
    expect(unbindButton).toBeDefined()
    act(() => {
      unbindButton?.click()
    })

    expect(rendered.container.textContent).toContain('К проекту пока не привязаны задачи')
    const restoreButton = getTaskRowAction(rendered.container, 'Собрать дерево', 'Привязать')
    expect(restoreButton).toBeDefined()
    act(() => {
      restoreButton?.click()
    })
    expect(getTaskRowAction(rendered.container, 'Собрать дерево', 'Отвязать')).toBeDefined()

    const bindFreeButton = getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')
    expect(bindFreeButton).toBeDefined()
    act(() => {
      bindFreeButton?.click()
    })
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()
  })

  it('filters only available tasks by name case-insensitively', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const searchInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по задачам"]',
    )
    expect(searchInput).not.toBeNull()

    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'КАМ')
    })
    expect(rendered.container.textContent).toContain('Добыть камень')
    expect(rendered.container.textContent).not.toContain('Найти железо')
    expect(rendered.container.textContent).toContain('Собрать дерево')

    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'нет-такого')
    })
    expect(rendered.container.textContent).toContain('Ничего не найдено')
    expect(rendered.container.textContent).not.toContain('Добыть камень')
    expect(rendered.container.textContent).toContain('Собрать дерево')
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

    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    expect(listTasksMock).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
    expect(listTasksMock).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
    expect(rendered.container.textContent).toContain('Страница два')

    const bindButton = getTaskRowAction(rendered.container, 'Страница два', 'Привязать')
    act(() => {
      bindButton?.click()
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await vi.waitFor(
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
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const nameInput = getInputByPlaceholder(rendered.container, 'Название')
    const descriptionInput = getInputByPlaceholder(rendered.container, 'Описание')
    const iconInput = getInputByPlaceholder(rendered.container, 'minecraft:iron')
    const prioritySelect = rendered.container.querySelector<HTMLSelectElement>('select')
    act(() => {
      if (nameInput != null) setInputValue(nameInput, '  Новое имя  ')
      if (descriptionInput != null) setInputValue(descriptionInput, '  Новое описание  ')
      if (prioritySelect != null) setSelectValue(prioritySelect, '3')
    })
    if (iconInput == null) throw new Error('Не найдено поле иконки')
    await selectItem(rendered.container, iconInput, 'diamond', 'minecraft:diamond')

    const bindButton = getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')
    act(() => {
      bindButton?.click()
    })

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await vi.waitFor(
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
    await vi.waitFor(
      () => {
        expect(getPathname(rendered.container)).toBe('/projects/42')
      },
      { timeout: 2000 },
    )
  })

  it('shows a human-readable error and stops saving when project save fails with 400', async () => {
    updateProjectMock.mockRejectedValueOnce(new ApiError('projects: invalid input', 400))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(
      rendered.container,
      'Не удалось сохранить параметры проекта: проверьте введённые данные и привязку задач.',
    )
    expect(rendered.container.querySelector('[role="alert"]')?.textContent).toContain(
      'Не удалось сохранить параметры проекта: проверьте введённые данные и привязку задач.',
    )
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('shows not found error when project save fails with 404', async () => {
    updateProjectMock.mockRejectedValueOnce(new ApiError('projects: not found', 404))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(rendered.container, 'Проект не найден. Возможно, он был удалён.')
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('shows a generic error without raw details when project save fails unexpectedly', async () => {
    updateProjectMock.mockRejectedValueOnce(new Error('boom'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(rendered.container, 'Не удалось сохранить параметры проекта. Попробуйте ещё раз.')
    expect(rendered.container.textContent).not.toContain('boom')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('не загружает задачи до получения проекта с версией', async () => {
    const projectDeferred = createDeferred<ProjectDTO>()
    getProjectMock.mockReset()
    getProjectMock.mockReturnValue(projectDeferred.promise)
    listTasksMock.mockClear()
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await act(async () => {
      await Promise.resolve()
    })
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(rendered.container.querySelector('form')).toBeNull()

    await act(async () => {
      projectDeferred.resolve(makeProject({ version: 'v1' }))
      await projectDeferred.promise
    })
    await waitForForm(rendered.container)
    await vi.waitFor(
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
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const nameInput = getInputByPlaceholder(rendered.container, 'Название')
    act(() => {
      if (nameInput != null) setInputValue(nameInput, 'Пользовательское имя')
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await vi.waitFor(
      () => {
        expect(getInputByPlaceholder(rendered.container, 'Описание')?.value).toBe(
          'Серверное описание',
        )
        expect(getTaskRowAction(rendered.container, 'Найти железо', 'Отвязать')).toBeDefined()
        expect(getTaskRowAction(rendered.container, 'Собрать дерево', 'Привязать')).toBeDefined()
      },
      { timeout: 3000 },
    )
    expect(getInputByPlaceholder(rendered.container, 'Название')?.value).toBe(
      'Северный аванпост',
    )
    await waitForText(rendered.container, conflictMessage)
    expect(rendered.container.querySelector('[role="alert"]')?.textContent).toContain(conflictMessage)
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')

    const freshNameInput = getInputByPlaceholder(rendered.container, 'Название')
    act(() => {
      if (freshNameInput != null) setInputValue(freshNameInput, 'Новое имя')
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })
    await vi.waitFor(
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
    await vi.waitFor(
      () => {
        expect(getPathname(rendered.container)).toBe('/projects/42')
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
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })
    await vi.waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 2000 },
    )
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(rendered.container.querySelector('form')).not.toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)

    await act(async () => {
      projectDeferred.resolve(refreshedProject)
      await projectDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(listTasksMock.mock.calls.length).toBeGreaterThanOrEqual(2)
      },
      { timeout: 3000 },
    )
    expect(rendered.container.querySelector('form')).not.toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)

    await act(async () => {
      tasksDeferred.resolve(makeTaskPage(refreshedTasks))
      await tasksDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('form')).not.toBeNull()
        expect(getInputByPlaceholder(rendered.container, 'Описание')?.value).toBe(
          'Серверное описание',
        )
      },
      { timeout: 3000 },
    )
    await waitForText(rendered.container, conflictMessage)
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
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const nameInput = getInputByPlaceholder(rendered.container, 'Название')
    act(() => {
      if (nameInput != null) setInputValue(nameInput, 'Черновик')
    })
    const bindButton = getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')
    act(() => {
      bindButton?.click()
    })
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    getProjectMock.mockReturnValueOnce(projectDeferred.promise)
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })
    await vi.waitFor(
      () => {
        expect(getProjectMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 2000 },
    )
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)

    await act(async () => {
      projectDeferred.resolve(makeProject({ version: 'v1' }))
      await projectDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(listTasksMock).toHaveBeenCalledTimes(2)
      },
      { timeout: 3000 },
    )
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)

    await act(async () => {
      tasksDeferred.resolve(makeTaskPage(allTasks))
      await tasksDeferred.promise
    })
    await vi.waitFor(
      () => {
        expect(rendered.container.querySelector('[role="alert"]')?.textContent).toContain(
          conflictMessage,
        )
        expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(false)
      },
      { timeout: 3000 },
    )
    expect(rendered.container.querySelector('form')).not.toBeNull()
    expect(getInputByPlaceholder(rendered.container, 'Название')?.value).toBe('Черновик')
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })
    await vi.waitFor(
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
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)
    expect(getProjectMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    const nameInput = getInputByPlaceholder(rendered.container, 'Название')
    act(() => {
      if (nameInput != null) setInputValue(nameInput, 'Черновик')
    })
    const bindButton = getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')
    act(() => {
      bindButton?.click()
    })
    const searchInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по задачам"]',
    )
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'кам')
    })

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
    expect(rendered.container.querySelector('form')).not.toBeNull()
    expect(getInputByPlaceholder(rendered.container, 'Название')?.value).toBe('Черновик')
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()
    expect(
      rendered.container.querySelector<HTMLInputElement>('input[aria-label="Поиск по задачам"]')
        ?.value,
    ).toBe('кам')

    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: editProjectKey(42) })
      await rendered.queryClient.refetchQueries({ queryKey: editProjectTasksKey(42) })
    })
    expect(rendered.container.querySelector('form')).not.toBeNull()
    expect(getInputByPlaceholder(rendered.container, 'Название')?.value).toBe('Черновик')
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()
    expect(
      rendered.container.querySelector<HTMLInputElement>('input[aria-label="Поиск по задачам"]')
        ?.value,
    ).toBe('кам')
  })

  it('does not show the form or save when project version is missing', async () => {
    getProjectMock.mockResolvedValue(makeProject({ version: '' }))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await waitForText(
      rendered.container,
      'Не удалось определить версию проекта. Обновите страницу.',
    )
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
    expect(updateProjectMock).not.toHaveBeenCalled()
  })

  it('hides the stale form and disables saving when project refetch fails with cached data', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    getProjectMock.mockRejectedValueOnce(new Error('boom'))
    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: editProjectKey(42) })
    })

    await waitForText(
      rendered.container,
      'Не удалось загрузить проект. Попробуйте обновить страницу.',
    )
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('hides the stale form and disables saving when tasks refetch fails with cached data', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    listTasksMock.mockRejectedValueOnce(new Error('boom'))
    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: editProjectTasksKey(42) })
    })

    await waitForText(
      rendered.container,
      'Не удалось загрузить задачи. Попробуйте обновить страницу.',
    )
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('navigates back to overview on cancel without saving', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Отмена')?.click()
    })

    expect(getPathname(rendered.container)).toBe('/projects/42')
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
  })

  it('alerts and does not send requests when the name is empty', async () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    const nameInput = getInputByPlaceholder(rendered.container, 'Название')
    act(() => {
      if (nameInput != null) setInputValue(nameInput, '   ')
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    expect(alertMock).toHaveBeenCalledWith('Название проекта не может быть пустым')
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('alerts and does not send requests when the icon is empty', async () => {
    getProjectMock.mockResolvedValue(makeProject({ icon_id: '' }))
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    expect(getInputByPlaceholder(rendered.container, 'minecraft:iron')?.value).toBe('')
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    expect(alertMock).toHaveBeenCalledWith('Укажите иконку')
    expect(updateProjectMock).not.toHaveBeenCalled()
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('shows invalid id state without loading anything', async () => {
    const rendered = renderPage('/projects/abc/edit')
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    expect(rendered.container.textContent).toContain('Некорректный идентификатор проекта.')
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
    expect(getProjectMock).not.toHaveBeenCalled()
    expect(listTasksMock).not.toHaveBeenCalled()

    act(() => {
      getButtonByText(rendered.container, 'Отмена')?.click()
    })
    expect(getPathname(rendered.container)).toBe('/projects')
  })

  it('shows project not found error and disables saving', async () => {
    getProjectMock.mockRejectedValue(new Error('projects: not found'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await waitForText(rendered.container, 'Проект не найден.')
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('shows a generic project loading error without raw details', async () => {
    getProjectMock.mockRejectedValue(new Error('boom'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await waitForText(rendered.container, 'Не удалось загрузить проект. Попробуйте обновить страницу.')
    expect(rendered.container.textContent).not.toContain('boom')
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('shows a human-readable task loading error and disables saving', async () => {
    listTasksMock.mockRejectedValue(new Error('boom'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    await waitForText(rendered.container, 'Не удалось загрузить задачи. Попробуйте обновить страницу.')
    expect(rendered.container.textContent).not.toContain('boom')
    expect(rendered.container.querySelector('form')).toBeNull()
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('сохраняет порядок выбора при поиске и отправляет отсортированные task_ids', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')?.click()
    })
    act(() => {
      getTaskRowAction(rendered.container, 'Найти железо', 'Привязать')?.click()
    })

    const searchInput = rendered.container.querySelector<HTMLInputElement>(
      'input[aria-label="Поиск по задачам"]',
    )
    act(() => {
      if (searchInput != null) setInputValue(searchInput, 'КАМ')
    })
    expect(getTaskRowAction(rendered.container, 'Собрать дерево', 'Отвязать')).toBeDefined()
    expect(getTaskRowAction(rendered.container, 'Добыть камень', 'Отвязать')).toBeDefined()
    expect(getTaskRowAction(rendered.container, 'Найти железо', 'Привязать')).toBeUndefined()
    expect(rendered.container.textContent).not.toContain('Чужая задача')

    act(() => {
      getTaskRowAction(rendered.container, 'Собрать дерево', 'Отвязать')?.click()
    })
    act(() => {
      if (searchInput != null) setInputValue(searchInput, '')
    })
    act(() => {
      getTaskRowAction(rendered.container, 'Собрать дерево', 'Привязать')?.click()
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await vi.waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledWith(
          42,
          expect.objectContaining({ task_ids: [1, 2, 3] }),
        )
      },
      { timeout: 2000 },
    )
  })
})
