import type {
  CreateStockpileInputDTO,
  StockpileDTO,
  StockpilePageDTO,
  UpdateStockpileInputDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

const maxPageSize = 100

export interface ListStockpilesParams {
  page?: number
  pageSize?: number
}

export async function listStockpiles(
  params: ListStockpilesParams = {},
): Promise<StockpilePageDTO> {
  const { page = 1, pageSize = 6 } = params
  const qs = new URLSearchParams({
    page: String(page),
    page_size: String(Math.min(Math.max(pageSize, 1), maxPageSize)),
  })
  return request<StockpilePageDTO>(`/api/stockpiles?${qs.toString()}`)
}

export async function getStockpile(id: number): Promise<StockpileDTO> {
  return request<StockpileDTO>(`/api/stockpiles/${id}`)
}

export async function createStockpile(
  input: CreateStockpileInputDTO,
): Promise<StockpileDTO> {
  return request<StockpileDTO>('/api/stockpiles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function updateStockpile(
  id: number,
  input: UpdateStockpileInputDTO,
): Promise<StockpileDTO> {
  return request<StockpileDTO>(`/api/stockpiles/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function deleteStockpile(id: number): Promise<void> {
  await request<void>(`/api/stockpiles/${id}`, { method: 'DELETE' })
}