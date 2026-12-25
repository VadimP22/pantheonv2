// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, ProjectPageDTO } from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { ProjectsList } from './ProjectsList.tsx'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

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

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function renderList() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <ProjectsList />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  useProjectsViewStore.setState({ query: '', page: 1 })
  listProjectsMock.mockReset()
  listProjectsMock.mockResolvedValue(makePage([], 1, 0))
})

afterEach(cleanup)

describe('ProjectsList', () => {
  it('не показывает загрузку и сохраняет проекты при переходе на следующую страницу', async () => {
    const user = userEvent.setup()
    const secondPage = createDeferred<ProjectPageDTO>()
    listProjectsMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(makePage([makeProject(1, 'Первый проект')], 1, 2))
      }
      return secondPage.promise
    })

    renderList()

    await screen.findByText('Первый проект')
    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))

    expect(screen.getByText('Первый проект')).toBeInTheDocument()
    expect(screen.queryByText('Загрузка…')).not.toBeInTheDocument()
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 2, pageSize: 6 })

    secondPage.resolve(makePage([makeProject(2, 'Второй проект')], 2, 2))
    await screen.findByText('Второй проект')
  })

  it('не показывает пагинатор для пустого списка и сохраняет пустое состояние', async () => {
    renderList()

    expect(await screen.findByText('Нет проектов')).toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: 'Пагинация' })).not.toBeInTheDocument()
    expect(screen.queryByText('1 / 0')).not.toBeInTheDocument()
  })

  it('показывает сообщение об отсутствии результатов поиска без пагинатора', async () => {
    useProjectsViewStore.setState({ query: 'нет такого', page: 1 })
    listProjectsMock.mockResolvedValue(makePage([], 1, 0))
    renderList()

    expect(
      await screen.findByText('Проекты по вашему запросу не найдены'),
    ).toBeInTheDocument()
    expect(listProjectsMock).toHaveBeenCalledWith({
      page: 1,
      pageSize: 6,
      query: 'нет такого',
    })
    expect(screen.queryByRole('navigation', { name: 'Пагинация' })).not.toBeInTheDocument()
  })

  it('не показывает пагинатор для одной страницы и показывает для нескольких', async () => {
    listProjectsMock.mockResolvedValueOnce(
      makePage([makeProject(1, 'Одна страница')], 1, 1),
    )
    const first = renderList()
    await screen.findByText('Одна страница')
    expect(screen.queryByRole('navigation', { name: 'Пагинация' })).not.toBeInTheDocument()
    first.unmount()

    listProjectsMock.mockResolvedValueOnce(
      makePage([makeProject(2, 'Две страницы')], 1, 2),
    )
    renderList()
    await screen.findByText('Две страницы')
    expect(screen.getByRole('navigation', { name: 'Пагинация' })).toBeInTheDocument()
  })

  it('показывает человекочитаемую ошибку 500 и повторяет загрузку по кнопке', async () => {
    listProjectsMock
      .mockRejectedValueOnce(new ApiError('internal error', 500))
      .mockResolvedValueOnce(makePage([makeProject(1, 'Первый проект')], 1, 1))
    const user = userEvent.setup()
    renderList()

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Не удалось загрузить проекты. Попробуйте ещё раз.')
    expect(screen.queryByText(/internal error/)).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByText('Первый проект')).toBeInTheDocument()
    expect(listProjectsMock).toHaveBeenCalledTimes(2)
  })

  it('показывает человекочитаемую ошибку 400 без сырых деталей', async () => {
    listProjectsMock.mockRejectedValueOnce(new ApiError('projects: invalid input', 400))
    renderList()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить проекты: проверьте параметры поиска.',
    )
    expect(document.body).not.toHaveTextContent('projects:')
  })

  it('показывает generic-ошибку без сырых деталей и сохраняет её при повторной ошибке', async () => {
    listProjectsMock
      .mockRejectedValueOnce(new Error('boom'))
      .mockRejectedValueOnce(new ApiError('fail', 500))
    const user = userEvent.setup()
    renderList()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить проекты. Попробуйте ещё раз.',
    )
    expect(document.body).not.toHaveTextContent('boom')

    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    await waitFor(() => {
      expect(listProjectsMock).toHaveBeenCalledTimes(2)
    })
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить проекты. Попробуйте ещё раз.',
    )
  })

  it('исправляет страницу вне диапазона на последнюю доступную', async () => {
    useProjectsViewStore.setState({ query: '', page: 99 })
    listProjectsMock.mockImplementation((params = {}) => {
      if (params.page === 99) return Promise.resolve(makePage([], 99, 2))
      return Promise.resolve(makePage([makeProject(2, 'Второй проект')], 2, 2))
    })
    renderList()

    expect(await screen.findByText('Второй проект')).toBeInTheDocument()
    expect(useProjectsViewStore.getState().page).toBe(2)
    expect(listProjectsMock.mock.calls.map(([params]) => params?.page)).toEqual([99, 2])
  })
})
