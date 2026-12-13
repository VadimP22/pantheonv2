import type {
  ChangeStockpileResourceInputDTO,
  StockpileResourceDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

export interface ListStockpileResourcesParams {
  query?: string
}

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