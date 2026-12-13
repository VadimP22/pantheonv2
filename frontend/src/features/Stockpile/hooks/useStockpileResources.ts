import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { listStockpileResources } from '../../../shared/api/stockpileResources.ts'
import { stockpileResourceKeys } from '../../../shared/api/keys.ts'

export function useStockpileResources(stockpileId: number, query?: string) {
  const trimmed = (query ?? '').trim()
  return useQuery({
    queryKey: stockpileResourceKeys.list(stockpileId, trimmed || undefined),
    queryFn: () =>
      listStockpileResources(stockpileId, trimmed ? { query: trimmed } : undefined),
    enabled: Number.isFinite(stockpileId) && stockpileId > 0,
    placeholderData: keepPreviousData,
  })
}
