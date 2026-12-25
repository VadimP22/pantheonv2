// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { deleteAnnouncement } from '../../../shared/api/announcements.ts'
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

vi.mock('../../../shared/api/announcements.ts', () => ({
  deleteAnnouncement: vi.fn(),
}))

const getMarkdownFileMock = vi.mocked(getMarkdownFile)
const deleteAnnouncementMock = vi.mocked(deleteAnnouncement)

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
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const view = render(
    <MemoryRouter>
      <QueryClientProvider client={queryClient}>
        <AnnouncementCard item={item} />
      </QueryClientProvider>
    </MemoryRouter>,
  )
  return { ...view, queryClient }
}

beforeEach(() => {
  getMarkdownFileMock.mockResolvedValue({ id: 2, content: '# Из markdown' })
  deleteAnnouncementMock.mockResolvedValue(undefined)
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

  it('показывает полный длинный заголовок и доступные действия с href', () => {
    const longTitle =
      'Очень длинный заголовок объявления '.repeat(12) + 'КОНЕЦ_ЗАГОЛОВКА'
    renderCard(
      makeAnnouncement({
        id: 7,
        title: longTitle,
        description: 'Описание',
        content: '# Содержимое',
      }),
    )

    expect(
      screen.getByRole('heading', { level: 2, name: longTitle }),
    ).toBeInTheDocument()
    const readLink = screen.getByRole('link', { name: /Читать полностью/ })
    expect(readLink).toHaveTextContent('Читать полностью')
    expect(readLink).toHaveAttribute('href', '/announcements/7')
    const editLink = screen.getByRole('link', { name: /Редактировать/ })
    expect(editLink).toHaveTextContent('Редактировать')
    expect(editLink).toHaveAttribute('href', '/announcements/7/edit')
    const deleteButton = screen.getByRole('button', { name: /Удалить/ })
    expect(deleteButton).toHaveTextContent('Удалить')
  })

  it('открывает подтверждение удаления и удаляет объявление после подтверждения', async () => {
    const user = userEvent.setup()
    renderCard(makeAnnouncement({ id: 5, title: 'Удаляемое', content: 'Текст' }))

    await user.click(screen.getByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    expect(within(dialog).getByText(/Удаляемое/)).toBeInTheDocument()

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteAnnouncementMock).toHaveBeenCalledWith(5)
    })
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
  })

  it('не удаляет объявление при отмене подтверждения', async () => {
    const user = userEvent.setup()
    renderCard(makeAnnouncement({ id: 5, title: 'Отменяемое', content: 'Текст' }))

    await user.click(screen.getByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))

    expect(deleteAnnouncementMock).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('показывает ошибку удаления в диалоге', async () => {
    deleteAnnouncementMock.mockRejectedValueOnce(new Error('Сбой удаления'))
    const user = userEvent.setup()
    renderCard(makeAnnouncement({ id: 5, title: 'Ошибочное', content: 'Текст' }))

    await user.click(screen.getByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Ошибка: Сбой удаления')
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })
})
