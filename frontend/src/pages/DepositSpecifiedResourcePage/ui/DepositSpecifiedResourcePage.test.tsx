// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO, StockpileResourceDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { getStockpile } from '../../../shared/api/stockpile.ts'
import { depositStockpileResource } from '../../../shared/api/stockpileResources.ts'
import DepositSpecifiedResourcePage from './DepositSpecifiedResourcePage.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  depositStockpileResource: vi.fn(),
  withdrawStockpileResource: vi.fn(),
  listStockpileResources: vi.fn(),
}))

const getStockpileMock = vi.mocked(getStockpile)
const depositStockpileResourceMock = vi.mocked(depositStockpileResource)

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

const depositedResource: StockpileResourceDTO = {
  id: 1,
  stockpile_id: 7,
  item_id: 'minecraft:chest',
  item_count: 1,
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage(path = '/stockpiles/7/deposit/minecraft:chest') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/stockpiles/:id/deposit/:item_id" element={<DepositSpecifiedResourcePage />} />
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
  depositStockpileResourceMock.mockResolvedValue(depositedResource)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('DepositSpecifiedResourcePage', () => {
  it('показывает метку количества и статический preview без кнопки', async () => {
    const user = userEvent.setup()
    renderPage()

    await screen.findByText('Внести ресурс «minecraft:chest» на склад «Главный лагерь»')
    const countInput = screen.getByLabelText('Количество')
    expect(countInput).toHaveValue(1)
    expect(screen.queryByRole('button', { name: /minecraft:chest/ })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Внести' })).not.toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Внести' }))
    await waitFor(() => {
      expect(depositStockpileResourceMock).toHaveBeenCalledWith(7, {
        item_id: 'minecraft:chest',
        count: 1,
      })
    })
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })

  it('валидирует количество и отправляет только корректное значение', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByLabelText('Количество')

    const countInput = screen.getByLabelText('Количество')
    const submitButton = screen.getByRole('button', { name: 'Внести' })
    for (const value of ['', '0', '-5', '1.9', '1000000001']) {
      fireEvent.change(countInput, { target: { value } })
      expect(await screen.findByRole('alert')).toBeInTheDocument()
      expect(countInput).toHaveAttribute('aria-invalid', 'true')
      expect(submitButton).toBeDisabled()
    }
    expect(depositStockpileResourceMock).not.toHaveBeenCalled()

    fireEvent.change(countInput, { target: { value: '25' } })
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
    await user.click(submitButton)
    await waitFor(() => {
      expect(depositStockpileResourceMock).toHaveBeenCalledWith(7, {
        item_id: 'minecraft:chest',
        count: 25,
      })
    })
  })

  it('блокирует отправку и поле на время запроса', async () => {
    const user = userEvent.setup()
    const deferred = createDeferred<StockpileResourceDTO>()
    depositStockpileResourceMock.mockImplementationOnce(() => deferred.promise)
    renderPage()
    await screen.findByLabelText('Количество')

    await user.click(screen.getByRole('button', { name: 'Внести' }))
    expect(screen.getByLabelText('Количество')).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Внести' })).toBeDisabled()

    deferred.resolve(depositedResource)
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })

  it('показывает inline-ошибку мутации', async () => {
    const user = userEvent.setup()
    depositStockpileResourceMock.mockRejectedValueOnce(
      new ApiError('некорректные данные ресурса', 400),
    )
    renderPage()
    await screen.findByLabelText('Количество')

    await user.click(screen.getByRole('button', { name: 'Внести' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось внести ресурс: проверьте выбранный предмет и количество.',
    )
    expect(screen.getByLabelText('Количество')).toBeInTheDocument()
  })

  it('показывает терминальное состояние 404 без формы и ведёт к складам', async () => {
    const user = userEvent.setup()
    getStockpileMock.mockRejectedValue(new ApiError('склад не найден', 404))
    renderPage('/stockpiles/999/deposit/minecraft:chest')

    expect(await screen.findByText('Склад не найден')).toBeInTheDocument()
    expect(screen.getByText(/Склад с идентификатором 999 не найден/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'К складам' }))
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
  })

  it('показывает статус загрузки без формы и затем форму', async () => {
    const deferred = createDeferred<StockpileDTO>()
    getStockpileMock.mockImplementationOnce(() => deferred.promise)
    renderPage()

    expect(screen.getByText('Загрузка данных склада…')).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()

    deferred.resolve(stockpile)
    await screen.findByLabelText('Количество')
    expect(screen.getByRole('button', { name: 'Внести' })).not.toBeDisabled()
  })

  it('показывает ошибку некорректного id без запроса склада', () => {
    renderPage('/stockpiles/abc/deposit/minecraft:chest')

    expect(screen.getByText('Некорректный идентификатор склада.')).toBeInTheDocument()
    expect(getStockpileMock).not.toHaveBeenCalled()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
  })
})
