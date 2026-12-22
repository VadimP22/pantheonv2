// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { listTasks } from '../../../shared/api/tasks.ts'
import ProjectTasksList from './ProjectTasksList.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/tasks.ts', () => ({
  listTasks: vi.fn(),
}))

const listTasksMock = vi.mocked(listTasks)

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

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

describe('ProjectTasksList', () => {
  it('shows a human-readable task loading error without raw details', async () => {
    listTasksMock.mockRejectedValue(new Error('projects: invalid input'))
    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    mountedRoot = root
    mountedContainer = container
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })

    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <ProjectTasksList projectId={42} />
        </QueryClientProvider>,
      )
    })

    await vi.waitFor(
      () => {
        expect(container.textContent).toContain(
          'Не удалось загрузить задачи. Попробуйте обновить страницу.',
        )
      },
      { timeout: 2000 },
    )
    expect(container.textContent).not.toContain('projects:')
  })
})
