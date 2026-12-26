// @vitest-environment jsdom

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ItemLocalizationDTO, StockpileDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { deleteStockpile, getStockpile } from '../../../shared/api/stockpile.ts'
import { listStockpileResources } from '../../../shared/api/stockpileResources.ts'
import { getItemLocalization } from '../../../shared/api/itemLocalizations.ts'
import StockpileOverviewPage from './StockpileOverviewPage.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  getStockpile: vi.fn(),
  deleteStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/stockpileResources.ts', () => ({
  listStockpileResources: vi.fn(),
}))

vi.mock('../../../shared/api/itemLocalizations.ts', () => ({
  getItemLocalization: vi.fn(),
}))

const getStockpileMock = vi.mocked(getStockpile)
const deleteStockpileMock = vi.mocked(deleteStockpile)
const listStockpileResourcesMock = vi.mocked(listStockpileResources)
const getItemLocalizationMock = vi.mocked(getItemLocalization)

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderOverview(path = '/stockpiles/7') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="stockpiles/:id" element={<StockpileOverviewPage />} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

const stockpile: StockpileDTO = {
  id: 7,
  name: 'Главный лагерь',
  dimension: 'Верхний мир',
  icon_name: 'minecraft:chest',
  x: 10,
  y: 20,
  z: -30,
  updated_at: new Date(2025, 0, 5, 12, 0, 0).toISOString(),
  item_count: 128,
  item_type_count: 5,
}

beforeEach(() => {
  getStockpileMock.mockResolvedValue(stockpile)
  deleteStockpileMock.mockResolvedValue(undefined)
  listStockpileResourcesMock.mockResolvedValue([])
  getItemLocalizationMock.mockImplementation(async (lang, itemId) => {
    const localization: ItemLocalizationDTO = {
      id: 1,
      lang,
      item_id: itemId,
      item_name: `Локализация ${itemId}`,
    }
    return localization
  })
})

afterEach(cleanup)

