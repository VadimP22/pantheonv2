// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { updateAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys, markdownFileKeys } from '../../../shared/api/keys.ts'
import { useUpdateAnnouncement } from './useUpdateAnnouncement.ts'

vi.mock('../../../shared/api/announcements.ts', () => ({
  updateAnnouncement: vi.fn(),
}))

const updateAnnouncementMock = vi.mocked(updateAnnouncement)

function makeUpdated(markdownFileId: number): AnnouncementDTO {
  return {
    id: 5,
    markdown_file_id: markdownFileId,
    title: 'Новое',
    description: 'Описание',
  }
}

beforeEach(() => {
  updateAnnouncementMock.mockResolvedValue(makeUpdated(9))
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function renderUpdateHook() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(() => useUpdateAnnouncement(5), { wrapper })
  return { result, invalidateSpy }
}

describe('useUpdateAnnouncement', () => {
  it('инвалидирует list, detail и старый/новый markdown после обновления', async () => {
    updateAnnouncementMock.mockResolvedValueOnce(makeUpdated(9))
    const { result, invalidateSpy } = renderUpdateHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate(
        {
          input: { title: 'Новое', description: 'Описание', content: '# Текст' },
          previousMarkdownFileId: 8,
        },
        { onSuccess: done },
      )
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(4)
    })
    expect(updateAnnouncementMock).toHaveBeenCalledWith(5, {
      title: 'Новое',
      description: 'Описание',
      content: '# Текст',
    })
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      announcementKeys.list(),
      announcementKeys.detail(5),
      markdownFileKeys.detail(8),
      markdownFileKeys.detail(9),
    ])
  })

  it('не дублирует инвалидацию markdown при совпадении id', async () => {
    updateAnnouncementMock.mockResolvedValueOnce(makeUpdated(8))
    const { result, invalidateSpy } = renderUpdateHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate(
        { input: { title: 'Только заголовок' }, previousMarkdownFileId: 8 },
        { onSuccess: done },
      )
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(3)
    })
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      announcementKeys.list(),
      announcementKeys.detail(5),
      markdownFileKeys.detail(8),
    ])
  })

  it('инвалидирует новый markdown при previousMarkdownFileId <= 0', async () => {
    updateAnnouncementMock.mockResolvedValueOnce(makeUpdated(9))
    const { result, invalidateSpy } = renderUpdateHook()
    const done = vi.fn()

    act(() => {
      result.current.mutate(
        { input: { content: 'Текст' }, previousMarkdownFileId: 0 },
        { onSuccess: done },
      )
    })

    await waitFor(() => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy).toHaveBeenCalledTimes(3)
    })
    expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual([
      announcementKeys.list(),
      announcementKeys.detail(5),
      markdownFileKeys.detail(9),
    ])
  })
})
