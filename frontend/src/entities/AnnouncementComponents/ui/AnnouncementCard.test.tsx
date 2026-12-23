// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import AnnouncementCard from './AnnouncementCard.tsx'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
vi.stubGlobal('ResizeObserver', ResizeObserverStub)

vi.mock('../../../shared/api/markdownFiles.ts', () => ({
  getMarkdownFile: vi.fn(),
}))

const getMarkdownFileMock = vi.mocked(getMarkdownFile)

function makeAnnouncement(overrides: Partial<AnnouncementDTO> = {}): AnnouncementDTO {
  return {
    id: 1,
    markdown_file_id: 2,
    title: 'Новость',
    description: '',
    ...overrides,
  }
}

function renderCard(item: AnnouncementDTO) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <AnnouncementCard item={item} />
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  getMarkdownFileMock.mockResolvedValue({ id: 2, content: '# Из markdown' })
})

afterEach(cleanup)

describe('AnnouncementCard', () => {
  it('отдаёт приоритет непустому description без запроса markdown', () => {
    renderCard(makeAnnouncement({ description: 'Описание', content: '# Контент' }))

    expect(screen.getByText('Описание')).toBeInTheDocument()
    expect(screen.queryByText('# Контент')).not.toBeInTheDocument()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('показывает content из списка без запроса markdown', () => {
    renderCard(makeAnnouncement({ content: '# Текст' }))

    expect(screen.getByText('# Текст')).toBeInTheDocument()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('не запрашивает markdown при пустом content', () => {
    renderCard(makeAnnouncement({ content: '' }))

    expect(screen.getByText('Новость')).toBeInTheDocument()
    expect(screen.queryByText('# Из markdown')).not.toBeInTheDocument()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('использует старый markdown-запрос при отсутствии content', async () => {
    renderCard(makeAnnouncement())

    await screen.findByText('# Из markdown', {}, { timeout: 2000 })
    expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
  })
})
