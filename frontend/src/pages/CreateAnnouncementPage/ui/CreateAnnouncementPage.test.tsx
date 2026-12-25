// @vitest-environment jsdom

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { createAnnouncement } from '../../../shared/api/announcements.ts'
import { createMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import CreateAnnouncementPage from './CreateAnnouncementPage.tsx'

vi.mock('../../../shared/api/announcements.ts', () => ({
  createAnnouncement: vi.fn(),
}))

vi.mock('../../../shared/api/markdownFiles.ts', () => ({
  createMarkdownFile: vi.fn(),
  getMarkdownFile: vi.fn(),
  updateMarkdownFile: vi.fn(),
}))

const createAnnouncementMock = vi.mocked(createAnnouncement)
const createMarkdownFileMock = vi.mocked(createMarkdownFile)

const createdAnnouncement: AnnouncementDTO = {
  id: 1,
  markdown_file_id: 2,
  title: 'Новость',
  description: 'Описание',
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/announcements/create']}>
        <Routes>
          <Route path="/announcements/create" element={<CreateAnnouncementPage />} />
          <Route path="/announcements" element={<span>Список объявлений</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  createAnnouncementMock.mockResolvedValue(createdAnnouncement)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('CreateAnnouncementPage', () => {
  it('создаёт объявление одним запросом с content без отдельного markdown-запроса', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.type(screen.getByPlaceholderText('Название'), '  Новость  ')
    await user.type(screen.getByPlaceholderText('Описание'), '  Описание  ')
    await user.type(
      screen.getByPlaceholderText('Текст в формате markdown'),
      '# Текст',
    )
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(() => {
      expect(createAnnouncementMock).toHaveBeenCalledTimes(1)
    })
    expect(createAnnouncementMock).toHaveBeenCalledWith({
      title: 'Новость',
      description: 'Описание',
      content: '# Текст',
    })
    expect(createMarkdownFileMock).not.toHaveBeenCalled()
    expect(await screen.findByText('Список объявлений')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements')
  })

  it('показывает ошибку и остаётся на странице при неуспешном создании', async () => {
    createAnnouncementMock.mockRejectedValueOnce(new Error('Не удалось создать объявление'))
    const user = userEvent.setup()
    renderPage()

    await user.type(screen.getByPlaceholderText('Название'), '  Новость  ')
    await user.type(screen.getByPlaceholderText('Описание'), '  Описание  ')
    await user.type(
      screen.getByPlaceholderText('Текст в формате markdown'),
      '# Текст',
    )
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(
      await screen.findByText('Ошибка: Не удалось создать объявление'),
    ).toBeInTheDocument()
    expect(createMarkdownFileMock).not.toHaveBeenCalled()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements/create')
  })

  it('сохраняет независимые значения полей и отправляет последние введённые данные', async () => {
    const user = userEvent.setup()
    renderPage()

    const titleInput = screen.getByPlaceholderText('Название')
    const descriptionArea = screen.getByPlaceholderText('Описание')
    const contentArea = screen.getByPlaceholderText('Текст в формате markdown')

    await user.type(titleInput, 'Первое название')
    await user.type(descriptionArea, 'Первое описание')
    await user.clear(titleInput)
    await user.type(titleInput, '  Итоговое название  ')
    await user.type(contentArea, '## Итог')
    await user.clear(descriptionArea)
    await user.type(descriptionArea, '  Итоговое описание  ')

    expect(titleInput).toHaveValue('  Итоговое название  ')
    expect(descriptionArea).toHaveValue('  Итоговое описание  ')
    expect(contentArea).toHaveValue('## Итог')

    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(() => {
      expect(createAnnouncementMock).toHaveBeenCalledWith({
        title: 'Итоговое название',
        description: 'Итоговое описание',
        content: '## Итог',
      })
    })
    expect(await screen.findByText('Список объявлений')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/announcements')
  })

  it('показывает inline-ошибку пустого title без window.alert и фокусирует поле', async () => {
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => {})
    const user = userEvent.setup()
    renderPage()

    const title = screen.getByLabelText('Название')
    expect(title).toBeRequired()
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Название объявления не может быть пустым',
    )
    expect(title).toHaveAttribute('aria-invalid', 'true')
    expect(title).toHaveFocus()
    expect(createAnnouncementMock).not.toHaveBeenCalled()
    expect(alertSpy).not.toHaveBeenCalled()
  })
})
