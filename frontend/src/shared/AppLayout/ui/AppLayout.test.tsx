// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import AppLayout from './AppLayout.tsx'

function HeadingPage() {
  const [title, setTitle] = useState('Обзор задачи')
  return (
    <>
      <h1>{title}</h1>
      <button type="button" onClick={() => setTitle('Железный трон')}>
        Переименовать
      </button>
    </>
  )
}

function renderLayout(initialPath: string, element: ReactNode) {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <Routes>
        <Route element={<AppLayout />}>
          <Route path="*" element={element} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  document.title = ''
})

afterEach(cleanup)

describe('AppLayout document.title', () => {
  it('сразу выставляет заголовок маршрута из карты', () => {
    renderLayout('/projects', <div>Проекты</div>)

    expect(document.title).toBe('Проекты — Pantheon')
  })

  it('обновляет заголовок при изменении h1 внутри main', async () => {
    const user = userEvent.setup()
    renderLayout('/tasks/5', <HeadingPage />)

    expect(document.title).toBe('Обзор задачи — Pantheon')
    await user.click(screen.getByRole('button', { name: 'Переименовать' }))
    await waitFor(() => {
      expect(document.title).toBe('Железный трон — Pantheon')
    })
  })

  it('возвращается к заголовку из карты при отсутствии h1', () => {
    renderLayout('/stockpiles', <div>Без заголовка</div>)

    expect(document.title).toBe('Склады — Pantheon')
  })

  it('отключает observer при размонтировании', () => {
    const { unmount } = renderLayout('/tasks/5', <HeadingPage />)
    const main = screen.getByRole('main')

    expect(document.title).toBe('Обзор задачи — Pantheon')
    unmount()

    const heading = document.createElement('h1')
    heading.textContent = 'После размонтирования'
    main.appendChild(heading)
    expect(document.title).toBe('Обзор задачи — Pantheon')
  })
})