describe('StockpileOverviewPage', () => {
  it('показывает заголовок, инвентарь и информационный сайдбар склада', async () => {
    renderOverview()

    const aside = await screen.findByRole('complementary', {
      name: 'Сведения о складе',
    })
    expect(screen.getByText('Главный лагерь')).toBeInTheDocument()
    expect(screen.getByText(/Верхний мир · X \/ Y \/ Z/)).toBeInTheDocument()
    expect(screen.getByText('Инвентарь')).toBeInTheDocument()
    expect(within(aside).getByText('Верхний мир')).toBeInTheDocument()
    expect(within(aside).getByText(/10 \/ 20 \/ -30/)).toBeInTheDocument()
    expect(within(aside).getByText('128')).toBeInTheDocument()
    expect(within(aside).getByText('предметов')).toBeInTheDocument()
    expect(within(aside).getByText('5')).toBeInTheDocument()
    expect(within(aside).getByText('типов')).toBeInTheDocument()
    expect(within(aside).getByText('изменено 05.01.2025')).toBeInTheDocument()
  })

  it('показывает заглушки для пустых и невалидных полей склада', async () => {
    getStockpileMock.mockResolvedValue({
      ...stockpile,
      icon_name: '',
      dimension: '',
      x: Number.NaN,
      y: Number.NaN,
      z: Number.NaN,
      item_count: Number.NaN,
      item_type_count: Number.NaN,
      updated_at: '',
    })
    renderOverview()

    const aside = await screen.findByRole('complementary', {
      name: 'Сведения о складе',
    })
    expect(within(aside).getAllByText('—').length).toBeGreaterThan(0)
    expect(within(aside).getByText('Дата обновления не указана')).toBeInTheDocument()
    expect(aside).not.toHaveTextContent('NaN')
    expect(aside).not.toHaveTextContent('undefined')
    expect(aside).not.toHaveTextContent('Invalid Date')
    expect(aside.querySelector('svg')).toBeNull()
  })

  it('не показывает инвентарь, сайдбар и действие внесения до загрузки склада', () => {
    getStockpileMock.mockImplementation(() => new Promise<StockpileDTO>(() => {}))
    renderOverview()

    expect(screen.getByText('Загрузка данных склада…')).toBeInTheDocument()
    expect(screen.queryByText('Инвентарь')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о складе' }),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести ресурс' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
    expect(listStockpileResourcesMock).not.toHaveBeenCalled()
  })

  it('не показывает инвентарь, сайдбар и действие внесения при ошибке загрузки склада', async () => {
    getStockpileMock.mockRejectedValue(new Error('stockpiles: not found'))
    renderOverview()

    expect(await screen.findByText('Не удалось загрузить склад')).toBeInTheDocument()
    expect(screen.queryByText('Инвентарь')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о складе' }),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести ресурс' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'К складам' })).toBeInTheDocument()
  })

  it('показывает терминальное состояние 404 и ведёт к списку складов', async () => {
    const user = userEvent.setup()
    getStockpileMock.mockRejectedValue(new ApiError('склад не найден', 404))
    renderOverview('/stockpiles/999')

    expect(await screen.findByText('Склад не найден')).toBeInTheDocument()
    expect(
      screen.getByText(/Склад с идентификатором 999 не найден/),
    ).toBeInTheDocument()
    expect(screen.queryByText('Инвентарь')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о складе' }),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести ресурс' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'К складам' }))
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
  })

  it('не показывает инвентарь, сайдбар и действие внесения при некорректном идентификаторе', () => {
    renderOverview('/stockpiles/abc')

    expect(screen.getByText('Некорректный идентификатор склада.')).toBeInTheDocument()
    expect(getStockpileMock).not.toHaveBeenCalled()
    expect(screen.queryByText('Инвентарь')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('complementary', { name: 'Сведения о складе' }),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Внести ресурс' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Удалить' })).not.toBeInTheDocument()
  })

  it('переходит на страницу внесения ресурса при клике «Внести ресурс»', async () => {
    const user = userEvent.setup()
    renderOverview()

    await screen.findByRole('complementary', { name: 'Сведения о складе' })
    await user.click(screen.getByRole('button', { name: 'Внести ресурс' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7/deposit')
    })
  })

  it('переходит на страницу списания выбранного ресурса при клике «Списать»', async () => {
    const user = userEvent.setup()
    listStockpileResourcesMock.mockResolvedValue([
      {
        id: 1,
        stockpile_id: 7,
        item_id: 'minecraft:chest',
        item_count: 5,
      },
    ])
    renderOverview()

    await screen.findByRole('complementary', { name: 'Сведения о складе' })
    await user.click(
      await screen.findByRole('button', { name: 'minecraft:chest, 5 шт.' }),
    )
    await user.click(await screen.findByRole('button', { name: 'Списать' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent(
        '/stockpiles/7/withdraw/minecraft:chest',
      )
    })
  })

  it('переходит к списку складов при клике «К складам»', async () => {
    const user = userEvent.setup()
    renderOverview()

    await user.click(screen.getByRole('button', { name: 'К складам' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
  })

  it('удаляет склад после подтверждения и переходит к списку', async () => {
    const user = userEvent.setup()
    renderOverview()
    await screen.findByRole('complementary', { name: 'Сведения о складе' })

    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog', { name: 'Удалить склад?' })
    expect(
      within(dialog).getByText('Удалить склад «Главный лагерь»? Склад будет скрыт из списков.'),
    ).toBeInTheDocument()
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(deleteStockpileMock).toHaveBeenCalledWith(7)
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('показывает ошибку удаления склада и оставляет диалог открытым', async () => {
    deleteStockpileMock.mockRejectedValueOnce(new ApiError('missing', 404))
    const user = userEvent.setup()
    renderOverview()
    await screen.findByRole('complementary', { name: 'Сведения о складе' })

    await user.click(screen.getByRole('button', { name: 'Удалить' }))
    const dialog = await screen.findByRole('dialog', { name: 'Удалить склад?' })
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }))

    await waitFor(() => {
      expect(within(dialog).getByRole('alert')).toHaveTextContent(
        'Склад не найден. Возможно, он уже был удалён.',
      )
    })
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/7')
  })
})
