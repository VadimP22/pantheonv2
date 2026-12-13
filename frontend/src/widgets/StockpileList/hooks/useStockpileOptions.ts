import { useQuery } from '@tanstack/react-query'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import { stockpileKeys } from '../../../shared/api/keys.ts'

export function useStockpileOptions() {
  return useQuery({
    queryKey: stockpileKeys.list({ page: 1, pageSize: 100 }),
    queryFn: () => listStockpiles({ page: 1, pageSize: 100 }),
  })
}