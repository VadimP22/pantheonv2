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

  it.each([
    [2, 1, 1],
    [2, 0, 1],
    [3, 2, 2],
    [0, 2, 1],
    [-1, 2, 1],
  ])('исправляет page=%d при totalPages=%d на %d', (page, totalPages, expected) => {
    const onPageChange = vi.fn()
    render(<AppPaginator page={page} totalPages={totalPages} onPageChange={onPageChange} />)

    expect(onPageChange).toHaveBeenCalledTimes(1)
    expect(onPageChange).toHaveBeenCalledWith(expected)
    if (totalPages >= 2) {
      expect(screen.getByText(`${expected} / ${totalPages}`)).toBeInTheDocument()
    }
  })

  it('показывает исправленную страницу 1 / 2 при page=0 и блокирует Назад', () => {
    const onPageChange = vi.fn()
    render(<AppPaginator page={0} totalPages={2} onPageChange={onPageChange} />)

    expect(onPageChange).toHaveBeenCalledWith(1)
    expect(screen.getByText('1 / 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '‹ Назад' })).toBeDisabled()
  })

  it('не вызывает onPageChange для валидных page и totalPages', () => {
    for (const [page, totalPages] of [
      [1, 0],
      [1, 1],
      [1, 2],
      [2, 2],
    ]) {
      const onPageChange = vi.fn()
      const { unmount } = render(
        <AppPaginator page={page} totalPages={totalPages} onPageChange={onPageChange} />,
      )
      expect(onPageChange).not.toHaveBeenCalled()
      unmount()
    }
  })

  it('возвращает null при исправлении out-of-range page', () => {
    const onPageChange = vi.fn()
    const { container } = render(
      <AppPaginator page={2} totalPages={1} onPageChange={onPageChange} />,
    )

    expect(container.firstChild).toBeNull()
    expect(onPageChange).toHaveBeenCalledWith(1)
  })
})
