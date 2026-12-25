// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, matchRoutes, useLocation } from 'react-router-dom'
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

  it.each([
    '/missing/deep/path',
    '/projectsx',
    '//',
    '///',
  ])('не активирует разделы на пути %s', (path) => {
    renderSidebar(path)

    for (const link of screen.getAllByRole('link')) {
      expect(link).not.toHaveAttribute('aria-current')
      expect(link).not.toHaveAttribute('aria-pressed')
    }
  })

  it('активирует Обзор только на точном корне /', () => {
    renderSidebar('/')
    expect(screen.getByRole('link', { name: 'Обзор' })).toHaveAttribute('aria-current', 'page')
  })

  it.each([
    '/projects/42/missing',
    '/tasks/5/foo',
    '/announcements/foo',
    '/stockpiles/7/foo',
    '/projects/42/edit/extra',
    '/projects//missing',
    '/projects//42/edit',
    '/projects//edit',
    '/tasks//5/foo',
    '/tasks//5/edit',
    '/stockpiles//7/deposit',
  ])('не активирует раздел на неизвестном вложенном пути %s', (path) => {
    renderSidebar(path)

    for (const link of screen.getAllByRole('link')) {
      expect(link).not.toHaveAttribute('aria-current')
    }
  })

  it.each(['/projects/', '/projects//'])('оставляет активным projects при хвостовых слэшах %s', (path) => {
    renderSidebar(path)

    expect(screen.getByRole('link', { name: 'Проекты' })).toHaveAttribute('aria-current', 'page')
  })

  it.each([
    ['/Projects', 'Проекты'],
    ['/PROJECTS/42', 'Проекты'],
    ['/Tasks/5/Edit', 'Задачи'],
    ['/Stockpiles/7/Deposit', 'Склады'],
    ['/Announcements/Create', 'Объявления'],
  ])('учитывает регистр пути %s', (path, sectionName) => {
    renderSidebar(path)

    expect(screen.getByRole('link', { name: sectionName })).toHaveAttribute('aria-current', 'page')
    const activeLinks = screen
      .getAllByRole('link')
      .filter((link) => link.getAttribute('aria-current') === 'page')
    expect(activeLinks).toHaveLength(1)
  })

  it.each([
    ['/projects/42/edit', 'Проекты'],
    ['/projects/create', 'Проекты'],
    ['/tasks/5/edit', 'Задачи'],
    ['/tasks/5/deposit', 'Задачи'],
    ['/tasks/create', 'Задачи'],
    ['/stockpiles/7/deposit', 'Склады'],
    ['/stockpiles/7/deposit/minecraft:stone', 'Склады'],
    ['/stockpiles/create', 'Склады'],
    ['/announcements/create', 'Объявления'],
    ['/projects/42/%65dit', 'Проекты'],
    ['/tasks/5/%64eposit', 'Задачи'],
    ['/stockpiles/7/%64eposit', 'Склады'],
    ['/stockpiles/7/%64eposit/minecraft%3Astone', 'Склады'],
    ['/PROJECTS/42/%45DIT', 'Проекты'],
  ])('оставляет активным известный вложенный маршрут %s', (path, sectionName) => {
    renderSidebar(path)

    expect(screen.getByRole('link', { name: sectionName })).toHaveAttribute('aria-current', 'page')
  })

  it.each(['/projects/42/%E0%A4%A', '/tasks/%ZZ', '/stockpiles/7/%E0%A4%A/edit'])(
    'не активирует раздел при некорректном percent-encoding %s',
    (path) => {
      renderSidebar(path)

      for (const link of screen.getAllByRole('link')) {
        expect(link).not.toHaveAttribute('aria-current')
      }
    },
  )

  it('выполняет навигацию по клику', async () => {
    const user = userEvent.setup()
    renderSidebar('/')

    await user.click(screen.getByRole('link', { name: 'Задачи' }))
    expect(screen.getByTestId('pathname')).toHaveTextContent('/tasks')
    expect(screen.getByRole('link', { name: 'Задачи' })).toHaveAttribute('aria-current', 'page')
  })

  it('согласует активный раздел с matchRoutes для спорных путей', () => {
    const routeShapes = [
      { path: '/', section: 'overview', label: 'Обзор' },
      { path: '/projects', section: 'projects', label: 'Проекты' },
      { path: '/projects/create', section: 'projects', label: 'Проекты' },
      { path: '/projects/:id', section: 'projects', label: 'Проекты' },
      { path: '/projects/:id/edit', section: 'projects', label: 'Проекты' },
      { path: '/tasks', section: 'tasks', label: 'Задачи' },
      { path: '/tasks/create', section: 'tasks', label: 'Задачи' },
      { path: '/tasks/:id', section: 'tasks', label: 'Задачи' },
      { path: '/tasks/:id/edit', section: 'tasks', label: 'Задачи' },
      { path: '/tasks/:id/deposit', section: 'tasks', label: 'Задачи' },
      { path: '/announcements', section: 'announcements', label: 'Объявления' },
      { path: '/announcements/create', section: 'announcements', label: 'Объявления' },
      { path: '/stockpiles', section: 'stockpiles', label: 'Склады' },
      { path: '/stockpiles/create', section: 'stockpiles', label: 'Склады' },
      { path: '/stockpiles/:id', section: 'stockpiles', label: 'Склады' },
      { path: '/stockpiles/:id/deposit', section: 'stockpiles', label: 'Склады' },
      { path: '/stockpiles/:id/deposit/:item_id', section: 'stockpiles', label: 'Склады' },
    ]
    const paths = [
      '/',
      '/Projects',
      '/projects/',
      '/projects//',
      '/projects//missing',
      '/projects//42/edit',
      '/projects//edit',
      '/projects/42/edit',
      '/tasks//5/foo',
      '/Tasks/Create',
      '/stockpiles//7/deposit',
      '/stockpiles/7/deposit/minecraft:stone',
      '/projects/42/%65dit',
      '/tasks/5/%64eposit',
      '/stockpiles/7/%64eposit/minecraft%3Astone',
      '/projects/42%2F99',
      '/tasks/5%2F6/edit',
      '/projects/%65dit',
      '/announcements/foo',
      '/missing/deep/path',
    ]

    for (const path of paths) {
      const match = matchRoutes(routeShapes, path)?.[0]
      const expectedLabel = match?.route.label ?? null
      const { unmount } = renderSidebar(path)
      const activeLinks = screen
        .getAllByRole('link')
        .filter((link) => link.getAttribute('aria-current') === 'page')
      if (expectedLabel == null) {
        expect(activeLinks).toHaveLength(0)
      } else {
        expect(activeLinks).toHaveLength(1)
        expect(activeLinks[0]).toHaveTextContent(expectedLabel)
      }
      unmount()
    }
  })
})
