// @vitest-environment jsdom

import { Profiler } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { deleteProject, getProject } from '../../../shared/api/projects.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import ProjectOverviewPage from './ProjectOverviewPage.tsx'

vi.mock('../../../shared/api/projects.ts', () => ({
  getProject: vi.fn(),
  deleteProject: vi.fn(),
}))

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
}))

const getProjectMock = vi.mocked(getProject)
const deleteProjectMock = vi.mocked(deleteProject)
const listTasksMock = vi.mocked(listTasks)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderOverview(path = '/projects/42', onRender?: () => void) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route
            path="projects/:id"
            element={
              <Profiler id="project-overview" onRender={() => onRender?.()}>
                <ProjectOverviewPage />
              </Profiler>
            }
          />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

const project: ProjectDTO = {
  id: 42,
  name: 'Северный аванпост',
  description: 'Поселение у горы',
  icon_id: 'minecraft:chest',
  priority: 2,
  task_count: 0,
  progress_percent: 0,
  updated_at: '2026-01-01T00:00:00Z',
}

const emptyTasks: TaskPageDTO = {
  items: [],
  total: 0,
  total_all: 0,
  total_mine: 0,
  page: 1,
  page_size: 100,
  total_pages: 0,
}

beforeEach(() => {
  getProjectMock.mockResolvedValue(project)
  deleteProjectMock.mockResolvedValue(undefined)
  listTasksMock.mockResolvedValue(emptyTasks)
  useProjectsViewStore.setState({ query: '', page: 1 })
})

afterEach(() => {
  cleanup()
  useProjectsViewStore.setState({ query: '', page: 1 })
})

