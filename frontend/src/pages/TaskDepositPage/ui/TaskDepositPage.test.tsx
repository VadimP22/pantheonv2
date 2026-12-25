// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { depositTask, getTask } from '../../../shared/api/tasks.ts'
import { ApiError } from '../../../shared/api/http.ts'
import TaskDepositPage from './TaskDepositPage.tsx'

vi.mock('../../../shared/api/tasks.ts', () => ({
  getTask: vi.fn(),
  depositTask: vi.fn(),
}))

const getTaskMock = vi.mocked(getTask)
const depositTaskMock = vi.mocked(depositTask)

function makeTask(overrides: Partial<TaskDTO> & { id: number; name: string }): TaskDTO {
  return {
    description: '',
    icon_item_name: 'minecraft:stick',
    is_checkbox: false,
    done: false,
    deleted: false,
    item_id: 'minecraft:stick',
    item_count: 0,
    target_item_count: 10,
    stockpile_id: 1,
    stockpile_name: 'Основной склад',
    ...overrides,
  }
}

function renderPage(path = '/tasks/3/deposit') {
  const user = userEvent.setup()
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="tasks" element={<span data-testid="tasks-route">{'tasks'}</span>} />
          <Route path="tasks/:id/deposit" element={<TaskDepositPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { user, queryClient }
}

beforeEach(() => {
  vi.clearAllMocks()
  getTaskMock.mockResolvedValue(makeTask({ id: 3, name: 'Собрать уголь' }))
  depositTaskMock.mockResolvedValue(makeTask({ id: 3, name: 'Собрать уголь' }))
})

afterEach(cleanup)

describe('TaskDepositPage', () => {
  it.each(['0', '-1', '', 'abc', '1.9', '1e3', '1000000001'])(
    'не отправляет невалидное количество %s',
    async (value) => {
      const { user } = renderPage()
      const input = await screen.findByLabelText('Количество')
      const submit = screen.getByRole('button', { name: 'Внести' })

      await user.clear(input)
      if (value !== '') {
        await user.type(input, value)
      }

      expect(submit).toBeDisabled()
      expect(input).toHaveAttribute('aria-invalid', 'true')
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Количество должно быть целым числом от 1 до 1 000 000 000.',
      )
      await user.click(submit)
      expect(depositTaskMock).not.toHaveBeenCalled()
    },
  )

  it('отправляет строго целое количество и переходит к списку задач', async () => {
    const { user } = renderPage()
    const input = await screen.findByLabelText('Количество')
    const submit = screen.getByRole('button', { name: 'Внести' })

    await user.clear(input)
    await user.type(input, '05')
    expect(submit).toBeEnabled()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    await user.click(submit)
    await waitFor(() => {
      expect(depositTaskMock).toHaveBeenCalledWith(3, { count: 5 })
      expect(screen.getByTestId('tasks-route')).toBeInTheDocument()
    })
  })

  it('показывает терминальное состояние для checkbox-задачи без формы и submit', async () => {
    getTaskMock.mockResolvedValueOnce(
      makeTask({ id: 4, name: 'Чекбокс', is_checkbox: true, stockpile_id: undefined }),
    )
    renderPage('/tasks/4/deposit')

    expect(
      await screen.findByText('Это задача-чекбокс, внесение ресурсов недоступно.'),
    ).toBeInTheDocument()
    expect(screen.queryByRole('form')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
    expect(depositTaskMock).not.toHaveBeenCalled()
  })

  it('показывает терминальное состояние для ресурсной задачи без склада', async () => {
    getTaskMock.mockResolvedValueOnce(
      makeTask({ id: 5, name: 'Без склада', stockpile_id: undefined }),
    )
    renderPage('/tasks/5/deposit')

    expect(
      await screen.findByText(
        'У задачи не задан целевой склад — внесение ресурсов недоступно.',
      ),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
    expect(depositTaskMock).not.toHaveBeenCalled()
  })

  it('показывает ошибку 404 вместо бесконечной загрузки и не отправляет форму', async () => {
    getTaskMock.mockRejectedValueOnce(new ApiError('Задача не найдена', 404))
    const { user } = renderPage('/tasks/999/deposit')

    const submit = screen.getByRole('button', { name: 'Внести' })
    expect(submit).toBeDisabled()
    expect(await screen.findByText('Задача не найдена. Возможно, она была удалена.')).toBeInTheDocument()
    expect(screen.queryByText('Загрузка данных задачи…')).not.toBeInTheDocument()
    expect(screen.queryByRole('form')).not.toBeInTheDocument()
    await user.click(submit)
    expect(depositTaskMock).not.toHaveBeenCalled()
  })

  it('показывает friendly-ошибку загрузки для прочих ошибок', async () => {
    getTaskMock.mockRejectedValueOnce(new Error('boom'))
    renderPage('/tasks/3/deposit')

    expect(
      await screen.findByText('Не удалось загрузить задачу. Попробуйте ещё раз.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Внести' })).toBeDisabled()
    expect(depositTaskMock).not.toHaveBeenCalled()
  })

  it.each(['abc', '1.5', '0', '-1'])(
    'обрабатывает невалидный id %s без запроса задачи',
    async (rawId) => {
      renderPage(`/tasks/${rawId}/deposit`)

      expect(
        await screen.findByText('Некорректный идентификатор задачи.'),
      ).toBeInTheDocument()
      expect(getTaskMock).not.toHaveBeenCalled()
      expect(screen.getByRole('button', { name: 'Внести' })).toBeDisabled()
      expect(depositTaskMock).not.toHaveBeenCalled()
    },
  )

  it('показывает friendly-ошибку мутации', async () => {
    depositTaskMock.mockRejectedValueOnce(new ApiError('bad', 400))
    const { user } = renderPage()
    const submit = screen.getByRole('button', { name: 'Внести' })

    await user.click(submit)
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Проверьте количество и попробуйте ещё раз.',
      )
    })
    expect(screen.getByLabelText('Количество')).toHaveValue(1)
  })
})
