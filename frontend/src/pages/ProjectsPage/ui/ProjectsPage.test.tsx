// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, ProjectPageDTO } from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import ProjectsPage from './ProjectsPage.tsx'

vi.mock('../../../shared/api/projects.ts', () => ({
  listProjects: vi.fn(),
}))

const listProjectsMock = vi.mocked(listProjects)

function makeProject(id: number, name: string): ProjectDTO {
  return {
    id,
    name,
    description: '',
    icon_id: 'minecraft:chest',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
    updated_at: '2026-01-01T00:00:00Z',
  }
}

function makePage(items: ProjectDTO[], page: number, totalPages: number): ProjectPageDTO {
  return {
    items,
    total: items.length,
    page,
    page_size: 6,
    total_pages: totalPages,
  }
}

function LocationProbe() {
  const location = useLocation()
  const params = new URLSearchParams(location.search)
  return (
    <span
      data-testid="location"
      data-pathname={location.pathname}
      data-page={params.get('page') ?? ''}
      data-query={params.get('query') ?? ''}
    >
      {location.pathname}
    </span>
  )
}

function TestControls() {
  const navigate = useNavigate()
  return (
    <div>
      <button type="button" onClick={() => navigate(-1)}>Назад</button>
      <button type="button" onClick={() => navigate(1)}>Вперёд</button>
      <button type="button" onClick={() => navigate('/projects?query=бета')}>На бета</button>
      <button type="button" onClick={() => navigate('/projects')}>К проектам</button>
    </div>
  )
}

function renderProjectsPage(initialEntries: string[], initialIndex = initialEntries.length - 1) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={initialEntries} initialIndex={initialIndex}>
        <Routes>
          <Route path="/projects" element={<ProjectsPage />} />
          <Route path="/projects/:id" element={<span>Деталь проекта</span>} />
        </Routes>
        <LocationProbe />
        <TestControls />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

function getLocation() {
  return screen.getByTestId('location')
}

beforeEach(() => {
  useProjectsViewStore.setState({ query: '', page: 1 })
  listProjectsMock.mockReset()
  listProjectsMock.mockResolvedValue(makePage([], 1, 0))
})

afterEach(cleanup)

