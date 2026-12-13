import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ChangeStockpileResourceInputDTO } from '../../../shared/generated/dto.ts'
import { withdrawStockpileResource } from '../../../shared/api/stockpileResources.ts'
import { stockpileKeys, stockpileResourceKeys } from '../../../shared/api/keys.ts'

export function useWithdrawStockpileResource(stockpileId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: ChangeStockpileResourceInputDTO) =>
      withdrawStockpileResource(stockpileId, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.all })
      void queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.all })
    },
  })
}