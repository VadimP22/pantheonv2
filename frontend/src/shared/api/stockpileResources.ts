// Модуль fetch-обёрток для HTTP API ресурсов склада.
import type {
  ChangeStockpileResourceInputDTO,
  StockpileResourceDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

/** Параметры списка ресурсов склада. */
export interface ListStockpileResourcesParams {
  /** Поисковая подстрока; пустая/пробельная — параметр `query` на сервер не уходит. */
  query?: string
}

/**
 * Возвращает ресурсы склада, отсортированные по убыванию количества.
 * При непустом query (ожидается уже обрезанное значение от hook-слоя) —
 * серверный substring-поиск по названию/ID предмета: GET /api/stockpiles/{id}/resources?query=<q>.
 * Без query — полный список: GET /api/stockpiles/{id}/resources.
 */
export async function listStockpileResources(
  id: number,
  params?: ListStockpileResourcesParams,
): Promise<StockpileResourceDTO[]> {
  const search = new URLSearchParams()
  if (params?.query) {
    search.set('query', params.query)
  }
  const queryString = search.toString()
  return request<StockpileResourceDTO[]>(
    `/api/stockpiles/${id}/resources${queryString ? `?${queryString}` : ''}`,
  )
}

/**
 * Пополняет ресурс на складе. Возвращает актуальное состояние записи.
 * POST /api/stockpiles/{id}/resources/deposit
 */
export async function depositStockpileResource(
  id: number,
  input: ChangeStockpileResourceInputDTO,
): Promise<StockpileResourceDTO> {
  return request<StockpileResourceDTO>(`/api/stockpiles/${id}/resources/deposit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

/**
 * Списывает ресурс со склада. Успех = 204 без тела.
 * POST /api/stockpiles/{id}/resources/withdraw
 */
export async function withdrawStockpileResource(
  id: number,
  input: ChangeStockpileResourceInputDTO,
): Promise<void> {
  await request<void>(`/api/stockpiles/${id}/resources/withdraw`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}