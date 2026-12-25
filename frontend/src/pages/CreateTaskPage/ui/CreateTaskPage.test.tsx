// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { createTask } from '../../../shared/api/tasks.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import { ApiError } from '../../../shared/api/http.ts'
import CreateTaskPage from './CreateTaskPage.tsx'

vi.mock('../../../shared/api/tasks.ts', () => ({
  createTask: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

vi.mock('../../../shared/api/projects.ts', () => ({
  listProjects: vi.fn(),
}))

vi.mock('../../../shared/api/stockpile.ts', () => ({
  listStockpiles: vi.fn(),
}))

vi.mock('../../../shared/api/globalSearch.ts', () => ({
  searchGlobal: vi.fn().mockResolvedValue({ sections: [] }),
}))

const createTaskMock = vi.mocked(createTask)
const getItemCompletionsMock = vi.mocked(getItemCompletions)
const listProjectsMock = vi.mocked(listProjects)
const listStockpilesMock = vi.mocked(listStockpiles)

function makeTask(overrides: Partial<TaskDTO> = {}): TaskDTO {
  return {
    id: 5,
    name: 'Проверка',
    description: '',
    icon_item_name: 'minecraft:barrier',
    is_checkbox: true,
    done: false,
    deleted: false,
    item_id: '',
    item_count: 0,
    target_item_count: 0,
    ...overrides,
  }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const user = userEvent.setup()
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/tasks/create']}>
        <Routes>
          <Route path="/tasks/create" element={<CreateTaskPage />} />
          <Route path="/tasks" element={<span data-testid="tasks-route">{'Список задач'}</span>} />
          <Route path="/tasks/:id" element={<span data-testid="task-route">{'Задача'}</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { ...result, user, queryClient }
}

async function selectStockpile(user: ReturnType<typeof userEvent.setup>) {
  const input = screen.getByRole('combobox', { name: 'Целевой склад' })
  await user.click(input)
  const option = await screen.findByRole('option', { name: 'Главный склад' })
  fireEvent.pointerDown(option)
}

async function fillCheckboxIcon(
  user: ReturnType<typeof userEvent.setup>,
  iconId = 'minecraft:barrier',
  query = 'barrier',
) {
  const input = screen.getByPlaceholderText('minecraft:barrier')
  await user.type(input, query)
  const option = await screen.findByRole('option', { name: new RegExp(iconId) })
  fireEvent.pointerDown(option)
  return input
}

beforeEach(() => {
  vi.clearAllMocks()
  window.alert = vi.fn()
  createTaskMock.mockResolvedValue(makeTask())
  getItemCompletionsMock.mockImplementation(async ({ query }) => {
    if (query === 'barrier') {
      return { items: ['minecraft:barrier'], count: 1 }
    }
    return { items: [query], count: 1 }
  })
  listProjectsMock.mockResolvedValue({
    items: [],
    total: 0,
    page: 1,
    page_size: 100,
    total_pages: 0,
  })
  listStockpilesMock.mockResolvedValue({
    items: [
      {
        id: 7,
        name: 'Главный склад',
        dimension: 'overworld',
        icon_name: 'minecraft:chest',
        x: 0,
        y: 64,
        z: 0,
        updated_at: '2026-01-01T00:00:00Z',
        item_count: 0,
        item_type_count: 0,
      },
    ],
    total: 1,
    page: 1,
    page_size: 100,
    total_pages: 1,
  })
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('CreateTaskPage', () => {
  it('связывает подписи, id и группу типа задачи с полями', async () => {
    renderPage()

    expect(screen.getByLabelText('Название задачи')).toHaveAttribute('id', 'create-task-name')
    expect(screen.getByLabelText('Описание')).toHaveAttribute('id', 'create-task-description')
    expect(screen.getByLabelText('Текущее количество')).toHaveAttribute(
      'id',
      'create-task-item-count',
    )
    expect(screen.getByLabelText('Целевое количество')).toHaveAttribute(
      'id',
      'create-task-target-count',
    )
    expect(screen.getByRole('group', { name: 'Тип задачи' })).toBeInTheDocument()
    const itemInput = screen.getByPlaceholderText('minecraft:iron_ingot')
    await waitFor(() => {
      expect(itemInput).toHaveAttribute('id', 'create-task-item')
      expect(itemInput).toHaveAttribute('aria-label', 'ID предмета')
    })
  })

  it('не создаёт checkbox-задачу без иконки, показывает inline-ошибку и фокусирует поле', async () => {
    const { user } = renderPage()

    await user.click(screen.getByRole('button', { name: 'Чекбокс' }))
    await user.type(screen.getByLabelText('Название задачи'), 'Проверка')
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    const alerts = await screen.findAllByRole('alert')
    expect(alerts.some((alert) => alert.textContent?.includes('Укажите иконку (item name).'))).toBe(true)
    expect(window.alert).not.toHaveBeenCalled()
    expect(createTaskMock).not.toHaveBeenCalled()
    expect(getItemCompletionsMock).not.toHaveBeenCalled()
    const iconInput = screen.getByPlaceholderText('minecraft:barrier')
    await waitFor(() => expect(iconInput).toHaveFocus())
    expect(iconInput).toHaveAttribute('aria-invalid', 'true')
  })

  it('создаёт checkbox-задачу с выбранной иконкой и переходит на созданную задачу', async () => {
    const { user } = renderPage()

    await user.click(screen.getByRole('button', { name: 'Чекбокс' }))
    await user.type(screen.getByLabelText('Название задачи'), 'Проверка')
    await fillCheckboxIcon(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(() => {
      expect(createTaskMock).toHaveBeenCalledWith({
        name: 'Проверка',
        description: '',
        icon_item_name: 'minecraft:barrier',
        is_checkbox: true,
        item_id: '',
        item_count: 0,
        target_item_count: 0,
        stockpile_id: undefined,
        project_id: undefined,
      })
      expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks/5')
    })
    expect(getItemCompletionsMock).toHaveBeenCalledWith({
      query: 'minecraft:barrier',
      limit: 100,
    })
  })

  it('показывает field-level ошибки пустой ресурсной формы и не отправляет запрос', async () => {
    const { user } = renderPage()
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByText('Укажите название задачи.')).toBeInTheDocument()
    expect(screen.getByText('Укажите ID предмета.')).toBeInTheDocument()
    expect(screen.getByText('Выберите склад для ресурсной задачи')).toBeInTheDocument()
    const nameInput = screen.getByLabelText('Название задачи')
    await waitFor(() => expect(nameInput).toHaveFocus())
    expect(nameInput).toHaveAttribute('aria-invalid', 'true')
    expect(createTaskMock).not.toHaveBeenCalled()
    expect(window.alert).not.toHaveBeenCalled()
  })

  it('отклоняет неизвестный предмет, прочитанный из ItemPicker на submit', async () => {
    getItemCompletionsMock.mockImplementation(async ({ query }) => ({
      items: query === 'minecraft:nope' ? [] : [query],
      count: query === 'minecraft:nope' ? 0 : 1,
    }))
    const { user, container } = renderPage()

    await user.type(screen.getByLabelText('Название задачи'), 'Задача')
    await selectStockpile(user)
    const itemInput = screen.getByPlaceholderText('minecraft:iron_ingot')
    await user.type(itemInput, 'minecraft:nope')
    fireEvent.submit(container.querySelector('form') as HTMLFormElement)

    expect(await screen.findByText('Предмет не найден.')).toBeInTheDocument()
    expect(itemInput).toHaveAttribute('aria-invalid', 'true')
    await waitFor(() => expect(itemInput).toHaveFocus())
    expect(createTaskMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку проверки предмета при сетевом сбое и не отправляет запрос', async () => {
    getItemCompletionsMock.mockRejectedValueOnce(new Error('network'))
    const { user, container } = renderPage()

    await user.type(screen.getByLabelText('Название задачи'), 'Задача')
    await selectStockpile(user)
    await user.type(screen.getByPlaceholderText('minecraft:iron_ingot'), 'minecraft:stick')
    fireEvent.submit(container.querySelector('form') as HTMLFormElement)

    expect(
      await screen.findByText('Не удалось проверить предмет. Попробуйте ещё раз.'),
    ).toBeInTheDocument()
    expect(createTaskMock).not.toHaveBeenCalled()
  })

  it('создаёт ресурсную задачу с пустыми количествами как 0', async () => {
    const { user, container } = renderPage()

    await user.type(screen.getByLabelText('Название задачи'), 'Собрать')
    await user.type(screen.getByLabelText('Описание'), 'Описание')
    await selectStockpile(user)
    await user.type(screen.getByPlaceholderText('minecraft:iron_ingot'), 'minecraft:stick')
    fireEvent.submit(container.querySelector('form') as HTMLFormElement)

    await waitFor(() => {
      expect(createTaskMock).toHaveBeenCalledWith({
        name: 'Собрать',
        description: 'Описание',
        icon_item_name: '',
        is_checkbox: false,
        item_id: 'minecraft:stick',
        item_count: 0,
        target_item_count: 0,
        stockpile_id: 7,
        project_id: undefined,
      })
    })
  })

  it('валидирует количества до 1 000 000 000', async () => {
    const { user, container } = renderPage()

    await user.type(screen.getByLabelText('Название задачи'), 'Собрать')
    await selectStockpile(user)
    await user.type(screen.getByPlaceholderText('minecraft:iron_ingot'), 'minecraft:stick')
    const numbers = screen.getAllByRole('spinbutton') as HTMLInputElement[]
    fireEvent.change(numbers[0], { target: { value: '-1' } })
    fireEvent.change(numbers[1], { target: { value: '1000000001' } })
    fireEvent.submit(container.querySelector('form') as HTMLFormElement)

    expect(await screen.findAllByText('Количество должно быть целым числом от 0 до 1 000 000 000.')).toHaveLength(2)
    expect(createTaskMock).not.toHaveBeenCalled()
  })

  it('при невалидном id в ответе возвращается к списку задач', async () => {
    createTaskMock.mockResolvedValueOnce(makeTask({ id: 0 }))
    const { user } = renderPage()

    await user.click(screen.getByRole('button', { name: 'Чекбокс' }))
    await user.type(screen.getByLabelText('Название задачи'), 'Проверка')
    await fillCheckboxIcon(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks')
    })
  })

  it('показывает friendly-ошибку сервера', async () => {
    createTaskMock.mockRejectedValueOnce(new ApiError('Некорректные данные задачи', 400))
    const { user } = renderPage()

    await user.click(screen.getByRole('button', { name: 'Чекбокс' }))
    await user.type(screen.getByLabelText('Название задачи'), 'Проверка')
    await fillCheckboxIcon(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(
      await screen.findByText('Проверьте правильность заполнения полей задачи.'),
    ).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks/create')
  })
})
