// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from '../../../App.tsx'

vi.mock('../../../features/Auth/ui/AuthGate.tsx', async () => {
  const { Outlet } = await import('react-router-dom')
  return { default: () => <Outlet /> }
})

vi.mock('../../../shared/AppLayout/ui/AppLayout.tsx', async () => {
  const { Outlet } = await import('react-router-dom')
  return { default: () => <Outlet /> }
})

vi.mock('../../../widgets/Sidebar/ui/Sidebar.tsx', () => ({
  default: () => null,
}))

vi.mock('../../../widgets/AppHeader/ui/AppHeader.tsx', () => ({
  default: () => null,
}))

vi.mock('../../../pages/NotFoundPage/ui/NotFoundPage.tsx', () => ({
  default: () => <div>Страница не найдена</div>,
}))

vi.mock('../../../pages/AnnouncementsPage/ui/AnnouncementsPage.tsx', () => ({
  default: () => <div>Страница списка объявлений</div>,
}))

vi.mock('../../../pages/CreateAnnouncementPage/ui/CreateAnnouncementPage.tsx', () => ({
  default: () => <div>Страница создания объявления</div>,
}))

vi.mock('../../../pages/AnnouncementOverviewPage/ui/AnnouncementOverviewPage.tsx', () => ({
  default: () => <div>Страница просмотра объявления</div>,
}))

vi.mock('../../../pages/EditAnnouncementPage/ui/EditAnnouncementPage.tsx', () => ({
  default: () => <div>Страница редактирования объявления</div>,
}))

function renderApp(initialPath: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialPath]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(cleanup)

describe('Announcement routes in App', () => {
  it('рендерит detail на /announcements/:id', async () => {
    renderApp('/announcements/1')
    expect(
      await screen.findByText('Страница просмотра объявления', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
    expect(screen.queryByText('Страница не найдена')).not.toBeInTheDocument()
  })

  it('рендерит edit на /announcements/:id/edit', async () => {
    renderApp('/announcements/1/edit')
    expect(
      await screen.findByText('Страница редактирования объявления', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
    expect(screen.queryByText('Страница не найдена')).not.toBeInTheDocument()
  })

  it('рендерит edit на /announcements/:id/edit', async () => {
    renderApp('/announcements/1/edit')
    expect(
      await screen.findByText('Страница редактирования объявления', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
    expect(screen.queryByText('Страница не найдена')).not.toBeInTheDocument()
  })

  it('сохраняет create и list маршруты', async () => {
    renderApp('/announcements/create')
    expect(
      await screen.findByText('Страница создания объявления', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
    expect(screen.queryByText('Страница просмотра объявления')).not.toBeInTheDocument()
    cleanup()

    renderApp('/announcements')
    expect(
      await screen.findByText('Страница списка объявлений', {}, { timeout: 5000 }),
    ).toBeInTheDocument()
  })
})
