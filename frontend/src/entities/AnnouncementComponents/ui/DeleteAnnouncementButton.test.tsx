// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deleteAnnouncement } from '../../../shared/api/announcements.ts'
import DeleteAnnouncementButton from './DeleteAnnouncementButton.tsx'

vi.mock('../../../shared/api/announcements.ts', () => ({
  deleteAnnouncement: vi.fn(),
}))

const deleteAnnouncementMock = vi.mocked(deleteAnnouncement)

const announcement = {
  id: 5,
  title: 'Новость',
  markdown_file_id: 8,
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function renderButton(onDeleted = vi.fn()) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <DeleteAnnouncementButton announcement={announcement} onDeleted={onDeleted} />
    </QueryClientProvider>,
  )
  return { onDeleted }
}

beforeEach(() => {
  deleteAnnouncementMock.mockResolvedValue(undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('DeleteAnnouncementButton', () => {
  it('открывает доступный диалог, закрывается по Escape и возвращает фокус', async () => {
    const user = userEvent.setup()
    renderButton()
    const trigger = screen.getByRole('button', { name: 'Удалить объявление «Новость»' })

    await user.click(trigger)

    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(within(dialog).getByText(/Новость/)).toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toHaveFocus()

    await user.keyboard('{Escape}')

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(trigger).toHaveFocus()
  })

  it('закрывается по клику на backdrop', async () => {
    const user = userEvent.setup()
    renderButton()
    await user.click(screen.getByRole('button', { name: /Удалить/ }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    const backdrop = dialog.parentElement as HTMLElement

    fireEvent.click(backdrop)

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('блокирует закрытие и показывает busy-состояние во время удаления', async () => {
    const deferred = createDeferred<void>()
    deleteAnnouncementMock.mockReturnValueOnce(deferred.promise)
    const user = userEvent.setup()
    const { onDeleted } = renderButton()
    const trigger = screen.getByRole('button', { name: /Удалить/ })
    await user.click(trigger)
    const dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    expect(within(dialog).getByRole('status')).toHaveTextContent('Удаление…')
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeDisabled()
    expect(within(dialog).getByRole('button', { name: 'Удалить' })).toBeDisabled()

    await user.keyboard('{Escape}')
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    fireEvent.click(dialog.parentElement as HTMLElement)
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    await act(async () => {
      deferred.resolve()
      await deferred.promise
    })

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
    expect(onDeleted).toHaveBeenCalledTimes(1)
    expect(trigger).toHaveFocus()
  })

  it('оставляет ошибку видимой в открытом диалоге и очищает её при повторном открытии', async () => {
    deleteAnnouncementMock
      .mockRejectedValueOnce(new Error('Сбой удаления'))
      .mockResolvedValueOnce(undefined)
    const user = userEvent.setup()
    renderButton()
    const trigger = screen.getByRole('button', { name: /Удалить/ })

    await user.click(trigger)
    let dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Ошибка: Сбой удаления')
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(deleteAnnouncementMock).toHaveBeenCalledTimes(1)

    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    await user.click(trigger)
    dialog = screen.getByRole('dialog', { name: 'Удалить объявление?' })
    expect(within(dialog).queryByRole('alert')).not.toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Удалить' })).toBeEnabled()

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteAnnouncementMock).toHaveBeenCalledTimes(2)
    })
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
  })
})
