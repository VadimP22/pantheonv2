// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, ProjectPageDTO } from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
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

beforeEach(() => {
  useProjectsViewStore.setState({ query: '', page: 1 })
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

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <ProjectsList />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await screen.findByText('Первый проект')
    await user.click(screen.getByRole('button', { name: 'Вперёд ›' }))

    expect(screen.getByText('Первый проект')).toBeInTheDocument()
    expect(screen.queryByText('Загрузка…')).not.toBeInTheDocument()
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 2, pageSize: 6 })

    secondPage.resolve(makePage([makeProject(2, 'Второй проект')], 2, 2))
    await screen.findByText('Второй проект')
  })
})
