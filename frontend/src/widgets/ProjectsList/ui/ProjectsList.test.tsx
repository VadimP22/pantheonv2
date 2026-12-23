// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ProjectDTO, ProjectPageDTO } from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { ProjectsList } from './ProjectsList.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

function getButtonByText(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
    (button) => button.textContent?.trim() === text,
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  useProjectsViewStore.setState({ query: '', page: 1 })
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

describe('ProjectsList', () => {
  it('не показывает загрузку и сохраняет проекты при переходе на следующую страницу', async () => {
    const secondPage = createDeferred<ProjectPageDTO>()
    listProjectsMock.mockImplementation((params = {}) => {
      if ((params.page ?? 1) === 1) {
        return Promise.resolve(makePage([makeProject(1, 'Первый проект')], 1, 2))
      }
      return secondPage.promise
    })

    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>
            <ProjectsList />
          </MemoryRouter>
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    await vi.waitFor(() => {
      expect(container.textContent).toContain('Первый проект')
    })

    act(() => {
      getButtonByText(container, 'Вперёд ›')?.click()
    })

    expect(container.textContent).toContain('Первый проект')
    expect(container.textContent).not.toContain('Загрузка…')
    expect(listProjectsMock).toHaveBeenCalledWith({ page: 2, pageSize: 6 })

    await act(async () => {
      secondPage.resolve(makePage([makeProject(2, 'Второй проект')], 2, 2))
      await secondPage.promise
    })
    await vi.waitFor(() => {
      expect(container.textContent).toContain('Второй проект')
    })
  })
})
