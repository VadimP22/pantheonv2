// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import AnnouncementCard from './AnnouncementCard.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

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
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  act(() => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <AnnouncementCard item={item} />
      </QueryClientProvider>,
    )
  })
  mountedRoot = root
  mountedContainer = container
  return { container }
}

beforeEach(() => {
  getMarkdownFileMock.mockResolvedValue({ id: 2, content: '# Из markdown' })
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

describe('AnnouncementCard', () => {
  it('отдаёт приоритет непустому description без запроса markdown', () => {
    const { container } = renderCard(
      makeAnnouncement({ description: 'Описание', content: '# Контент' }),
    )
    expect(container.textContent).toContain('Описание')
    expect(container.textContent).not.toContain('# Контент')
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('показывает content из списка без запроса markdown', () => {
    const { container } = renderCard(makeAnnouncement({ content: '# Текст' }))
    expect(container.textContent).toContain('# Текст')
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('не запрашивает markdown при пустом content', () => {
    const { container } = renderCard(makeAnnouncement({ content: '' }))
    expect(container.textContent).toContain('Новость')
    expect(container.textContent).not.toContain('# Из markdown')
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('использует старый markdown-запрос при отсутствии content', async () => {
    const { container } = renderCard(makeAnnouncement())
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain('# Из markdown')
      },
      { timeout: 2000 },
    )
    expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
  })
})
