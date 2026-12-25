// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deleteProject } from '../../../shared/api/projects.ts'
import { globalSearchKeys, projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { useDeleteProject } from './useDeleteProject.ts'

vi.mock('../../../shared/api/projects.ts', () => ({
  deleteProject: vi.fn(),
}))

const deleteProjectMock = vi.mocked(deleteProject)

beforeEach(() => {
  deleteProjectMock.mockResolvedValue(undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function renderDeleteHook() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(() => useDeleteProject(), { wrapper })
  return { result, invalidateSpy }
}

describe('useDeleteProject', () => {
  it('удаляет проект и инвалидирует проекты, задачи и глобальный поиск', async () => {
    const { result, invalidateSpy } = renderDeleteHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate(42, { onSuccess: done })
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(10)
    })
    expect(deleteProjectMock).toHaveBeenCalledWith(42)
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      projectKeys.lists(),
      projectKeys.details(),
      projectKeys.taskLink(),
      projectKeys.editPage(),
      taskKeys.lists(),
      taskKeys.details(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      globalSearchKeys.all,
    ])
  })
})
