// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { authKeys } from '../../../shared/api/keys.ts'
import Sidebar from './Sidebar.tsx'

const storage = vi.hoisted(() => {
  const values = new Map<string, string>()
  const localStorageStub: Storage = {
    get length() {
      return values.size
    },
    clear() {
      values.clear()
    },
    getItem(key) {
      return values.get(key) ?? null
    },
    key(index) {
      return [...values.keys()][index] ?? null
    },
    removeItem(key) {
      values.delete(key)
    },
    setItem(key, value) {
      values.set(key, String(value))
    },
  }
  vi.stubGlobal('localStorage', localStorageStub)
  return localStorageStub
})

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderSidebar(initialPath: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  queryClient.setQueryData(authKeys.me(), { id: 1, nickname: 'tester' })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialPath]}>
        <Routes>
          <Route
            path="*"
            element={
              <>
                <Sidebar />
                <LocationProbe />
              </>
            }
          />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  vi.stubGlobal('localStorage', storage)
})

afterEach(cleanup)

describe('Sidebar', () => {
  it('рендерит настоящие ссылки с ожидаемыми href', () => {
    renderSidebar('/projects/42')

    expect(screen.getByRole('link', { name: 'Обзор' })).toHaveAttribute('href', '/')
    expect(screen.getByRole('link', { name: 'Проекты' })).toHaveAttribute('href', '/projects')
    expect(screen.getByRole('link', { name: 'Задачи' })).toHaveAttribute('href', '/tasks')
    expect(screen.getByRole('link', { name: 'Объявления' })).toHaveAttribute('href', '/announcements')
    expect(screen.getByRole('link', { name: 'Склады' })).toHaveAttribute('href', '/stockpiles')
    expect(screen.queryByRole('button', { name: 'Проекты' })).not.toBeInTheDocument()
  })

  it('помечает aria-current="page" только активный раздел', () => {
    renderSidebar('/projects/42')

    const projects = screen.getByRole('link', { name: 'Проекты' })
    expect(projects).toHaveAttribute('aria-current', 'page')
    expect(projects).not.toHaveAttribute('aria-pressed')
    expect(screen.getByRole('link', { name: 'Обзор' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('link', { name: 'Задачи' })).not.toHaveAttribute('aria-current')
  })

  it.each(['/missing/deep/path', '/projectsx'])('не активирует разделы на пути %s', (path) => {
    renderSidebar(path)

    for (const link of screen.getAllByRole('link')) {
      expect(link).not.toHaveAttribute('aria-current')
      expect(link).not.toHaveAttribute('aria-pressed')
    }
  })

  it('выполняет навигацию по клику', async () => {
    const user = userEvent.setup()
    renderSidebar('/')

    await user.click(screen.getByRole('link', { name: 'Задачи' }))
    expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks')
    expect(screen.getByRole('link', { name: 'Задачи' })).toHaveAttribute('aria-current', 'page')
  })
})
