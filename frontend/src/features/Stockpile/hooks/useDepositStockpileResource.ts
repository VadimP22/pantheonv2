import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ChangeStockpileResourceInputDTO } from '../../../shared/generated/dto.ts'
import { depositStockpileResource } from '../../../shared/api/stockpileResources.ts'
import { stockpileKeys, stockpileResourceKeys } from '../../../shared/api/keys.ts'

export function useDepositStockpileResource(stockpileId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: ChangeStockpileResourceInputDTO) =>
      depositStockpileResource(stockpileId, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.detail(stockpileId) })
      void queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.forStockpile(stockpileId) })
    },
  })
}
