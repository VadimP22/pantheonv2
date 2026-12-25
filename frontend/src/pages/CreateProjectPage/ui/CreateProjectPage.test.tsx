// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import { createProject } from '../../../shared/api/projects.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { ApiError } from '../../../shared/api/http.ts'
import CreateProjectPage from './CreateProjectPage.tsx'

vi.mock('../../../shared/api/projects.ts', () => ({
  createProject: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const createProjectMock = vi.mocked(createProject)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

function makeProject(overrides: Partial<ProjectDTO> = {}): ProjectDTO {
  return {
    id: 7,
    name: 'Проект',
    description: '',
    icon_id: 'minecraft:iron',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
    updated_at: '2026-01-01T00:00:00Z',
    version: 'v1',
    ...overrides,
  }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/projects/create']}>
        <Routes>
          <Route path="/projects/create" element={<CreateProjectPage />} />
          <Route path="/projects/:id" element={<span>Обзор проекта</span>} />
          <Route path="/projects" element={<span>Список проектов</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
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

async function fillValidForm(user: User) {
  await user.type(screen.getByLabelText('Название проекта'), '  Проект  ')
  await user.type(screen.getByLabelText('Описание'), '  Описание  ')
  getItemCompletionsMock.mockResolvedValueOnce({
    items: ['minecraft:iron'],
    count: 1,
  })
  await selectItem(user, screen.getByLabelText('Иконка'), 'iron', 'minecraft:iron')
}

beforeEach(() => {
  createProjectMock.mockResolvedValue(makeProject())
  getItemCompletionsMock.mockResolvedValue({ items: [], count: 0 })
})

afterEach(cleanup)

describe('CreateProjectPage', () => {
  it('does not create a project without an icon and shows an inline error', async () => {
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    const user = userEvent.setup()
    renderPage()

    expect(screen.getByLabelText('Описание')).toBeInTheDocument()
    expect(screen.getByLabelText('Приоритет')).toBeInTheDocument()
    await user.type(screen.getByLabelText('Название проекта'), 'Проект')
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    const error = screen.getByRole('alert')
    expect(error).toHaveTextContent('Укажите иконку')
    const iconInput = screen.getByLabelText('Иконка')
    expect(iconInput).toHaveAttribute('aria-invalid', 'true')
    expect(iconInput).toHaveAttribute('aria-describedby', error.id)
    expect(iconInput).toHaveFocus()
    expect(alertMock).not.toHaveBeenCalled()
    expect(createProjectMock).not.toHaveBeenCalled()
  })

  it('creates a project with the selected icon and navigates to its overview', async () => {
    const user = userEvent.setup()
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(
      () => {
        expect(createProjectMock).toHaveBeenCalledWith({
          name: 'Проект',
          description: 'Описание',
          icon_id: 'minecraft:iron',
          priority: 1,
        })
      },
      { timeout: 2000 },
    )
    await waitFor(
      () => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/7')
      },
      { timeout: 2000 },
    )
    expect(await screen.findByText('Обзор проекта')).toBeInTheDocument()
  })

  it('shows an inline error and focuses the name field when the name is empty', async () => {
    const user = userEvent.setup()
    renderPage()

    const nameInput = screen.getByLabelText('Название проекта')
    await user.type(nameInput, '   ')
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    const error = screen.getByText('Название проекта не может быть пустым')
    expect(error).toHaveAttribute('role', 'alert')
    expect(nameInput).toHaveAttribute('aria-invalid', 'true')
    expect(nameInput).toHaveAttribute('aria-describedby', error.id)
    expect(nameInput).toHaveFocus()
    expect(createProjectMock).not.toHaveBeenCalled()
  })

  it('clears the icon error and aria attributes after selecting an icon', async () => {
    const user = userEvent.setup()
    renderPage()
    await user.type(screen.getByLabelText('Название проекта'), 'Проект')
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    const iconInput = screen.getByLabelText('Иконка')
    expect(screen.getByRole('alert')).toHaveTextContent('Укажите иконку')
    getItemCompletionsMock.mockResolvedValueOnce({
      items: ['minecraft:iron'],
      count: 1,
    })
    await selectItem(user, iconInput, 'iron', 'minecraft:iron')

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(iconInput).not.toHaveAttribute('aria-invalid')
    expect(iconInput).not.toHaveAttribute('aria-describedby')
    expect(iconInput).toHaveValue('minecraft:iron')
  })

  it('shows a human-readable error for a 400 create response without raw details', async () => {
    createProjectMock.mockRejectedValueOnce(new ApiError('projects: invalid input', 400))
    const user = userEvent.setup()
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось создать проект: проверьте введённые данные.',
    )
    expect(document.body).not.toHaveTextContent('projects:')
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/create')
  })

  it('shows a generic create error without raw details', async () => {
    createProjectMock.mockRejectedValueOnce(new Error('boom'))
    const user = userEvent.setup()
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось создать проект. Попробуйте ещё раз.',
    )
    expect(document.body).not.toHaveTextContent('boom')
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/create')
  })

  it('falls back to the projects list when the created id is invalid', async () => {
    createProjectMock.mockResolvedValueOnce(makeProject({ id: 0 }))
    const user = userEvent.setup()
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(
      () => {
        expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
      },
      { timeout: 2000 },
    )
    expect(await screen.findByText('Список проектов')).toBeInTheDocument()
  })
})
