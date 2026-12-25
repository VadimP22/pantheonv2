// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import { ApiError } from '../../../shared/api/http.ts'
import { createStockpile } from '../../../shared/api/stockpile.ts'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import CreateStockpilePage from './CreateStockpilePage.tsx'

vi.mock('../../../shared/api/stockpile.ts', () => ({
  createStockpile: vi.fn(),
}))

vi.mock('../../../shared/api/itemCompletions.ts', () => ({
  getItemCompletions: vi.fn(),
}))

const createStockpileMock = vi.mocked(createStockpile)
const getItemCompletionsMock = vi.mocked(getItemCompletions)

function makeStockpile(overrides: Partial<StockpileDTO> = {}): StockpileDTO {
  return {
    id: 1,
    name: 'База',
    dimension: 'the_nether',
    icon_name: 'minecraft:chest',
    x: 10,
    y: 64,
    z: -5,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
    ...overrides,
  }
}

function LocationProbe() {
  const location = useLocation()
  return <span data-testid="pathname">{location.pathname}</span>
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/stockpiles/create']}>
        <Routes>
          <Route path="/stockpiles/create" element={<CreateStockpilePage />} />
          <Route path="/stockpiles/:id" element={<span>Страница склада</span>} />
          <Route path="/stockpiles" element={<span>Список складов</span>} />
        </Routes>
        <LocationProbe />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function setValue(input: HTMLElement, value: string) {
  fireEvent.change(input, { target: { value } })
}

async function selectIcon(user: ReturnType<typeof userEvent.setup>, query = 'chest') {
  const iconInput = screen.getByLabelText('Иконка')
  await user.click(iconInput)
  await user.type(iconInput, query)
  await screen.findByRole('option', { name: /minecraft:chest/ }, { timeout: 3000 })
  await user.keyboard('{ArrowDown}{Enter}')
  await waitFor(() => {
    expect(iconInput).toHaveValue('minecraft:chest')
  })
}

async function fillValidForm(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Название склада'), 'База')
  const dimension = screen.getByLabelText('Измерение')
  await user.clear(dimension)
  await user.type(dimension, 'the_nether')
  await selectIcon(user)
  setValue(screen.getByLabelText('X'), '-5')
  setValue(screen.getByLabelText('Y'), '64.5')
  setValue(screen.getByLabelText('Z'), '0')
}

beforeEach(() => {
  createStockpileMock.mockResolvedValue(makeStockpile())
  getItemCompletionsMock.mockResolvedValue({ items: ['minecraft:chest'], count: 1 })
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('CreateStockpilePage', () => {
  it('показывает метки и inline-ошибки без window.alert, фокусирует первое поле и ведёт aria-мост иконки', async () => {
    const user = userEvent.setup()
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => undefined)
    renderPage()

    expect(screen.getByLabelText('Название склада')).toBeInTheDocument()
    expect(screen.getByLabelText('Измерение')).toBeInTheDocument()
    expect(screen.getByLabelText('Иконка')).toBeInTheDocument()
    expect(screen.getByLabelText('X')).toBeInTheDocument()
    expect(screen.getByLabelText('Y')).toBeInTheDocument()
    expect(screen.getByLabelText('Z')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(alertSpy).not.toHaveBeenCalled()
    expect(createStockpileMock).not.toHaveBeenCalled()
    expect(screen.getByText('Укажите название склада.')).toBeInTheDocument()
    expect(screen.getByText('Укажите иконку.')).toBeInTheDocument()
    expect(screen.getByText('Укажите координату X.')).toBeInTheDocument()
    expect(screen.getByText('Укажите координату Y.')).toBeInTheDocument()
    expect(screen.getByText('Укажите координату Z.')).toBeInTheDocument()
    expect(screen.queryByText('Укажите измерение.')).not.toBeInTheDocument()

    const nameInput = screen.getByLabelText('Название склада')
    const iconInput = screen.getByLabelText('Иконка')
    expect(nameInput).toHaveFocus()
    expect(nameInput).toHaveAttribute('aria-invalid', 'true')
    expect(nameInput).toHaveAttribute('aria-describedby', 'create-stockpile-name-error')
    expect(iconInput).toHaveAttribute('aria-invalid', 'true')
    expect(iconInput).toHaveAttribute('aria-describedby', 'create-stockpile-icon-error')
    expect(screen.getAllByRole('alert')).toHaveLength(5)

    await selectIcon(user)
    await waitFor(() => {
      expect(iconInput).not.toHaveAttribute('aria-invalid')
      expect(iconInput).not.toHaveAttribute('aria-describedby')
    })
  })

  it('создаёт склад с отрицательными и дробными координатами и переходит на id из ответа', async () => {
    const user = userEvent.setup()
    const deferred = createDeferred<StockpileDTO>()
    createStockpileMock.mockImplementationOnce(() => deferred.promise)
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(createStockpileMock).toHaveBeenCalledWith({
      name: 'База',
      dimension: 'the_nether',
      icon_name: 'minecraft:chest',
      x: -5,
      y: 64.5,
      z: 0,
    })
    expect(screen.getByRole('button', { name: 'Создать' })).toBeDisabled()

    deferred.resolve(makeStockpile({ id: 42 }))
    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles/42')
    })
  })

  it('показывает inline-ошибку вне диапазона и фокусирует её поле, не полагаясь на текст number-инпута', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.type(screen.getByLabelText('Название склада'), 'База')
    await selectIcon(user)
    const xInput = screen.getByLabelText('X')
    setValue(xInput, '99999999')
    setValue(screen.getByLabelText('Y'), '64')
    setValue(screen.getByLabelText('Z'), '0')

    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(createStockpileMock).not.toHaveBeenCalled()
    expect(xInput).toHaveAttribute('aria-invalid', 'true')
    expect(xInput).toHaveFocus()
    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('показывает ошибку пустой координаты при очистке поля', async () => {
    const user = userEvent.setup()
    renderPage()

    await user.type(screen.getByLabelText('Название склада'), 'База')
    await selectIcon(user)
    setValue(screen.getByLabelText('X'), '')
    setValue(screen.getByLabelText('Y'), '64')
    setValue(screen.getByLabelText('Z'), '0')
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(createStockpileMock).not.toHaveBeenCalled()
    expect(screen.getByLabelText('X')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByLabelText('X')).toHaveFocus()
  })

  it.each([
    [400, 'Не удалось создать склад: проверьте введённые данные и попробуйте ещё раз.'],
    [409, 'Не удалось создать склад: конфликт при сохранении. Проверьте данные и попробуйте ещё раз.'],
    [500, 'Не удалось создать склад. Попробуйте ещё раз.'],
  ])('показывает дружелюбную серверную ошибку %s', async (status, expectedMessage) => {
    const user = userEvent.setup()
    createStockpileMock.mockRejectedValueOnce(
      new ApiError('некорректные данные склада', status),
    )
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(expectedMessage)
    expect(screen.queryByText('некорректные данные склада')).not.toBeInTheDocument()
    expect(screen.getByLabelText('Название склада')).toBeInTheDocument()
  })

  it('возвращается к списку складов при некорректном id в ответе', async () => {
    const user = userEvent.setup()
    createStockpileMock.mockResolvedValueOnce(makeStockpile({ id: Number.NaN }))
    renderPage()

    await fillValidForm(user)
    await user.click(screen.getByRole('button', { name: 'Создать' }))

    await waitFor(() => {
      expect(screen.getByTestId('pathname')).toHaveTextContent('/stockpiles')
    })
  })
})
