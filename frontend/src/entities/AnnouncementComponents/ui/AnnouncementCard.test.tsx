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
  it('показывает описание буквальным текстом и тело как Markdown без запроса markdown', () => {
    const { container } = renderCard(
      makeAnnouncement({
        description: 'Описание с **Жирным**',
        content: '# Контент\n\n**Жирный**\n\n- пункт',
      }),
    )
    expect(container.textContent).toContain('Описание с **Жирным**')
    const description = container.querySelector('p')
    expect(description?.textContent).toBe('Описание с **Жирным**')
    expect(description?.querySelector('strong')).toBeNull()
    expect(container.querySelector('h1')?.textContent).toBe('Контент')
    const strongElements = container.querySelectorAll('strong')
    expect(strongElements.length).toBe(1)
    expect(strongElements[0]?.textContent).toBe('Жирный')
    expect(container.querySelector('ul li')?.textContent).toBe('пункт')
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('показывает только тело при пустом описании', () => {
    const { container } = renderCard(makeAnnouncement({ description: '   ', content: '# Текст' }))
    expect(container.querySelector('h1')?.textContent).toBe('Текст')
    expect(container.querySelectorAll('p').length).toBe(0)
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('не запрашивает markdown при пустом content и показывает описание', () => {
    const { container } = renderCard(makeAnnouncement({ description: 'Описание', content: '' }))
    expect(container.textContent).toContain('Описание')
    expect(container.textContent).not.toContain('Из markdown')
    expect(container.querySelector('h1')).toBeNull()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('загружает markdown при отсутствии content даже с описанием', async () => {
    const { container } = renderCard(makeAnnouncement({ description: 'Описание без разметки' }))
    expect(container.textContent).toContain('Описание без разметки')
    await vi.waitFor(
      () => {
        expect(container.querySelector('h1')?.textContent).toBe('Из markdown')
      },
      { timeout: 2000 },
    )
    expect(container.textContent).toContain('Описание без разметки')
    expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
  })

  it('не запрашивает markdown при markdown_file_id <= 0 и отсутствии content', () => {
    const { container } = renderCard(
      makeAnnouncement({ markdown_file_id: 0, description: 'Описание' }),
    )
    expect(container.textContent).toContain('Описание')
    expect(container.textContent).not.toContain('Из markdown')
    expect(container.querySelector('h1')).toBeNull()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('сохраняет заголовок и описание при ошибке загрузки markdown', async () => {
    getMarkdownFileMock.mockRejectedValueOnce(new Error('Сбой загрузки'))
    const { container } = renderCard(makeAnnouncement({ description: 'Описание без тела' }))
    await vi.waitFor(() => {
      expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
    })
    await act(async () => {
      await Promise.resolve()
    })
    expect(container.textContent).toContain('Новость')
    expect(container.textContent).toContain('Описание без тела')
    expect(container.querySelector('h1')).toBeNull()
  })

  it('не создаёт DOM-элементы из сырого HTML в теле объявления', () => {
    const { container } = renderCard(
      makeAnnouncement({
        content:
          '<script>window.__cardXss = true</script>\n\n<img src="x" onerror="window.__cardXss = true">\n\n<b>не тег</b>\n\n# Безопасно',
      }),
    )
    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    expect((window as unknown as { __cardXss?: boolean }).__cardXss).toBeUndefined()
    expect(container.querySelector('h1')?.textContent).toBe('Безопасно')
  })
})
