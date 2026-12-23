// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import { markdownFileKeys } from '../../../shared/api/keys.ts'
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
  const view = render(
    <QueryClientProvider client={queryClient}>
      <AnnouncementCard item={item} />
    </QueryClientProvider>,
  )
  return { ...view, queryClient }
}

beforeEach(() => {
  getMarkdownFileMock.mockResolvedValue({ id: 2, content: '# Из markdown' })
})

afterEach(cleanup)

describe('AnnouncementCard', () => {
  it('показывает описание буквальным текстом и тело как Markdown без запроса markdown', () => {
    const { container } = renderCard(
      makeAnnouncement({
        description: 'Описание с **Жирным**',
        content: '# Контент\n\n**Жирный**\n\n- пункт',
      }),
    )

    const description = screen.getByText('Описание с **Жирным**')
    expect(description).toBeInTheDocument()
    expect(description.tagName).toBe('P')
    expect(description).toHaveTextContent('Описание с **Жирным**')
    expect(within(description).queryByText('Жирным')).not.toBeInTheDocument()
    expect(description.querySelector('strong')).toBeNull()
    expect(screen.getByRole('heading', { level: 1, name: 'Контент' })).toBeInTheDocument()
    const strongElements = container.querySelectorAll('strong')
    expect(strongElements).toHaveLength(1)
    expect(strongElements[0]).toHaveTextContent('Жирный')
    expect(screen.getByRole('listitem')).toHaveTextContent('пункт')
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('показывает только тело при пустом описании', () => {
    const { container } = renderCard(
      makeAnnouncement({ description: '   ', content: '# Текст' }),
    )

    expect(screen.getByRole('heading', { level: 1, name: 'Текст' })).toBeInTheDocument()
    expect(container.querySelectorAll('p')).toHaveLength(0)
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('не запрашивает markdown при пустом content и показывает описание', () => {
    renderCard(makeAnnouncement({ description: 'Описание', content: '' }))

    expect(screen.getByText('Описание')).toBeInTheDocument()
    expect(screen.queryByText('Из markdown')).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 1 })).not.toBeInTheDocument()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('загружает markdown при отсутствии content даже с описанием', async () => {
    renderCard(makeAnnouncement({ description: 'Описание без разметки' }))

    expect(screen.getByText('Описание без разметки')).toBeInTheDocument()
    await screen.findByRole(
      'heading',
      { level: 1, name: 'Из markdown' },
      { timeout: 2000 },
    )
    expect(screen.getByText('Описание без разметки')).toBeInTheDocument()
    expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
  })

  it('не запрашивает markdown при markdown_file_id <= 0 и отсутствии content', () => {
    renderCard(makeAnnouncement({ markdown_file_id: 0, description: 'Описание' }))

    expect(screen.getByText('Описание')).toBeInTheDocument()
    expect(screen.queryByText('Из markdown')).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 1 })).not.toBeInTheDocument()
    expect(getMarkdownFileMock).not.toHaveBeenCalled()
  })

  it('сохраняет заголовок и описание при ошибке загрузки markdown', async () => {
    getMarkdownFileMock.mockRejectedValueOnce(new Error('Сбой загрузки'))
    const { queryClient } = renderCard(makeAnnouncement({ description: 'Описание без тела' }))

    await waitFor(() => {
      expect(queryClient.getQueryState(markdownFileKeys.detail(2))?.status).toBe('error')
    })
    expect(getMarkdownFileMock).toHaveBeenCalledWith(2)
    expect(screen.getByText('Новость')).toBeInTheDocument()
    expect(screen.getByText('Описание без тела')).toBeInTheDocument()
    expect(screen.queryByText('Сбой загрузки')).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 1 })).not.toBeInTheDocument()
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
    expect(screen.getByRole('heading', { level: 1, name: 'Безопасно' })).toBeInTheDocument()
  })
})
