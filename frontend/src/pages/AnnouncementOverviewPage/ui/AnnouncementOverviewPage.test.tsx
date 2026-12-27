// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO, MarkdownFileDTO } from '../../../shared/generated/dto.ts'
import { deleteAnnouncement, getAnnouncement } from '../../../shared/api/announcements.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import AnnouncementOverviewPage from './AnnouncementOverviewPage.tsx'

vi.mock('../../../shared/api/announcements.ts', () => ({
  deleteAnnouncement: vi.fn(),
  getAnnouncement: vi.fn(),
}))

vi.mock('../../../shared/api/markdownFiles.ts', () => ({
  getMarkdownFile: vi.fn(),
}))

const getAnnouncementMock = vi.mocked(getAnnouncement)
const deleteAnnouncementMock = vi.mocked(deleteAnnouncement)
const getMarkdownFileMock = vi.mocked(getMarkdownFile)

const baseAnnouncement: AnnouncementDTO = {
  id: 1,
  markdown_file_id: 2,
  title: 'Объявление',
  description: 'Описание объявления',
}

const richMarkdown = [
  '# Заголовок',
  '',
  'Абзац с **жирным** и *курсивом* и [ссылкой](https://example.com).',
  '',
  '- пункт списка',
  '',
  '```js',
  'const x = 1',
  '```',
  '',
  '> цитата',
  '',
  '<script>window.__detailXss = true</script>',
].join('\n')

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage(path = '/announcements/1') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/announcements/:id" element={<AnnouncementOverviewPage />} />
          <Route path="/announcements/:id/edit" element={<span>Редактирование объявления</span>} />
          <Route path="/announcements" element={<span>Список объявлений</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { queryClient }
}

beforeEach(() => {
  getAnnouncementMock.mockResolvedValue(baseAnnouncement)
  getMarkdownFileMock.mockResolvedValue({ id: 2, content: richMarkdown })
  deleteAnnouncementMock.mockResolvedValue(undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('AnnouncementOverviewPage', () => {
  it('показывает полный markdown, описание и действия без XSS', async () => {
    renderPage()

    const heading = await screen.findByRole('heading', { name: 'Объявление' })
    expect(heading).toBeInTheDocument()
    expect(screen.getByText('Описание объявления')).toBeInTheDocument()
    expect(await screen.findByRole('heading', { level: 1, name: 'Заголовок' })).toBeInTheDocument()
    expect(screen.getByText('жирным').tagName).toBe('STRONG')
    expect(screen.getByText('курсивом').tagName).toBe('EM')
    expect(screen.getByRole('listitem')).toHaveTextContent('пункт списка')
    expect(screen.getByRole('link', { name: 'ссылкой' })).toHaveAttribute(
      'href',
      'https://example.com',
    )
    expect(screen.getByText('цитата').closest('blockquote')).not.toBeNull()
    expect(screen.getByText(/const x = 1/).closest('pre')).not.toBeNull()
    expect(document.querySelector('script')).toBeNull()
    expect((window as unknown as { __detailXss?: boolean }).__detailXss).toBeUndefined()
    const actions = screen.getByRole('group', { name: 'Действия с объявлением' })
    const editButton = within(actions).getByRole('button', { name: /Редактировать/ })
    const deleteButton = within(actions).getByRole('button', { name: /Удалить/ })
    const backButton = within(actions).getByRole('button', { name: 'К объявлениям' })
    expect(editButton).toBeInTheDocument()
    expect(deleteButton).toBeInTheDocument()
    expect(backButton).toBeInTheDocument()
    expect(editButton.parentElement).toBe(deleteButton.parentElement)
    expect(backButton.parentElement).not.toBe(editButton.parentElement)
    expect(actions.firstElementChild).toContainElement(editButton)
    expect(actions.firstElementChild).toContainElement(deleteButton)
    expect(actions.lastElementChild).toContainElement(backButton)
    expect(heading.parentElement).not.toContainElement(actions)
  })

  it('переходит на редактирование по кнопке Редактировать', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.click(await screen.findByRole('button', { name: /Редактировать/ }))

    expect(await screen.findByText('Редактирование объявления')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements/1/edit')
  })

  it('подтверждает удаление и переходит к списку', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.click(await screen.findByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteAnnouncementMock).toHaveBeenCalledWith(1)
    })
    expect(await screen.findByText('Список объявлений')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements')
  })

  it('отмена удаления не вызывает API', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.click(await screen.findByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))

    expect(deleteAnnouncementMock).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('показывает ошибку удаления в диалоге', async () => {
    deleteAnnouncementMock.mockRejectedValueOnce(new Error('Сбой удаления'))
    const user = userEvent.setup()
    renderPage()

    await user.click(await screen.findByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Ошибка: Сбой удаления')
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements/1')
  })

  it('показывает not-found для 404 и невалидного id', async () => {
    getAnnouncementMock.mockRejectedValueOnce(new ApiError('объявление не найдено', 404))
    renderPage('/announcements/999')

    expect(
      await screen.findByRole('heading', { name: 'Объявление не найдено' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Объявление не найдено. Возможно, оно было удалено.')).toBeInTheDocument()
    const notFoundActions = screen.getByRole('group', { name: 'Действия с объявлением' })
    expect(
      within(notFoundActions).getByRole('button', { name: 'К объявлениям' }),
    ).toBeInTheDocument()
    cleanup()

    getAnnouncementMock.mockClear()
    renderPage('/announcements/abc')
    expect(
      await screen.findByRole('heading', { name: 'Объявление не найдено' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Некорректный идентификатор объявления.')).toBeInTheDocument()
    expect(getAnnouncementMock).not.toHaveBeenCalled()
    const invalidActions = screen.getByRole('group', { name: 'Действия с объявлением' })
    expect(
      within(invalidActions).getByRole('button', { name: 'К объявлениям' }),
    ).toBeInTheDocument()
  })

  it('показывает ошибку markdown и восстанавливается по Повторить', async () => {
    getMarkdownFileMock
      .mockRejectedValueOnce(new Error('Сбой markdown'))
      .mockResolvedValueOnce({ id: 2, content: '# Восстановлено' })
    const user = userEvent.setup()
    renderPage()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить содержимое объявления.',
    )
    expect(screen.getByRole('heading', { name: 'Объявление' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Повторить' }))

    expect(
      await screen.findByRole('heading', { level: 1, name: 'Восстановлено' }),
    ).toBeInTheDocument()
  })

  it('показывает загрузку и пустое содержимое', async () => {
    let resolveMarkdown!: (value: MarkdownFileDTO) => void
    const deferred = new Promise<MarkdownFileDTO>((resolve) => {
      resolveMarkdown = resolve
    })
    getMarkdownFileMock.mockReturnValueOnce(deferred)
    renderPage()

    expect(await screen.findByText('Загрузка содержимого…')).toBeInTheDocument()
    await act(async () => {
      resolveMarkdown({ id: 2, content: '' })
      await deferred
    })
    expect(await screen.findByText('Содержимое не задано.')).toBeInTheDocument()
  })
})
