// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation, useNavigationType } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useMe } from '../hooks/useMe.ts'
import AuthGate from './AuthGate.tsx'

vi.mock('../hooks/useMe.ts', () => ({ useMe: vi.fn() }))

const useMeMock = vi.mocked(useMe)

function LoginProbe() {
  const location = useLocation()
  const navigationType = useNavigationType()
  const from = (location.state as { from?: string } | null)?.from ?? ''
  return (
    <div>
      <span data-testid="pathname">{location.pathname}</span>
      <span data-testid="state-from">{from}</span>
      <span data-testid="navigation-type">{navigationType}</span>
    </div>
  )
}

function renderGate(initialPath: string) {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <Routes>
        <Route path="/login" element={<LoginProbe />} />
        <Route element={<AuthGate />}>
          <Route path="/projects/:id" element={<div>Защищённая страница</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

function mockMe(state: { isPending: boolean; isError: boolean }) {
  useMeMock.mockReturnValue(state as ReturnType<typeof useMe>)
}

beforeEach(() => {
  mockMe({ isPending: false, isError: true })
})

afterEach(cleanup)

describe('AuthGate', () => {
  it('перенаправляет неавторизованного на /login с replace и сохраняет pathname, query и hash', async () => {
    renderGate('/projects/42?tab=tasks#section')

    expect(await screen.findByTestId('pathname')).toHaveTextContent('/login')
    expect(screen.getByTestId('state-from')).toHaveTextContent('/projects/42?tab=tasks#section')
    expect(screen.getByTestId('navigation-type')).toHaveTextContent('REPLACE')
    expect(screen.queryByText('Защищённая страница')).not.toBeInTheDocument()
  })

  it('показывает экран загрузки и не рендерит Outlet при pending', () => {
    mockMe({ isPending: true, isError: false })
    renderGate('/projects/42')

    expect(screen.getByText('ЗАГРУЗКА')).toBeInTheDocument()
    expect(screen.queryByText('Защищённая страница')).not.toBeInTheDocument()
  })

  it('рендерит Outlet для авторизованного пользователя', async () => {
    mockMe({ isPending: false, isError: false })
    renderGate('/projects/42')

    expect(await screen.findByText('Защищённая страница')).toBeInTheDocument()
    expect(screen.queryByTestId('pathname')).not.toBeInTheDocument()
  })
})
