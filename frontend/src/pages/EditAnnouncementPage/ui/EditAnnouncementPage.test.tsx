// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO, MarkdownFileDTO } from '../../../shared/generated/dto.ts'
import { getAnnouncement, updateAnnouncement } from '../../../shared/api/announcements.ts'
import { ApiError } from '../../../shared/api/http.ts'
import {
  createMarkdownFile,
  getMarkdownFile,
  updateMarkdownFile,
} from '../../../shared/api/markdownFiles.ts'
import EditAnnouncementPage from './EditAnnouncementPage.tsx'

vi.mock('../../../shared/api/announcements.ts', () => ({
  getAnnouncement: vi.fn(),
  updateAnnouncement: vi.fn(),
}))

vi.mock('../../../shared/api/markdownFiles.ts', () => ({
  createMarkdownFile: vi.fn(),
  getMarkdownFile: vi.fn(),
  updateMarkdownFile: vi.fn(),
}))

const getAnnouncementMock = vi.mocked(getAnnouncement)
const updateAnnouncementMock = vi.mocked(updateAnnouncement)
const getMarkdownFileMock = vi.mocked(getMarkdownFile)
const createMarkdownFileMock = vi.mocked(createMarkdownFile)
const updateMarkdownFileMock = vi.mocked(updateMarkdownFile)

const baseAnnouncement: AnnouncementDTO = {
  id: 1,
  markdown_file_id: 2,
  title: 'Исходное объявление',
  description: 'Исходное описание',
}

const baseMarkdown: MarkdownFileDTO = {
  id: 2,
  content: '# Исходный markdown',
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage(path = '/announcements/1/edit') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/announcements/:id/edit" element={<EditAnnouncementPage />} />
          <Route path="/announcements/:id" element={<span>Страница объявления</span>} />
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
  getMarkdownFileMock.mockResolvedValue(baseMarkdown)
  updateAnnouncementMock.mockResolvedValue({
    ...baseAnnouncement,
    title: 'Новое объявление',
    description: 'Новое описание',
    markdown_file_id: 3,
  })
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('EditAnnouncementPage', () => {
  it('загружает значения и отправляет PUT с content без отдельных markdown-запросов', async () => {
    const user = userEvent.setup()
    renderPage()

    const title = await screen.findByLabelText('Название')
    await waitFor(() => {
      expect(title).toHaveValue('Исходное объявление')
    })
    expect(screen.getByLabelText('Описание')).toHaveValue('Исходное описание')
    expect(screen.getByLabelText('Содержимое (markdown)')).toHaveValue('# Исходный markdown')
    expect(title).toBeRequired()

    await user.clear(title)
    await user.type(title, '  Новое объявление  ')
    const description = screen.getByLabelText('Описание')
    await user.clear(description)
    await user.type(description, '  Новое описание  ')
    const content = screen.getByLabelText('Содержимое (markdown)')
    await user.clear(content)
    await user.type(content, '# Новый markdown')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(() => {
      expect(updateAnnouncementMock).toHaveBeenCalledWith(1, {
        title: 'Новое объявление',
        description: 'Новое описание',
        content: '# Новый markdown',
      })
    })
    expect(createMarkdownFileMock).not.toHaveBeenCalled()
    expect(updateMarkdownFileMock).not.toHaveBeenCalled()
    expect(await screen.findByText('Страница объявления')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements/1')
  })

  it('показывает inline-ошибку пустого title без window.alert и фокусирует поле', async () => {
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => {})
    const user = userEvent.setup()
    renderPage()

    const title = await screen.findByLabelText('Название')
    await waitFor(() => expect(title).toHaveValue('Исходное объявление'))
    await user.clear(title)
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Название объявления не может быть пустым',
    )
    expect(title).toHaveAttribute('aria-invalid', 'true')
    expect(title).toHaveFocus()
    expect(updateAnnouncementMock).not.toHaveBeenCalled()
    expect(alertSpy).not.toHaveBeenCalled()
  })

  it('показывает ошибку сохранения и сохраняет введённые значения', async () => {
    updateAnnouncementMock.mockRejectedValueOnce(new Error('Не удалось сохранить'))
    const user = userEvent.setup()
    renderPage()

    const title = await screen.findByLabelText('Название')
    await waitFor(() => expect(title).toHaveValue('Исходное объявление'))
    await user.clear(title)
    await user.type(title, 'Новое название')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Ошибка: Не удалось сохранить',
    )
    expect(title).toHaveValue('Новое название')
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements/1/edit')
  })

  it('показывает not-found для 404 и невалидного id', async () => {
    getAnnouncementMock.mockRejectedValueOnce(new ApiError('объявление не найдено', 404))
    const first = renderPage()
    expect(
      await screen.findByRole('heading', { name: 'Объявление не найдено' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Объявление не найдено. Возможно, оно было удалено.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Сохранить' })).not.toBeInTheDocument()
    first.queryClient.clear()
    cleanup()

    getAnnouncementMock.mockClear()
    renderPage('/announcements/abc/edit')
    expect(
      await screen.findByRole('heading', { name: 'Объявление не найдено' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Некорректный идентификатор объявления.')).toBeInTheDocument()
    expect(getAnnouncementMock).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'К объявлениям' })).toBeInTheDocument()
  })

  it('показывает ошибку markdown, блокирует сохранение и восстанавливается по Повторить', async () => {
    getMarkdownFileMock
      .mockRejectedValueOnce(new Error('Сбой markdown'))
      .mockResolvedValueOnce({ id: 2, content: '# Восстановлено' })
    const user = userEvent.setup()
    renderPage()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить содержимое объявления.',
    )
    expect(screen.queryByLabelText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Повторить' }))

    const title = await screen.findByLabelText('Название')
    await waitFor(() => expect(title).toHaveValue('Исходное объявление'))
    expect(screen.getByLabelText('Содержимое (markdown)')).toHaveValue('# Восстановлено')
  })

  it('показывает загрузку markdown до готовности формы', async () => {
    let resolveMarkdown!: (value: MarkdownFileDTO) => void
    const deferred = new Promise<MarkdownFileDTO>((resolve) => {
      resolveMarkdown = resolve
    })
    getMarkdownFileMock.mockReturnValueOnce(deferred)
    renderPage()

    expect(await screen.findByText('Загрузка содержимого объявления…')).toBeInTheDocument()
    expect(screen.queryByLabelText('Название')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeDisabled()

    resolveMarkdown(baseMarkdown)

    const title = await screen.findByLabelText('Название')
    await waitFor(() => expect(title).toHaveValue('Исходное объявление'))
  })

  it('поддерживает пустой markdown и отправляет пустой content', async () => {
    getMarkdownFileMock.mockResolvedValueOnce({ id: 2, content: '' })
    const user = userEvent.setup()
    renderPage()

    const content = await screen.findByLabelText('Содержимое (markdown)')
    expect(content).toHaveValue('')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(() => {
      expect(updateAnnouncementMock).toHaveBeenCalledWith(1, {
        title: 'Исходное объявление',
        description: 'Исходное описание',
        content: '',
      })
    })
  })
})
