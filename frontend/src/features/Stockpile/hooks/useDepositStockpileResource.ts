import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ChangeStockpileResourceInputDTO } from '../../../shared/generated/dto.ts'
import { depositStockpileResource } from '../../../shared/api/stockpileResources.ts'
import { participantKeys, stockpileKeys, stockpileResourceKeys } from '../../../shared/api/keys.ts'

/** Мутация пополнения ресурса на складе; после успеха инвалидирует ресурсы склада, склады и участников. */
export function useDepositStockpileResource(stockpileId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: ChangeStockpileResourceInputDTO) =>
      depositStockpileResource(stockpileId, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.all })
      void queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.all })
      void queryClient.invalidateQueries({ queryKey: participantKeys.all })
    },
  })
}