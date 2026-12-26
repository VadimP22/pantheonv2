// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO, StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { getStockpile } from '../../../shared/api/stockpile.ts'
import {
  listStockpileResources,
  withdrawStockpileResource,
} from '../../../shared/api/stockpileResources.ts'
import WithdrawSpecifiedResourcePage from './WithdrawSpecifiedResourcePage.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  listStockpileResources: vi.fn(),
  withdrawStockpileResource: vi.fn(),
}))

const getStockpileMock = vi.mocked(getStockpile)
const listStockpileResourcesMock = vi.mocked(listStockpileResources)
const withdrawStockpileResourceMock = vi.mocked(withdrawStockpileResource)

const stockpile: StockpileDTO = {
  id: 7,
  name: 'Главный лагерь',
  dimension: 'overworld',
  icon_name: 'minecraft:chest',
  x: 0,
  y: 64,
  z: 0,
  updated_at: '2026-01-01T00:00:00Z',
  item_count: 0,
  item_type_count: 0,
}

const resource: StockpileResourceDTO = {
  id: 1,
  stockpile_id: 7,
  item_id: 'minecraft:chest',
  item_count: 10,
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

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage(path = '/stockpiles/7/withdraw/minecraft:chest') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route
            path="/stockpiles/:id/withdraw/:item_id"
            element={<WithdrawSpecifiedResourcePage />}
          />
          <Route
            path="/stockpiles/:id/withdraw"
            element={<WithdrawSpecifiedResourcePage />}
          />
          <Route path="/stockpiles/:id" element={<span>Страница склада</span>} />
          <Route path="/stockpiles" element={<span>Список складов</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  getStockpileMock.mockResolvedValue(stockpile)
  listStockpileResourcesMock.mockResolvedValue([resource])
  withdrawStockpileResourceMock.mockResolvedValue(undefined)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('WithdrawSpecifiedResourcePage', () => {
  it('показывает метку количества, остаток и статический preview без кнопки', async () => {
    const user = userEvent.setup()
    renderPage()

    await screen.findByText('Списать ресурс «minecraft:chest» со склада «Главный лагерь»')
    expect(screen.getByText('Главная / Склады / Обзор / Списание ресурса')).toBeInTheDocument()
    expect(screen.getByText('Главный лагерь')).toBeInTheDocument()
    const countInput = screen.getByLabelText('Количество')
    expect(countInput).toHaveValue(1)
    expect(screen.getByText('Доступно: 10')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /minecraft:chest/ })).not.toBeInTheDocument()
    const submitButton = screen.getByRole('button', { name: 'Списать' })
    expect(submitButton).not.toBeDisabled()

    await user.click(submitButton)
    await waitFor(() => {
      expect(withdrawStockpileResourceMock).toHaveBeenCalledWith(7, {
        item_id: 'minecraft:chest',
        count: 1,
      })
    })
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })

  it('валидирует количество с учётом доступного остатка и отправляет корректное значение', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Количество')

    const countInput = screen.getByLabelText('Количество')
    const submitButton = screen.getByRole('button', { name: 'Списать' })
    for (const value of ['', '0', '-5', '1.9', '1000000001']) {
      fireEvent.change(countInput, { target: { value } })
      expect(await screen.findByRole('alert')).toBeInTheDocument()
      expect(countInput).toHaveAttribute('aria-invalid', 'true')
      expect(submitButton).toBeDisabled()
    }
    expect(withdrawStockpileResourceMock).not.toHaveBeenCalled()

    fireEvent.change(countInput, { target: { value: '11' } })
    expect(await screen.findByText('Недостаточно ресурсов: доступно 10.')).toBeInTheDocument()
    expect(countInput).toHaveAttribute('aria-invalid', 'true')
    expect(submitButton).toBeDisabled()

    fireEvent.change(countInput, { target: { value: '10' } })
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
    expect(submitButton).not.toBeDisabled()
    await user.click(submitButton)
    await waitFor(() => {
      expect(withdrawStockpileResourceMock).toHaveBeenCalledWith(7, {
        item_id: 'minecraft:chest',
        count: 10,
      })
    })
  })

  it('показывает нулевой остаток и блокирует списание, если ресурса нет на складе', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock.mockResolvedValueOnce([
      { ...resource, id: 2, item_id: 'minecraft:dirt', item_count: 5 },
    ])
    renderPage()
    await screen.findByLabelText('Количество')

    expect(screen.getByText('Доступно: 0')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('Недостаточно ресурсов: доступно 0.')
    const countInput = screen.getByLabelText('Количество')
    expect(countInput).toHaveAttribute('aria-invalid', 'true')
    const submitButton = screen.getByRole('button', { name: 'Списать' })
    expect(submitButton).toBeDisabled()
    await user.click(submitButton)
    expect(withdrawStockpileResourceMock).not.toHaveBeenCalled()
  })

  it('блокирует отправку при пустом item_id', async () => {
    renderPage('/stockpiles/7/withdraw')
    await screen.findByLabelText('Количество')

    const submitButton = screen.getByRole('button', { name: 'Списать' })
    expect(submitButton).toBeDisabled()

    const form = screen.getByLabelText('Количество').closest('form')
    expect(form).not.toBeNull()
    if (form) fireEvent.submit(form)
    expect(withdrawStockpileResourceMock).not.toHaveBeenCalled()
  })

  it('блокирует отправку и поле на время запроса', async () => {
    const user = userEvent.setup()
    const deferred = createDeferred<void>()
    withdrawStockpileResourceMock.mockImplementationOnce(() => deferred.promise)
    renderPage()
    await screen.findByLabelText('Количество')

    await user.click(screen.getByRole('button', { name: 'Списать' }))
    expect(screen.getByLabelText('Количество')).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Списать' })).toBeDisabled()

    deferred.resolve(undefined)
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })

  it('показывает inline-ошибку 400 без перезапроса ресурсов и сбрасывает её при изменении количества', async () => {
    const user = userEvent.setup()
    withdrawStockpileResourceMock.mockRejectedValueOnce(
      new ApiError('некорректные данные ресурса', 400),
    )
    renderPage()
    await screen.findByLabelText('Количество')

    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(1)
    await user.click(screen.getByRole('button', { name: 'Списать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось списать ресурс: проверьте количество.',
    )
    expect(screen.getByLabelText('Количество')).toBeInTheDocument()
    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(1)

    fireEvent.change(screen.getByLabelText('Количество'), { target: { value: '2' } })
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
  })

  it('обновляет остаток после ошибки 409 и сохраняет серверную ошибку', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock
      .mockResolvedValueOnce([{ ...resource, item_count: 10 }])
      .mockResolvedValueOnce([{ ...resource, item_count: 4 }])
    withdrawStockpileResourceMock.mockRejectedValueOnce(
      new ApiError('недостаточно ресурсов для списания', 409),
    )
    renderPage()
    await screen.findByText('Доступно: 10')

    fireEvent.change(screen.getByLabelText('Количество'), { target: { value: '10' } })
    await user.click(screen.getByRole('button', { name: 'Списать' }))

    expect(
      await screen.findByText('Не удалось списать ресурс: недостаточно ресурсов для списания.'),
    ).toBeInTheDocument()
    expect(await screen.findByText('Доступно: 4')).toBeInTheDocument()
    expect(screen.getByText('Недостаточно ресурсов: доступно 4.')).toBeInTheDocument()
    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(2)
    expect(screen.getByLabelText('Количество')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('button', { name: 'Списать' })).toBeDisabled()
  })

  it('сохраняет форму и серверную ошибку при неудачном обновлении остатка после 409', async () => {
    const user = userEvent.setup()
    const refreshDeferred = createDeferred<StockpileResourceDTO[]>()
    listStockpileResourcesMock
      .mockResolvedValueOnce([{ ...resource, item_count: 10 }])
      .mockImplementationOnce(() => refreshDeferred.promise)
    withdrawStockpileResourceMock.mockRejectedValueOnce(
      new ApiError('недостаточно ресурсов для списания', 409),
    )
    renderPage()
    await screen.findByText('Доступно: 10')

    fireEvent.change(screen.getByLabelText('Количество'), { target: { value: '10' } })
    await user.click(screen.getByRole('button', { name: 'Списать' }))
    await waitFor(() => {
      expect(listStockpileResourcesMock).toHaveBeenCalledTimes(2)
    })

    await act(async () => {
      refreshDeferred.reject(new Error('refresh failed'))
      await refreshDeferred.promise.catch(() => undefined)
    })

    expect(
      await screen.findByText('Не удалось списать ресурс: недостаточно ресурсов для списания.'),
    ).toBeInTheDocument()
    expect(screen.getByText('Доступно: 10')).toBeInTheDocument()
    expect(screen.getByLabelText('Количество')).toBeInTheDocument()
    expect(screen.queryByText('Не удалось загрузить ресурсы склада.')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Списать' })).not.toBeDisabled()
  })

  it('показывает загрузку склада без формы и затем форму', async () => {
    const deferredStockpile = createDeferred<StockpileDTO>()
    getStockpileMock.mockImplementationOnce(() => deferredStockpile.promise)
    renderPage()

    expect(screen.getByText('Загрузка данных склада…')).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Списать' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'К складам' })).toBeInTheDocument()

    deferredStockpile.resolve(stockpile)
    await screen.findByLabelText('Количество')
    expect(screen.getByText('Доступно: 10')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Списать' })).not.toBeDisabled()
  })

  it('показывает загрузку ресурсов при загруженном складе и затем форму', async () => {
    const deferredResources = createDeferred<StockpileResourceDTO[]>()
    listStockpileResourcesMock.mockImplementationOnce(() => deferredResources.promise)
    renderPage()

    await screen.findByText('Списать ресурс «minecraft:chest» со склада «Главный лагерь»')
    expect(screen.getByRole('status')).toHaveTextContent('Загрузка ресурсов склада…')
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Списать' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Отмена' })).toBeInTheDocument()

    deferredResources.resolve([resource])
    await screen.findByLabelText('Количество')
    expect(screen.getByText('Доступно: 10')).toBeInTheDocument()
  })

  it('показывает ошибку загрузки ресурсов и восстанавливается по Повторить', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock
      .mockRejectedValueOnce(new Error('resources fail'))
      .mockResolvedValueOnce([resource])
    renderPage()

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось загрузить ресурсы склада.',
    )
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Списать' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    await screen.findByLabelText('Количество')
    expect(screen.getByText('Доступно: 10')).toBeInTheDocument()
    expect(listStockpileResourcesMock).toHaveBeenCalledTimes(2)
  })

  it('показывает терминальное состояние 404 без формы и ведёт к складам', async () => {
    const user = userEvent.setup()
    getStockpileMock.mockRejectedValue(new ApiError('склад не найден', 404))
    renderPage('/stockpiles/999/withdraw/minecraft:chest')

    expect(await screen.findByText('Склад не найден')).toBeInTheDocument()
    expect(screen.getByText(/Склад с идентификатором 999 не найден/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Списать' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'К складам' }))
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
  })

  it('показывает ошибку некорректного id без запросов склада и ресурсов', () => {
    renderPage('/stockpiles/abc/withdraw/minecraft:chest')

    expect(screen.getByText('Некорректный идентификатор склада.')).toBeInTheDocument()
    expect(getStockpileMock).not.toHaveBeenCalled()
    expect(listStockpileResourcesMock).not.toHaveBeenCalled()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Списать' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'К складам' })).toBeInTheDocument()
  })

  it('возвращается на страницу склада по Отмена', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Количество')

    await user.click(screen.getByRole('button', { name: 'Отмена' }))
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })
})
