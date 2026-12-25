// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../shared/api/http.ts'
import { deleteStockpile } from '../../../shared/api/stockpile.ts'
import StockpileDeleteAction from './StockpileDeleteAction.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  deleteStockpile: vi.fn(),
}))

const deleteStockpileMock = vi.mocked(deleteStockpile)

const stockpile = {
  id: 7,
  name: 'Главный лагерь',
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderAction() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/stockpiles/7']}>
        <StockpileDeleteAction stockpile={stockpile} />
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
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

beforeEach(() => {
  deleteStockpileMock.mockResolvedValue(undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('StockpileDeleteAction', () => {
  it('открывает доступный диалог, закрывается по Escape и возвращает фокус', async () => {
    const user = userEvent.setup()
    renderAction()
    const trigger = screen.getByRole('button', { name: 'Удалить' })

    await user.click(trigger)

    const dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(
      within(dialog).getByText('Удалить склад «Главный лагерь»? Склад будет скрыт из списков.'),
    ).toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toHaveFocus()

    await user.keyboard('{Escape}')

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(trigger).toHaveFocus()
    expect(deleteStockpileMock).not.toHaveBeenCalled()
  })

  it('закрывается по отмене и клику на backdrop без запроса', async () => {
    const user = userEvent.setup()
    renderAction()
    const trigger = screen.getByRole('button', { name: 'Удалить' })

    await user.click(trigger)
    let dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(trigger).toHaveFocus()

    await user.click(trigger)
    dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    fireEvent.click(dialog.parentElement as HTMLElement)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(deleteStockpileMock).not.toHaveBeenCalled()
  })

  it('удаляет склад после подтверждения и переходит к списку', async () => {
    const user = userEvent.setup()
    renderAction()
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteStockpileMock).toHaveBeenCalledWith(7)
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
  })

  it('блокирует диалог во время удаления и показывает статус', async () => {
    const deferred = createDeferred<void>()
    deleteStockpileMock.mockReturnValueOnce(deferred.promise)
    const user = userEvent.setup()
    renderAction()
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    const cancelButton = within(dialog).getByRole('button', { name: 'Отмена' })
    await waitFor(() => expect(cancelButton).toHaveFocus())
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(dialog).toHaveAttribute('aria-busy', 'true')
      expect(within(dialog).getByRole('status')).toHaveTextContent('Удаление…')
      expect(within(dialog).getByRole('button', { name: 'Удалить' })).toBeDisabled()
      expect(cancelButton).toBeDisabled()
    })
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
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
  })

  it.each([
    [new ApiError('missing', 404), 'Склад не найден. Возможно, он уже был удалён.'],
    [new Error('boom'), 'Не удалось удалить склад. Попробуйте ещё раз.'],
  ])('показывает ошибку удаления %s и оставляет диалог открытым', async (error, message) => {
    deleteStockpileMock.mockRejectedValueOnce(error)
    const user = userEvent.setup()
    renderAction()
    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(within(dialog).getByRole('alert')).toHaveTextContent(message)
    })
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
  })

  it('очищает ошибку при повторном открытии диалога', async () => {
    deleteStockpileMock
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValueOnce(undefined)
    const user = userEvent.setup()
    renderAction()
    const trigger = screen.getByRole('button', { name: 'Удалить' })

    await user.click(trigger)
    let dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      'Не удалось удалить склад. Попробуйте ещё раз.',
    )
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    await user.click(trigger)
    dialog = screen.getByRole('dialog', { name: 'Удалить склад?' })
    expect(within(dialog).queryByRole('alert')).not.toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Удалить' })).toBeEnabled()

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))
    await waitFor(() => {
      expect(deleteStockpileMock).toHaveBeenCalledTimes(2)
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
  })
})