describe('ProjectOverviewPage edit navigation', () => {
  it('navigates to the edit page when "Редактировать" is clicked', async () => {
    const user = userEvent.setup()
    renderOverview()

    expect(
      await screen.findByRole('heading', { name: 'Северный аванпост' }),
    ).toBeInTheDocument()
    const editButton = screen.getByRole('button', { name: 'Редактировать' })
    expect(editButton).toBeInTheDocument()

    await user.click(editButton)

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42/edit')
    })
  })

  it('shows a human-readable not found error without raw sentinel text', async () => {
    getProjectMock.mockRejectedValue(new Error('projects: not found'))
    renderOverview('/projects/9999')

    expect(await screen.findByText('Проект не найден.')).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('projects:')
    expect(screen.getByRole('button', { name: 'Редактировать' })).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о проекте' }),
    ).not.toBeInTheDocument()
  })

  it('shows a generic human-readable project load error without raw details', async () => {
    getProjectMock.mockRejectedValue(new Error('boom'))
    renderOverview('/projects/9999')

    expect(
      await screen.findByText(
        'Не удалось загрузить проект. Попробуйте обновить страницу.',
      ),
    ).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent('boom')
    expect(screen.getByRole('button', { name: 'Редактировать' })).toBeDisabled()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о проекте' }),
    ).not.toBeInTheDocument()
  })

  it('disables edit navigation for an invalid project id', () => {
    renderOverview('/projects/abc')

    expect(screen.getByText('Некорректный идентификатор проекта.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Редактировать' })).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
    expect(getProjectMock).not.toHaveBeenCalled()
    expect(listTasksMock).not.toHaveBeenCalled()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о проекте' }),
    ).not.toBeInTheDocument()
  })

  for (const rawId of ['042', '999999999999999999999']) {
    it(`disables edit navigation without loading for non-canonical id ${rawId}`, () => {
      renderOverview(`/projects/${rawId}`)

      expect(screen.getByText('Некорректный идентификатор проекта.')).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Редактировать' })).toBeDisabled()
      expect(getProjectMock).not.toHaveBeenCalled()
      expect(listTasksMock).not.toHaveBeenCalled()
      expect(
        screen.queryByRole('complementary', { name: 'Сведения о проекте' }),
      ).not.toBeInTheDocument()
    })
  }

  it('disables edit navigation while the project is loading', () => {
    getProjectMock.mockImplementation(() => new Promise<ProjectDTO>(() => {}))
    renderOverview('/projects/42')

    expect(screen.getByText('Загрузка данных проекта…')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Редактировать' })).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
    expect(getProjectMock).toHaveBeenCalledWith(42)
  })

  it('показывает единственную вкладку и не перерисовывает страницу при клике по ней', async () => {
    const onRender = vi.fn()
    const user = userEvent.setup()
    renderOverview('/projects/42', onRender)

    expect(
      await screen.findByRole('heading', { name: 'Северный аванпост' }),
    ).toBeInTheDocument()
    expect(await screen.findByText('У проекта пока нет задач')).toBeInTheDocument()

    const activeTabs = screen.getAllByRole('button', { pressed: true })
    expect(activeTabs).toHaveLength(1)
    expect(screen.queryAllByRole('button', { pressed: false })).toHaveLength(0)
    const tab = activeTabs[0]
    expect(tab).toHaveTextContent('Задачи')
    expect(tab).toHaveTextContent('0')

    onRender.mockClear()
    if (tab != null) await user.click(tab)
    expect(onRender).not.toHaveBeenCalled()
  })

  it('показывает информационный сайдбар проекта', async () => {
    getProjectMock.mockResolvedValue({
      ...project,
      priority: 3,
      progress_percent: 75,
      task_count: 4,
      description: 'Поселение у горы',
      updated_at: new Date(2025, 0, 5, 12, 0, 0).toISOString(),
    })
    renderOverview('/projects/42')

    const aside = await screen.findByRole('complementary', {
      name: 'Сведения о проекте',
    })
    expect(within(aside).getByText('Высокий')).toBeInTheDocument()
    expect(within(aside).getByText('Поселение у горы')).toBeInTheDocument()
    expect(within(aside).getByText('75%')).toBeInTheDocument()
    expect(within(aside).getByText('Задач')).toBeInTheDocument()
    expect(within(aside).getByText('4')).toBeInTheDocument()
    expect(within(aside).getByText('изменено 05.01.2025')).toBeInTheDocument()
    expect(within(aside).getByRole('progressbar')).toBeInTheDocument()
  })

  it('показывает заглушки для пустых и невалидных полей проекта', async () => {
    getProjectMock.mockResolvedValue({
      ...project,
      description: '',
      priority: 0,
      progress_percent: Number.NaN,
      task_count: Number.NaN,
      updated_at: 'not-a-date',
    })
    renderOverview('/projects/42')

    const aside = await screen.findByRole('complementary', {
      name: 'Сведения о проекте',
    })
    expect(within(aside).getByText('Описание не задано.')).toBeInTheDocument()
    expect(within(aside).getByText('Приоритет не указан')).toBeInTheDocument()
    expect(within(aside).getByText('Дата обновления не указана')).toBeInTheDocument()
    expect(within(aside).getAllByText('—').length).toBeGreaterThan(0)
    expect(within(aside).queryByRole('progressbar')).not.toBeInTheDocument()
    expect(aside).not.toHaveTextContent('NaN')
    expect(aside).not.toHaveTextContent('Invalid Date')
  })

  it('не показывает сайдбар до загрузки данных проекта', () => {
    getProjectMock.mockImplementation(() => new Promise<ProjectDTO>(() => {}))
    renderOverview('/projects/42')

    expect(screen.getByText('Загрузка данных проекта…')).toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о проекте' }),
    ).not.toBeInTheDocument()
  })
})

describe('ProjectOverviewPage deletion', () => {
  it('удаляет проект после подтверждения, сбрасывает страницу и переходит к списку', async () => {
    useProjectsViewStore.setState({ query: 'пост', page: 3 })
    const user = userEvent.setup()
    renderOverview()

    const trigger = await screen.findByRole('button', { name: 'Удалить' })
    await user.click(trigger)
    const dialog = await screen.findByRole('dialog', { name: 'Удалить проект?' })
    expect(
      within(dialog).getByText('Удалить проект «Северный аванпост»? Проект будет скрыт из списков.'),
    ).toBeInTheDocument()
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteProjectMock).toHaveBeenCalledWith(42)
      expect(screen.getByTestId('pathname')).toHaveTextContent('/projects')
    })
    expect(useProjectsViewStore.getState().page).toBe(1)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('показывает ошибку удаления проекта и оставляет диалог открытым', async () => {
    deleteProjectMock.mockRejectedValueOnce(new ApiError('boom', 409))
    const user = userEvent.setup()
    renderOverview()

    await user.click(await screen.findByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog', { name: 'Удалить проект?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(within(dialog).getByRole('alert')).toHaveTextContent(
        'Не удалось удалить проект. Попробуйте ещё раз.',
      )
    })
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/projects/42')
  })
})