describe('ProjectsPage URL state', () => {
  it('на deep-link /projects?page=2&query=альфа первый запрос идёт только с page 2 и query альфа', async () => {
    listProjectsMock.mockResolvedValue(makePage([makeProject(7, 'Альфа')], 2, 2))
    renderProjectsPage(['/projects?page=2&query=альфа'])

    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'альфа', page: 2 })
    })
    expect(screen.getByLabelText('Поиск проектов по названию')).toHaveValue('альфа')
    expect(listProjectsMock.mock.calls).toEqual([
      [{ page: 2, pageSize: 6, query: 'альфа' }],
    ])

    await new Promise((resolve) => setTimeout(resolve, 250))
    expect(listProjectsMock.mock.calls).toEqual([
      [{ page: 2, pageSize: 6, query: 'альфа' }],
    ])
    expect(useProjectsViewStore.getState()).toMatchObject({ query: 'альфа', page: 2 })
  })

  it('сбрасывает страницу на 1 и заменяет URL при вводе нового поиска', async () => {
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.query === 'бета') {
        return Promise.resolve(makePage([makeProject(2, 'Бета')], 1, 1))
      }
      return Promise.resolve(makePage([makeProject(1, 'Альфа')], 2, 2))
    })
    const user = userEvent.setup()
    renderProjectsPage(['/projects?page=2&query=альфа'])
    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'альфа', page: 2 })
    })

    const input = screen.getByLabelText('Поиск проектов по названию')
    await user.clear(input)
    await user.type(input, 'бета')

    expect(await screen.findByText('Бета', {}, { timeout: 2000 })).toBeInTheDocument()
    await waitFor(() => {
      expect(listProjectsMock).toHaveBeenCalledWith({
        page: 1,
        pageSize: 6,
        query: 'бета',
      })
    })
    expect(getLocation()).toHaveAttribute('data-query', 'бета')
    expect(getLocation()).toHaveAttribute('data-page', '')
    expect(useProjectsViewStore.getState()).toMatchObject({ query: 'бета', page: 1 })
    const betaCalls = listProjectsMock.mock.calls.filter(([params]) => params?.query === 'бета')
    expect(betaCalls).toHaveLength(1)
  })

  it('обновляет input и URL при Back/Forward между разными query без запроса устаревшего query', async () => {
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.query === 'альфа') {
        return Promise.resolve(makePage([makeProject(1, 'Альфа')], 1, 1))
      }
      if (params.query === 'бета') {
        return Promise.resolve(makePage([makeProject(2, 'Бета')], 1, 1))
      }
      return Promise.resolve(makePage([], 1, 0))
    })
    const user = userEvent.setup()
    renderProjectsPage(['/projects?query=альфа', '/projects?query=бета'], 1)

    expect(await screen.findByText('Бета')).toBeInTheDocument()
    const input = screen.getByLabelText('Поиск проектов по названию')
    expect(input).toHaveValue('бета')
    expect(getLocation()).toHaveAttribute('data-query', 'бета')
    const initialCount = listProjectsMock.mock.calls.length

    await user.click(screen.getByRole('button', { name: 'Назад' }))
    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(input).toHaveValue('альфа')
      expect(getLocation()).toHaveAttribute('data-query', 'альфа')
    })
    await waitFor(() => {
      expect(
        listProjectsMock.mock.calls.slice(initialCount).some(([p]) => p?.query === 'альфа'),
      ).toBe(true)
    })
    await new Promise((resolve) => setTimeout(resolve, 250))
    const backCalls = listProjectsMock.mock.calls.slice(initialCount)
    expect(backCalls.every(([p]) => p?.query === 'альфа')).toBe(true)
    expect(getLocation()).toHaveAttribute('data-query', 'альфа')
    expect(input).toHaveValue('альфа')

    const beforeForward = listProjectsMock.mock.calls.length
    await user.click(screen.getByRole('button', { name: 'Вперёд' }))
    expect(await screen.findByText('Бета')).toBeInTheDocument()
    await waitFor(() => {
      expect(input).toHaveValue('бета')
      expect(getLocation()).toHaveAttribute('data-query', 'бета')
    })
    await waitFor(() => {
      expect(
        listProjectsMock.mock.calls.slice(beforeForward).some(([p]) => p?.query === 'бета'),
      ).toBe(true)
    })
    await new Promise((resolve) => setTimeout(resolve, 250))
    const forwardCalls = listProjectsMock.mock.calls.slice(beforeForward)
    expect(forwardCalls.every(([p]) => p?.query === 'бета')).toBe(true)
    expect(getLocation()).toHaveAttribute('data-query', 'бета')
    expect(input).toHaveValue('бета')
  })

  it('не эмитит осевший старый debounce при внешнем изменении query с A на B', async () => {
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.query === 'альфа') {
        return Promise.resolve(makePage([makeProject(1, 'Альфа')], 1, 1))
      }
      if (params.query === 'бета') {
        return Promise.resolve(makePage([makeProject(2, 'Бета')], 1, 1))
      }
      return Promise.resolve(makePage([], 1, 0))
    })
    const user = userEvent.setup()
    renderProjectsPage(['/projects?query=альфа'])

    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await new Promise((resolve) => setTimeout(resolve, 250))
    const beforeExternal = listProjectsMock.mock.calls.length

    await user.click(screen.getByRole('button', { name: 'На бета' }))
    expect(await screen.findByText('Бета')).toBeInTheDocument()
    await waitFor(() => {
      expect(getLocation()).toHaveAttribute('data-query', 'бета')
      expect(screen.getByLabelText('Поиск проектов по названию')).toHaveValue('бета')
    })
    await waitFor(() => {
      expect(
        listProjectsMock.mock.calls.slice(beforeExternal).some(([p]) => p?.query === 'бета'),
      ).toBe(true)
    })
    await new Promise((resolve) => setTimeout(resolve, 250))
    const afterExternal = listProjectsMock.mock.calls.slice(beforeExternal)
    expect(afterExternal.every(([p]) => p?.query === 'бета')).toBe(true)
    expect(afterExternal.some(([p]) => p?.query === 'альфа')).toBe(false)
    expect(getLocation()).toHaveAttribute('data-query', 'бета')
    expect(screen.getByLabelText('Поиск проектов по названию')).toHaveValue('бета')
  })

  it('нормализует невалидный page без запроса с пустым query', async () => {
    listProjectsMock.mockResolvedValue(makePage([makeProject(1, 'Альфа')], 1, 1))
    renderProjectsPage(['/projects?page=abc&query=альфа'])

    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(getLocation()).toHaveAttribute('data-page', '')
      expect(getLocation()).toHaveAttribute('data-query', 'альфа')
    })
    expect(listProjectsMock.mock.calls).toEqual([
      [{ page: 1, pageSize: 6, query: 'альфа' }],
    ])
  })

  it('заменяет URL на последнюю страницу при page вне диапазона', async () => {
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.page === 99) return Promise.resolve(makePage([], 99, 2))
      return Promise.resolve(makePage([makeProject(2, 'Второй')], 2, 2))
    })
    renderProjectsPage(['/projects?page=99'])

    expect(await screen.findByText('Второй')).toBeInTheDocument()
    await waitFor(() => {
      expect(getLocation()).toHaveAttribute('data-page', '2')
    })
    expect(listProjectsMock.mock.calls.map(([params]) => params?.page)).toEqual([99, 2])
    expect(useProjectsViewStore.getState().page).toBe(2)
  })

  it('сохраняет query и page при PUSH из карточки проекта на голый /projects', async () => {
    listProjectsMock.mockImplementation((params = {}) =>
      Promise.resolve(
        makePage(
          params.page === 2 ? [makeProject(1, 'Альфа')] : [],
          params.page ?? 1,
          params.page === 2 ? 2 : 0,
        ),
      ),
    )
    const user = userEvent.setup()
    renderProjectsPage(['/projects?page=2&query=альфа'])

    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'альфа', page: 2 })
    })

    await user.click(screen.getByRole('button', { name: 'Открыть проект «Альфа»' }))
    expect(await screen.findByText('Деталь проекта')).toBeInTheDocument()
    const beforeReturn = listProjectsMock.mock.calls.length

    await user.click(screen.getByRole('button', { name: 'К проектам' }))
    expect(await screen.findByText('Альфа')).toBeInTheDocument()
    await waitFor(() => {
      expect(getLocation()).toHaveAttribute('data-pathname', '/projects')
      expect(getLocation()).toHaveAttribute('data-page', '2')
      expect(getLocation()).toHaveAttribute('data-query', 'альфа')
    })
    expect(screen.getByLabelText('Поиск проектов по названию')).toHaveValue('альфа')
    await new Promise((resolve) => setTimeout(resolve, 250))
    const returnCalls = listProjectsMock.mock.calls.slice(beforeReturn)
    expect(returnCalls.every(([p]) => p?.page === 2 && p?.query === 'альфа')).toBe(true)
    expect(getLocation()).toHaveAttribute('data-page', '2')
  })

  it('сбрасывает состояние на page 1 при POP на голый /projects', async () => {
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.page === 2) return Promise.resolve(makePage([makeProject(2, 'Второй')], 2, 2))
      return Promise.resolve(makePage([makeProject(1, 'Первый')], 1, 1))
    })
    const user = userEvent.setup()
    renderProjectsPage(['/projects', '/projects?page=2'], 1)

    expect(await screen.findByText('Второй')).toBeInTheDocument()
    await waitFor(() => {
      expect(useProjectsViewStore.getState().page).toBe(2)
    })

    await user.click(screen.getByRole('button', { name: 'Назад' }))
    expect(await screen.findByText('Первый')).toBeInTheDocument()
    await waitFor(() => {
      expect(getLocation()).toHaveAttribute('data-page', '')
      expect(getLocation()).toHaveAttribute('data-query', '')
    })
    expect(screen.getByLabelText('Поиск проектов по названию')).toHaveValue('')
    expect(useProjectsViewStore.getState()).toMatchObject({ query: '', page: 1 })
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 1, pageSize: 6 })

    await new Promise((resolve) => setTimeout(resolve, 250))
    expect(getLocation()).toHaveAttribute('data-page', '')
    expect(useProjectsViewStore.getState()).toMatchObject({ query: '', page: 1 })
  })
})
