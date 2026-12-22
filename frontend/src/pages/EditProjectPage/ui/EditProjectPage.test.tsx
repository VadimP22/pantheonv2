// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, TaskDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { getProject, replaceProjectTasks, updateProject } from '../../../shared/api/projects.ts'
import { taskKeys, projectKeys } from '../../../shared/api/keys.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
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

const getProjectMock = vi.mocked(getProject)
const updateProjectMock = vi.mocked(updateProject)
const replaceProjectTasksMock = vi.mocked(replaceProjectTasks)
const listTasksMock = vi.mocked(listTasks)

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

  it('loads all task pages and saves the complete task set', async () => {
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
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, { task_ids: [10, 11] })
      },
      { timeout: 2000 },
    )
  })

  it('saves all project fields then task ids and navigates to overview', async () => {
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
      if (iconInput != null) setInputValue(iconInput, '  minecraft:diamond  ')
      if (prioritySelect != null) setSelectValue(prioritySelect, '3')
    })

    const bindButton = getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')
    act(() => {
      bindButton?.click()
    })

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await vi.waitFor(
      () => {
        expect(updateProjectMock).toHaveBeenCalledWith(42, {
          name: 'Новое имя',
          description: 'Новое описание',
          icon_id: 'minecraft:diamond',
          priority: 3,
        })
      },
      { timeout: 2000 },
    )
    await vi.waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenCalledWith(42, { task_ids: [1, 2] })
      },
      { timeout: 2000 },
    )
    expect(updateProjectMock.mock.invocationCallOrder[0]).toBeLessThan(
      replaceProjectTasksMock.mock.invocationCallOrder[0],
    )
    await vi.waitFor(
      () => {
        expect(getPathname(rendered.container)).toBe('/projects/42')
      },
      { timeout: 2000 },
    )
  })

  it('shows a human-readable error and stops saving when project update fails', async () => {
    updateProjectMock.mockRejectedValueOnce(new Error('projects: invalid input: name is required'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(rendered.container, 'Не удалось сохранить параметры проекта: проверьте введённые данные.')
    expect(rendered.container.querySelector('[role="alert"]')?.textContent).toContain(
      'Не удалось сохранить параметры проекта: проверьте введённые данные.',
    )
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(replaceProjectTasksMock).not.toHaveBeenCalled()
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('shows not found error when project update fails with 404', async () => {
    updateProjectMock.mockRejectedValueOnce(new Error('projects: not found'))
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

  it('shows a generic error without raw details when project update fails unexpectedly', async () => {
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

  it('reports that project fields were saved when the tasks step fails', async () => {
    replaceProjectTasksMock.mockRejectedValueOnce(
      new Error('projects: invalid input: task belongs to another project'),
    )
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(
      rendered.container,
      'Параметры проекта сохранены, но не удалось обновить привязку задач: возможно, некоторые задачи уже привязаны к другому проекту или были удалены. Проверьте список задач и попробуйте сохранить ещё раз.',
    )
    expect(rendered.container.textContent).not.toContain('projects:')
    expect(updateProjectMock).toHaveBeenCalledTimes(1)
    expect(replaceProjectTasksMock).toHaveBeenCalledTimes(1)
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('reports a generic tasks step error after saving project fields', async () => {
    replaceProjectTasksMock.mockRejectedValueOnce(new Error('boom'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(
      rendered.container,
      'Параметры проекта сохранены, но не удалось обновить привязку задач. Попробуйте сохранить ещё раз.',
    )
    expect(rendered.container.textContent).not.toContain('boom')
    expect(getPathname(rendered.container)).toBe('/projects/42/edit')
  })

  it('refetches tasks and reconciles selection after a tasks step failure', async () => {
    const refreshedTasks = [
      attachedTask,
      makeTask({ id: 2, name: 'Добыть камень', project_id: 7 }),
    ]
    listTasksMock
      .mockResolvedValueOnce(makeTaskPage(allTasks))
      .mockResolvedValue(makeTaskPage(refreshedTasks))
    replaceProjectTasksMock
      .mockRejectedValueOnce(new Error('projects: invalid input: task belongs to another project'))
      .mockResolvedValueOnce(makeProject())

    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    act(() => {
      getTaskRowAction(rendered.container, 'Добыть камень', 'Привязать')?.click()
      getTaskRowAction(rendered.container, 'Найти железо', 'Привязать')?.click()
    })
    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })

    await waitForText(
      rendered.container,
      'Параметры проекта сохранены, но не удалось обновить привязку задач',
    )
    await vi.waitFor(
      () => {
        expect(listTasksMock.mock.calls.length).toBeGreaterThanOrEqual(2)
        expect(rendered.container.textContent).not.toContain('Добыть камень')
        expect(rendered.container.textContent).not.toContain('Найти железо')
      },
      { timeout: 2000 },
    )
    expect(getTaskRowAction(rendered.container, 'Собрать дерево', 'Отвязать')).toBeDefined()
    expect(replaceProjectTasksMock).toHaveBeenNthCalledWith(1, 42, { task_ids: [1, 2, 3] })

    act(() => {
      getButtonByText(rendered.container, 'Сохранить')?.click()
    })
    await vi.waitFor(
      () => {
        expect(replaceProjectTasksMock).toHaveBeenNthCalledWith(2, 42, { task_ids: [1] })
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

  it('hides the stale form and disables saving when project refetch fails with cached data', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container
    await waitForForm(rendered.container)

    getProjectMock.mockRejectedValueOnce(new Error('boom'))
    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: projectKeys.detail(42) })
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
      await rendered.queryClient.refetchQueries({ queryKey: taskKeys.allPages() })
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
})
