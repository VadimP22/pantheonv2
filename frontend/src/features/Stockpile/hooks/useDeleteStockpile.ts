import { useMutation, useQueryClient } from '@tanstack/react-query'
import { deleteStockpile } from '../../../shared/api/stockpile.ts'
import {
  globalSearchKeys,
  stockpileKeys,
  stockpileResourceKeys,
  taskKeys,
} from '../../../shared/api/keys.ts'

export function useDeleteStockpile() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deleteStockpile(id),
    onSuccess: (_data, id) => {
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.detail(id) })
      void queryClient.invalidateQueries({
        queryKey: stockpileResourceKeys.forStockpile(id),
      })
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.details() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
      void queryClient.invalidateQueries({ queryKey: globalSearchKeys.all })
    },
  })
}
