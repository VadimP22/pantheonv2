// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deleteAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys, markdownFileKeys } from '../../../shared/api/keys.ts'
import { useDeleteAnnouncement } from './useDeleteAnnouncement.ts'

vi.mock('../../../shared/api/announcements.ts', () => ({
  deleteAnnouncement: vi.fn(),
}))

const deleteAnnouncementMock = vi.mocked(deleteAnnouncement)

beforeEach(() => {
  deleteAnnouncementMock.mockResolvedValue(undefined)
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
  const { result } = renderHook(() => useDeleteAnnouncement(), { wrapper })
  return { result, invalidateSpy }
}

describe('useDeleteAnnouncement', () => {
  it('инвалидирует list, detail и markdown detail после удаления', async () => {
    const { result, invalidateSpy } = renderDeleteHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate({ id: 5, markdownFileId: 8 }, { onSuccess: done })
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(3)
    })
    expect(deleteAnnouncementMock).toHaveBeenCalledWith(5)
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      announcementKeys.list(),
      announcementKeys.detail(5),
      markdownFileKeys.detail(8),
    ])
  })

  it('не инвалидирует markdown при markdownFileId <= 0', async () => {
    const { result, invalidateSpy } = renderDeleteHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate({ id: 5, markdownFileId: 0 }, { onSuccess: done })
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(2)
    })
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      announcementKeys.list(),
      announcementKeys.detail(5),
    ])
  })
})
