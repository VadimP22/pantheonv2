// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AppPaginator from './AppPaginator.tsx'

afterEach(cleanup)

describe('AppPaginator', () => {
  it.each([0, -1, 1])('не рендерит пагинацию при totalPages=%d', (totalPages) => {
    const { container } = render(
      <AppPaginator page={1} totalPages={totalPages} onPageChange={vi.fn()} />,
    )

    expect(container.firstChild).toBeNull()
    expect(screen.queryByRole('navigation', { name: 'Пагинация' })).not.toBeInTheDocument()
  })

  it('рендерит управление при totalPages >= 2 и вызывает onPageChange', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(<AppPaginator page={1} totalPages={2} onPageChange={onPageChange} />)

    expect(screen.getByRole('navigation', { name: 'Пагинация' })).toBeInTheDocument()
    expect(screen.getByText('1 / 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '‹ Назад' })).toBeDisabled()
    const next = screen.getByRole('button', { name: 'Вперёд ›' })
    expect(next).toBeEnabled()

    await user.click(next)
    expect(onPageChange).toHaveBeenCalledWith(2)
  })

  it('блокирует кнопку вперёд на последней странице', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(<AppPaginator page={2} totalPages={2} onPageChange={onPageChange} />)

    expect(screen.getByRole('button', { name: 'Вперёд ›' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: '‹ Назад' }))
    expect(onPageChange).toHaveBeenCalledWith(1)
  })
})
