// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  GlobalSearchResponseDTO,
  ProjectDTO,
  StockpileDTO,
  TaskDTO,
} from '../../../shared/generated/dto.ts'
import { deleteTask, getTask, updateTask } from '../../../shared/api/tasks.ts'
import { getProject, listProjects } from '../../../shared/api/projects.ts'
import { getStockpile, listStockpiles } from '../../../shared/api/stockpile.ts'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { taskKeys } from '../../../shared/api/keys.ts'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import EditTaskPage from './EditTaskPage.tsx'

vi.mock('../../../shared/api/tasks.ts', () => ({
  getTask: vi.fn(),
  updateTask: vi.fn(),
  deleteTask: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
  listProjects: vi.fn(),
}))

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn(),
}))

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
  listStockpiles: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const getTaskMock = vi.mocked(getTask)
const updateTaskMock = vi.mocked(updateTask)
const deleteTaskMock = vi.mocked(deleteTask)
const getProjectMock = vi.mocked(getProject)
const listProjectsMock = vi.mocked(listProjects)
const getStockpileMock = vi.mocked(getStockpile)
const listStockpilesMock = vi.mocked(listStockpiles)
const searchGlobalMock = vi.mocked(searchGlobal)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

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

function renderPage(path = '/tasks/3/edit') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const result = render(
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
  return { ...result, queryClient }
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
  fireEvent.change(input, { target: { value } })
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
  if (option != null) {
    fireEvent.pointerDown(option)
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  window.alert = vi.fn()
  useTasksViewStore.setState({ tab: 'all', page: 1 })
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
  deleteTaskMock.mockResolvedValue(undefined)
  getItemCompletionsMock.mockImplementation(async ({ query }) => ({
    items: [query],
    count: 1,
  }))
  listProjectsMock.mockResolvedValue({
    items: [],
    total: 0,
    page: 1,
    page_size: 100,
    total_pages: 0,
  })
  listStockpilesMock.mockResolvedValue({
    items: [],
    total: 0,
    page: 1,
    page_size: 100,
    total_pages: 0,
  })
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

afterEach(cleanup)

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
        'Не удалось сохранить задачу. Попробуйте ещё раз.',
      )
    })
    expect(window.alert).not.toHaveBeenCalled()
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
    loading.unmount()

    getTaskMock.mockRejectedValueOnce(new Error('boom'))
    const failed = renderPage()
    await waitForText(failed.container, 'Не удалось загрузить задачу. Попробуйте ещё раз.')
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

  it('связывает подписи, id и группу типа задачи с полями', async () => {
    const rendered = renderPage()
    await waitForText(rendered.container, 'Измените параметры задачи')
    expect(screen.getByLabelText('Название задачи')).toHaveAttribute('id', 'edit-task-name')
    expect(screen.getByLabelText('Описание')).toHaveAttribute('id', 'edit-task-description')
    expect(screen.getByLabelText('Иконка (item name)')).toHaveAttribute('id', 'edit-task-icon')
    expect(screen.getByRole('group', { name: 'Тип задачи' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Целевой склад (необязательно)' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Проект' })).toBeInTheDocument()
  })

  it('показывает inline-ошибку пустого названия, фокусирует поле и не вызывает alert', async () => {
    const user = userEvent.setup()
    const rendered = renderPage()
    await waitForText(rendered.container, 'Измените параметры задачи')
    const nameInput = screen.getByLabelText('Название задачи') as HTMLInputElement
    fireEvent.change(nameInput, { target: { value: '   ' } })
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByText('Укажите название задачи.')).toBeInTheDocument()
    expect(nameInput).toHaveAttribute('aria-invalid', 'true')
    await waitFor(() => expect(nameInput).toHaveFocus())
    expect(window.alert).not.toHaveBeenCalled()
    expect(updateTaskMock).not.toHaveBeenCalled()
  })

  it('валидирует отрицательные и дробные количества ресурсной задачи', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Ресурсная',
      is_checkbox: false,
      item_id: 'minecraft:stick',
      item_count: 1,
      target_item_count: 2,
      stockpile_id: 1,
    })
    const user = userEvent.setup()
    const rendered = renderPage()
    await waitForText(rendered.container, 'Измените параметры задачи')
    const numbers = screen.getAllByRole('spinbutton') as HTMLInputElement[]
    fireEvent.change(numbers[0], { target: { value: '-1' } })
    fireEvent.change(numbers[1], { target: { value: '1.5' } })
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(
      await screen.findAllByText('Количество должно быть целым числом от 0 до 1 000 000 000.'),
    ).toHaveLength(2)
    expect(updateTaskMock).not.toHaveBeenCalled()
  })

  it('проверяет неизвестный предмет через getItemCompletions', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Ресурсная',
      is_checkbox: false,
      item_id: 'minecraft:nope',
      item_count: 1,
      target_item_count: 2,
      stockpile_id: 1,
    })
    getItemCompletionsMock.mockResolvedValueOnce({ items: [], count: 0 })
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('minecraft:nope')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByText('Предмет не найден.')).toBeInTheDocument()
    expect(getItemCompletionsMock).toHaveBeenCalledWith({
      query: 'minecraft:nope',
      limit: 100,
    })
    expect(updateTaskMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку проверки предмета при сетевом сбое', async () => {
    getItemCompletionsMock.mockRejectedValueOnce(new Error('network'))
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Исходная задача')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(
      await screen.findByText('Не удалось проверить предмет. Попробуйте ещё раз.'),
    ).toBeInTheDocument()
    expect(updateTaskMock).not.toHaveBeenCalled()
  })

  it('удаляет задачу после подтверждения, сбрасывает страницу и переходит к списку', async () => {
    useTasksViewStore.setState({ tab: 'all', page: 3 })
    const user = userEvent.setup()
    const rendered = renderPage()
    await screen.findByDisplayValue('Исходная задача')
    const invalidateSpy = vi.spyOn(rendered.queryClient, 'invalidateQueries')
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog', { name: 'Удалить задачу?' })
    expect(dialog).toHaveTextContent('Удалить задачу «Исходная задача»?')
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteTaskMock).toHaveBeenCalledWith(3)
      expect(rendered.container.querySelector('[data-testid="tasks-route"]')).not.toBeNull()
    })
    expect(useTasksViewStore.getState().page).toBe(1)
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: taskKeys.lists() })
  })

  it('блокирует диалог удаления во время мутации и показывает статус', async () => {
    const deferred = createDeferred<void>()
    deleteTaskMock.mockReturnValueOnce(deferred.promise)
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Исходная задача')
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog')
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    await waitFor(() => expect(cancelButton).toHaveFocus())
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(dialog).toHaveAttribute('aria-busy', 'true')
      expect(within(dialog).getByRole('status')).toHaveTextContent('Удаление…')
      expect(within(dialog).getByRole('button', { name: 'Удалить' })).toBeDisabled()
      expect(cancelButton).toBeDisabled()
    })
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    const backdrop = dialog.parentElement as HTMLElement
    fireEvent.click(backdrop)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    act(() => {
      deferred.resolve()
    })
    await deferred.promise
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      expect(screen.getByTestId('tasks-route')).toBeInTheDocument()
    })
  })

  it('закрывает диалог удаления по отмене без запроса и возвращает фокус', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Исходная задача')
    const trigger = screen.getByRole('button', { name: 'Удалить' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog')
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    await waitFor(() => expect(cancelButton).toHaveFocus())
    await user.click(cancelButton)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    await waitFor(() => expect(trigger).toHaveFocus())
    expect(deleteTaskMock).not.toHaveBeenCalled()
  })

  it.each([
    [new ApiError('missing', 404), 'Задача не найдена. Возможно, она уже была удалена.'],
    [new ApiError('conflict', 409), 'Не удалось удалить задачу из-за конфликта. Попробуйте ещё раз.'],
    [new Error('boom'), 'Не удалось удалить задачу. Попробуйте ещё раз.'],
  ])('показывает friendly-ошибку удаления %s и оставляет диалог открытым', async (error, message) => {
    deleteTaskMock.mockRejectedValueOnce(error)
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Исходная задача')
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(within(dialog).getByRole('alert')).toHaveTextContent(message)
    })
    expect(dialog).toBeInTheDocument()
    expect(screen.getByDisplayValue('Исходная задача')).toBeInTheDocument()
  })

  it('показывает prefilled необязательный склад, «Без склада» и альтернативы', async () => {
    pageTask = makeTask({
      id: 3,
      name: 'Чекбокс со складом',
      stockpile_id: 7,
    })
    listStockpilesMock.mockResolvedValue({
      items: [
        makeStockpile({ id: 7, name: 'Новый склад' }),
        makeStockpile({ id: 9, name: 'Другой склад' }),
      ],
      total: 2,
      page: 1,
      page_size: 100,
      total_pages: 1,
    })
    const user = userEvent.setup()
    renderPage()
    const input = await screen.findByRole('combobox', {
      name: 'Целевой склад (необязательно)',
    })
    await waitFor(() => expect(input).toHaveValue('Новый склад'))
    await user.click(input)

    const options = await screen.findAllByRole('option')
    expect(options.map((option) => option.textContent?.trim())).toEqual([
      'Без склада',
      'Новый склад',
      'Другой склад',
    ])
    expect(options[1]).toHaveAttribute('aria-selected', 'true')
  })
})
