// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  GlobalSearchResponseDTO,
  ProjectDTO,
  StockpileDTO,
  TaskDTO,
} from '../../../shared/generated/dto.ts'
import { getTask, updateTask } from '../../../shared/api/tasks.ts'
import { getProject } from '../../../shared/api/projects.ts'
import { getStockpile } from '../../../shared/api/stockpile.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import EditTaskPage from './EditTaskPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/tasks.ts', () => ({
  getTask: vi.fn(),
  updateTask: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
}))

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

const getTaskMock = vi.mocked(getTask)
const updateTaskMock = vi.mocked(updateTask)
const getProjectMock = vi.mocked(getProject)
const getStockpileMock = vi.mocked(getStockpile)
const searchGlobalMock = vi.mocked(searchGlobal)

function makeProject(overrides: Partial<ProjectDTO> = {}): ProjectDTO {
  return {
    id: 42,
    name: 'Старый проект',
    description: '',
    icon_id: 'minecraft:chest',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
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
    item_id: '',
    item_count: 0,
    target_item_count: 0,
    stockpile_id: undefined,
    project_id: undefined,
    ...overrides,
  }
}

function makeStockpile(overrides: Partial<StockpileDTO> = {}): StockpileDTO {
  return {
    id: 1,
    name: 'Основной склад',
    dimension: 'overworld',
    icon_name: 'minecraft:chest',
    x: 0,
    y: 64,
    z: 0,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
    ...overrides,
  }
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
let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

function renderPage(path = '/tasks/3/edit') {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route path="tasks" element={<span data-testid="tasks-route">{'tasks'}</span>} />
            <Route path="tasks/:id" element={<span data-testid="task-route">{'task'}</span>} />
            <Route path="tasks/:id/edit" element={<EditTaskPage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )
  })
  mountedRoot = root
  mountedContainer = container
  return { container, root, queryClient }
}

