// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { createAnnouncement } from '../../../shared/api/announcements.ts'
import { createMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import CreateAnnouncementPage from './CreateAnnouncementPage.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })

  act(() => {
    root.render(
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
  })

  return { container, root }
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function setTextareaValue(area: HTMLTextAreaElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set
  setter?.call(area, value)
  area.dispatchEvent(new Event('input', { bubbles: true }))
}

function getPathname(container: HTMLElement) {
  return container.querySelector('[data-testid="pathname"]')?.textContent
}

function fillForm(container: HTMLElement) {
  const titleInput = container.querySelector<HTMLInputElement>('input[placeholder="Название"]')
  const descriptionArea = container.querySelector<HTMLTextAreaElement>('textarea[placeholder="Описание"]')
  const contentArea = container.querySelector<HTMLTextAreaElement>('textarea[placeholder="Текст в формате markdown"]')

  act(() => {
    if (titleInput != null) setInputValue(titleInput, '  Новость  ')
    if (descriptionArea != null) setTextareaValue(descriptionArea, '  Описание  ')
    if (contentArea != null) setTextareaValue(contentArea, '# Текст')
  })
}

function submitForm(container: HTMLElement) {
  const form = container.querySelector('form')
  expect(form).not.toBeNull()
  act(() => {
    form?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  })
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  createAnnouncementMock.mockResolvedValue(createdAnnouncement)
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

describe('CreateAnnouncementPage', () => {
  it('создаёт объявление одним запросом с content без отдельного markdown-запроса', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    fillForm(rendered.container)
    submitForm(rendered.container)

    await vi.waitFor(() => {
      expect(createAnnouncementMock).toHaveBeenCalledTimes(1)
    })
    expect(createAnnouncementMock).toHaveBeenCalledWith({
      title: 'Новость',
      description: 'Описание',
      content: '# Текст',
    })
    expect(createMarkdownFileMock).not.toHaveBeenCalled()
    await vi.waitFor(() => {
      expect(getPathname(rendered.container)).toBe('/announcements')
    })
  })

  it('показывает ошибку и остаётся на странице при неуспешном создании', async () => {
    createAnnouncementMock.mockRejectedValueOnce(new Error('Не удалось создать объявление'))
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    fillForm(rendered.container)
    submitForm(rendered.container)

    await vi.waitFor(() => {
      expect(rendered.container.textContent).toContain('Ошибка: Не удалось создать объявление')
    })
    expect(createMarkdownFileMock).not.toHaveBeenCalled()
    expect(getPathname(rendered.container)).toBe('/announcements/create')
  })

  it('сохраняет независимые значения полей и отправляет последние введённые данные', async () => {
    const rendered = renderPage()
    mountedRoot = rendered.root
    mountedContainer = rendered.container

    const titleInput = rendered.container.querySelector<HTMLInputElement>('input[placeholder="Название"]')
    const descriptionArea = rendered.container.querySelector<HTMLTextAreaElement>('textarea[placeholder="Описание"]')
    const contentArea = rendered.container.querySelector<HTMLTextAreaElement>('textarea[placeholder="Текст в формате markdown"]')

    act(() => {
      if (titleInput != null) setInputValue(titleInput, 'Первое название')
      if (descriptionArea != null) setTextareaValue(descriptionArea, 'Первое описание')
    })
    act(() => {
      if (titleInput != null) setInputValue(titleInput, '  Итоговое название  ')
      if (contentArea != null) setTextareaValue(contentArea, '## Итог')
    })
    act(() => {
      if (descriptionArea != null) setTextareaValue(descriptionArea, '  Итоговое описание  ')
    })

    expect(titleInput?.value).toBe('  Итоговое название  ')
    expect(descriptionArea?.value).toBe('  Итоговое описание  ')
    expect(contentArea?.value).toBe('## Итог')

    submitForm(rendered.container)

    await vi.waitFor(() => {
      expect(createAnnouncementMock).toHaveBeenCalledWith({
        title: 'Итоговое название',
        description: 'Итоговое описание',
        content: '## Итог',
      })
    })
    await vi.waitFor(() => {
      expect(getPathname(rendered.container)).toBe('/announcements')
    })
  })
})
