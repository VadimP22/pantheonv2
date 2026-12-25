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
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import DepositResourcePage from './DepositResourcePage.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  depositStockpileResource: vi.fn(),
  withdrawStockpileResource: vi.fn(),
  listStockpileResources: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const getStockpileMock = vi.mocked(getStockpile)
const depositStockpileResourceMock = vi.mocked(depositStockpileResource)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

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

function renderPage(path = '/stockpiles/7/deposit') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/stockpiles/:id/deposit" element={<DepositResourcePage />} />
          <Route path="/stockpiles/:id" element={<span>Страница склада</span>} />
          <Route path="/stockpiles" element={<span>Список складов</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

async function chooseItem(user: ReturnType<typeof userEvent.setup>) {
  const itemInput = screen.getByLabelText('Предмет')
  await user.click(itemInput)
  await user.type(itemInput, 'chest')
  await screen.findByRole('option', { name: /minecraft:chest/ }, { timeout: 3000 })
  await user.keyboard('{ArrowDown}{Enter}')
  await waitFor(() => {
    expect(itemInput).toHaveValue('minecraft:chest')
  })
}

beforeEach(() => {
  getStockpileMock.mockResolvedValue(stockpile)
  depositStockpileResourceMock.mockResolvedValue(depositedResource)
  getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:chest'], count: 1 })
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('DepositResourcePage', () => {
  it('показывает метки, выбирает предмет с клавиатуры и вносит ресурс', async () => {
    const user = userEvent.setup()
    renderPage()

    await screen.findByText('Внести ресурс на склад «Главный лагерь»')
    expect(screen.getByLabelText('Предмет')).toBeInTheDocument()
    expect(screen.getByLabelText('Количество')).toHaveValue(1)

    await chooseItem(user)
    const submitButton = screen.getByRole('button', { name: 'Внести' })
    expect(submitButton).not.toBeDisabled()
    await user.click(submitButton)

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

  it('не отправляет невалидное количество и принимает валидное', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByText('Внести ресурс на склад «Главный лагерь»')
    await chooseItem(user)

    const countInput = screen.getByLabelText('Количество')
    const submitButton = screen.getByRole('button', { name: 'Внести' })

    for (const value of ['', '0', '-5', '1.9', '1000000001']) {
      fireEvent.change(countInput, { target: { value } })
      expect(await screen.findByRole('alert')).toBeInTheDocument()
      expect(countInput).toHaveAttribute('aria-invalid', 'true')
      expect(submitButton).toBeDisabled()
    }
    expect(depositStockpileResourceMock).not.toHaveBeenCalled()

    fireEvent.change(countInput, { target: { value: '64' } })
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
    expect(countInput).toHaveAttribute('aria-invalid', 'false')
    expect(submitButton).not.toBeDisabled()
    await user.click(submitButton)

    await waitFor(() => {
      expect(depositStockpileResourceMock).toHaveBeenCalledWith(7, {
        item_id: 'minecraft:chest',
        count: 64,
      })
    })
  })

  it('блокирует отправку и поля во время запроса', async () => {
    const user = userEvent.setup()
    const deferred = createDeferred<StockpileResourceDTO>()
    depositStockpileResourceMock.mockImplementationOnce(() => deferred.promise)
    renderPage()
    await screen.findByText('Внести ресурс на склад «Главный лагерь»')
    await chooseItem(user)

    await user.click(screen.getByRole('button', { name: 'Внести' }))

    expect(screen.getByRole('button', { name: 'Внести' })).toBeDisabled()
    expect(screen.getByLabelText('Количество')).toBeDisabled()
    expect(screen.getByLabelText('Предмет')).toBeDisabled()

    deferred.resolve(depositedResource)
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
    })
  })

  it('показывает inline-ошибку мутации и оставляет форму доступной', async () => {
    const user = userEvent.setup()
    depositStockpileResourceMock.mockRejectedValueOnce(
      new ApiError('некорректные данные ресурса', 400),
    )
    renderPage()
    await screen.findByText('Внести ресурс на склад «Главный лагерь»')
    await chooseItem(user)

    await user.click(screen.getByRole('button', { name: 'Внести' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Не удалось внести ресурс: проверьте выбранный предмет и количество.',
    )
    expect(screen.getByLabelText('Количество')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7/deposit')
  })

  it('показывает терминальное состояние 404 без формы и ведёт к складам', async () => {
    const user = userEvent.setup()
    getStockpileMock.mockRejectedValue(new ApiError('склад не найден', 404))
    renderPage('/stockpiles/999/deposit')

    expect(await screen.findByText('Склад не найден')).toBeInTheDocument()
    expect(screen.getByText(/Склад с идентификатором 999 не найден/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Предмет')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'К складам' }))
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
  })

  it('показывает терминальное состояние при прочей ошибке загрузки склада', async () => {
    getStockpileMock.mockRejectedValue(new Error('internal error'))
    renderPage()

    expect(await screen.findByText('Не удалось загрузить склад')).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
  })

  it('показывает ошибку некорректного id и не запрашивает склад', async () => {
    renderPage('/stockpiles/abc/deposit')

    expect(screen.getByText('Некорректный идентификатор склада.')).toBeInTheDocument()
    expect(getStockpileMock).not.toHaveBeenCalled()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()
  })

  it('показывает статус загрузки без формы, затем форму без активной отправки', async () => {
    const deferred = createDeferred<StockpileDTO>()
    getStockpileMock.mockImplementationOnce(() => deferred.promise)
    renderPage()

    expect(screen.getByText('Загрузка данных склада…')).toBeInTheDocument()
    expect(screen.queryByLabelText('Количество')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести' })).not.toBeInTheDocument()

    deferred.resolve(stockpile)
    await screen.findByLabelText('Количество')
    expect(screen.getByRole('button', { name: 'Внести' })).toBeDisabled()
  })
})