function getButtonByText(container: ParentNode, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

async function waitForButton(container: ParentNode, text: string) {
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

async function waitForText(container: ParentNode, text: string) {
  await vi.waitFor(
    () => {
      expect(container.textContent).toContain(text)
    },
    { timeout: 3000 },
  )
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function getInput(container: ParentNode, placeholder: string) {
  return container.querySelector<HTMLInputElement>(`input[placeholder="${placeholder}"]`)
}

async function selectOption(container: ParentNode, text: string) {
  let option: HTMLElement | undefined
  await vi.waitFor(
    () => {
      option = Array.from(container.querySelectorAll<HTMLElement>('[role="option"]')).find(
        (item) => item.textContent?.includes(text),
      )
      expect(option).toBeDefined()
    },
    { timeout: 3000 },
  )
  act(() => {
    option?.dispatchEvent(
      new MouseEvent('pointerdown', {
        bubbles: true,
        cancelable: true,
        button: 0,
      }),
    )
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  pageTask = makeTask({
    id: 3,
    name: 'Исходная задача',
    description: 'Исходное описание',
    project_id: 42,
  })
  getTaskMock.mockImplementation(async () => pageTask)
  getProjectMock.mockImplementation(async () => makeProject())
  getStockpileMock.mockImplementation(async (id) =>
    makeStockpile({
      id,
      name: id === 7 ? 'Новый склад' : 'Основной склад',
    }),
  )
  updateTaskMock.mockImplementation(async () => pageTask)
  searchGlobalMock.mockImplementation(async (params): Promise<GlobalSearchResponseDTO> => {
    if (params.categories.includes('projects')) {
      return {
        sections: [
          {
            id: 'projects',
            title: 'Проекты',
            results: [
              {
                id: '99',
                kind: 'project',
                glyph: 'minecraft:chest',
                title: 'Новый проект',
                description: '',
                badge: '',
              },
            ],
          },
        ],
      }
    }
    if (params.categories.includes('stockpiles')) {
      return {
        sections: [
          {
            id: 'stockpiles',
            title: 'Склады',
            results: [
              {
                id: '7',
                kind: 'stockpile',
                glyph: 'minecraft:chest',
                title: 'Новый склад',
                description: '',
                badge: '',
              },
            ],
          },
        ],
      }
    }
    return { sections: [] }
  })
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

describe('EditTaskPage', () => {
  it('показывает начальные значения и сохраняет checkbox-задачу', async () => {
    const rendered = renderPage()
    const nameInput = await (async () => {
      let input: HTMLInputElement | null = null
      await vi.waitFor(() => {
        input = getInput(rendered.container, 'Название')
        expect(input?.value).toBe('Исходная задача')
      })
      return input as unknown as HTMLInputElement
    })()
    const descriptionInput = getInput(rendered.container, 'Описание')
    const iconInput = getInput(rendered.container, 'minecraft:barrier')
    const projectInput = getInput(rendered.container, 'Выберите проект…')
    expect(descriptionInput?.value).toBe('Исходное описание')
    expect(iconInput?.value).toBe('minecraft:stick')
    await vi.waitFor(() => {
      expect(projectInput?.value).toBe('Старый проект')
    })
    expect(getButtonByText(rendered.container, 'Чекбокс')?.getAttribute('aria-pressed')).toBe('true')

    act(() => {
      if (nameInput) setInputValue(nameInput, '  Новое имя  ')
      if (descriptionInput) setInputValue(descriptionInput, '  Новое описание  ')
      if (iconInput) setInputValue(iconInput, ' minecraft:paper ')
    })
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    expect(saveButton.disabled).toBe(false)
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, {
        name: 'Новое имя',
        description: 'Новое описание',
        is_checkbox: true,
        project_id: 42,
        icon_item_name: 'minecraft:paper',
        stockpile_id: 0,
      })
    })
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[data-testid="task-route"]')).not.toBeNull()
    })
  })

  it('отвязывает проект и очищает необязательный склад checkbox-задачи', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Задача',
      stockpile_id: 5,
      project_id: 42,
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Основной склад')
    })
    const projectInput = await (async () => {
      let input: HTMLInputElement | null = null
      await vi.waitFor(() => {
        input = getInput(rendered.container, 'Выберите проект…')
        expect(input?.value).toBe('Старый проект')
      })
      return input as unknown as HTMLInputElement
    })()
    act(() => {
      if (projectInput) setInputValue(projectInput, 'без')
    })
    await selectOption(rendered.container, 'Без проекта')

    const stockpileInput = getInput(rendered.container, 'Выберите склад…')
    expect(stockpileInput).not.toBeNull()
    act(() => {
      stockpileInput?.focus()
    })
    await selectOption(rendered.container, 'Без склада')
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Без склада')
    })

    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, {
        name: 'Задача',
        description: '',
        is_checkbox: true,
        project_id: 0,
        icon_item_name: 'minecraft:stick',
        stockpile_id: 0,
      })
    })
  })

  it('выбирает новый проект через ProjectPicker', async () => {
    pageTask = makeTask({ id: 3, name: 'Без проекта' })
    const rendered = renderPage()
    const projectInput = await (async () => {
      let input: HTMLInputElement | null = null
      await vi.waitFor(() => {
        input = getInput(rendered.container, 'Выберите проект…')
        expect(input).not.toBeNull()
      })
      return input as unknown as HTMLInputElement
    })()
    act(() => {
      if (projectInput) setInputValue(projectInput, 'нов')
    })
    await selectOption(rendered.container, 'Новый проект')
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, {
        name: 'Без проекта',
        description: '',
        is_checkbox: true,
        project_id: 99,
        icon_item_name: 'minecraft:stick',
        stockpile_id: 0,
      })
    })
  })

  it('переключает тип на ресурсный и отправляет только ресурсные поля', async () => {
    pageTask = makeTask({ id: 3, name: 'Была checkbox' })
    const rendered = renderPage()
    const resourceTab = await waitForButton(rendered.container, 'Ресурсы')
    act(() => {
      resourceTab.click()
    })
    const itemInput = getInput(rendered.container, 'minecraft:iron_ingot')
    expect(itemInput).not.toBeNull()
    expect(getInput(rendered.container, 'minecraft:barrier')).toBeNull()
    act(() => {
      if (itemInput) setInputValue(itemInput, ' minecraft:iron_ingot ')
    })
    const numbers = rendered.container.querySelectorAll<HTMLInputElement>('input[type="number"]')
    expect(numbers.length).toBe(2)
    act(() => {
      setInputValue(numbers[0], '5')
      setInputValue(numbers[1], '12')
    })
    const stockpileInput = getInput(rendered.container, 'Выберите склад…')
    expect(stockpileInput).not.toBeNull()
    act(() => {
      if (stockpileInput) setInputValue(stockpileInput, 'нов')
    })
    await selectOption(rendered.container, 'Новый склад')
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Новый склад')
    })
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, {
        name: 'Была checkbox',
        description: '',
        is_checkbox: false,
        project_id: 0,
        item_id: 'minecraft:iron_ingot',
        icon_item_name: 'minecraft:iron_ingot',
        item_count: 5,
        target_item_count: 12,
        stockpile_id: 7,
      })
    })
  })

  it('показывает имя текущего склада при загрузке ресурсной задачи', async () => {
    getStockpileMock.mockResolvedValueOnce(
      makeStockpile({ id: 1, name: 'Основной склад' }),
    )
    pageTask = makeTask({
      id: 3,
      name: 'Ресурсная задача',
      is_checkbox: false,
      item_id: 'minecraft:stick',
      item_count: 1,
      target_item_count: 2,
      stockpile_id: 1,
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Основной склад')
    })
    expect(getStockpileMock).toHaveBeenCalledWith(1)
  })

  it('меняет склад через поиск и показывает его имя', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Задача со складом',
      stockpile_id: 1,
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Основной склад')
    })
    const stockpileInput = getInput(rendered.container, 'Выберите склад…')
    expect(stockpileInput).not.toBeNull()
    act(() => {
      if (stockpileInput) setInputValue(stockpileInput, 'нов')
    })
    await selectOption(rendered.container, 'Новый склад')
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Новый склад')
    })
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(updateTaskMock).toHaveBeenCalledWith(3, {
        name: 'Задача со складом',
        description: '',
        is_checkbox: true,
        project_id: 0,
        icon_item_name: 'minecraft:stick',
        stockpile_id: 7,
      })
    })
  })

  it('показывает fallback Склад #id при пустом имени склада', async () => {
    getStockpileMock.mockResolvedValueOnce(makeStockpile({ id: 1, name: '   ' }))
    pageTask = makeTask({
      id: 3,
      name: 'Пустое имя склада',
      stockpile_id: 1,
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Склад #1')
    })
  })

  it('показывает fallback Склад #id при ошибке загрузки имени склада', async () => {
    getStockpileMock.mockRejectedValueOnce(new Error('boom'))
    pageTask = makeTask({
      id: 3,
      name: 'Ошибка имени склада',
      stockpile_id: 1,
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getStockpileMock).toHaveBeenCalledWith(1)
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Склад #1')
    })
  })

  it('использует stockpile_name задачи как fallback при ошибке загрузки', async () => {
    getStockpileMock.mockRejectedValueOnce(new Error('boom'))
    pageTask = makeTask({
      id: 3,
      name: 'Задача с именем склада',
      stockpile_id: 1,
      stockpile_name: 'Основной склад',
    })
    const rendered = renderPage()
    await vi.waitFor(() => {
      expect(getStockpileMock).toHaveBeenCalledWith(1)
      expect(getInput(rendered.container, 'Выберите склад…')?.value).toBe('Основной склад')
    })
  })

  it('требует склад для ресурсной задачи', async () => {
    pageTask = makeTask({ id: 3, name: 'Без склада' })
    const rendered = renderPage()
    const resourceTab = await waitForButton(rendered.container, 'Ресурсы')
    act(() => {
      resourceTab.click()
    })
    const itemInput = getInput(rendered.container, 'minecraft:iron_ingot')
    act(() => {
      if (itemInput) setInputValue(itemInput, 'minecraft:iron_ingot')
    })
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await waitForText(rendered.container, 'Выберите склад для ресурсной задачи')
    expect(updateTaskMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку сохранения и сохраняет введённые значения', async () => {
    updateTaskMock.mockRejectedValueOnce(new Error('boom'))
    const rendered = renderPage()
    const nameInput = await (async () => {
      let input: HTMLInputElement | null = null
      await vi.waitFor(() => {
        input = getInput(rendered.container, 'Название')
        expect(input?.value).toBe('Исходная задача')
      })
      return input as unknown as HTMLInputElement
    })()
    act(() => {
      if (nameInput) setInputValue(nameInput, 'Новое имя')
    })
    const saveButton = await waitForButton(rendered.container, 'Сохранить')
    act(() => {
      saveButton.click()
    })
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[role="alert"]')?.textContent).toBe(
        'Ошибка: boom',
      )
    })
    expect(nameInput.value).toBe('Новое имя')
  })

  it('показывает состояние загрузки и ошибку загрузки', async () => {
    const deferred = createDeferred<TaskDTO>()
    getTaskMock.mockReturnValueOnce(deferred.promise)
    const loading = renderPage()
    await waitForText(loading.container, 'Загрузка данных задачи…')
    expect(getButtonByText(loading.container, 'Сохранить')?.disabled).toBe(true)
    await act(async () => {
      deferred.resolve(pageTask)
      await deferred.promise
    })
    await waitForText(loading.container, 'Измените параметры задачи и сохраните изменения.')
    act(() => {
      loading.root.unmount()
    })
    loading.container.remove()
    mountedRoot = undefined
    mountedContainer = undefined

    getTaskMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPage()
    await waitForText(failed.container, 'Не удалось загрузить задачу: boom')
    expect(getButtonByText(failed.container, 'Сохранить')?.disabled).toBe(true)
  })

  it('обрабатывает некорректный ID и отмену', async () => {
    const rendered = renderPage('/tasks/abc/edit')
    await waitForText(rendered.container, 'Некорректный идентификатор задачи.')
    expect(getButtonByText(rendered.container, 'Сохранить')?.disabled).toBe(true)
    const cancelButton = await waitForButton(rendered.container, 'Отмена')
    act(() => {
      cancelButton.click()
    })
    await vi.waitFor(() => {
      expect(rendered.container.querySelector('[data-testid="tasks-route"]')).not.toBeNull()
    })
  })
})
