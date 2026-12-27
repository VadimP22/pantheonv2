import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { DepositTaskInputDTO } from '../../../shared/generated/dto.ts'
import { depositTask } from '../../../shared/api/tasks.ts'
import { participantKeys, projectKeys, stockpileKeys, stockpileResourceKeys, taskKeys } from '../../../shared/api/keys.ts'

export function useDepositTask(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: DepositTaskInputDTO) => depositTask(id, input),
    onSuccess: (data) => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.detail(id) })
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
      void queryClient.invalidateQueries({ queryKey: participantKeys.me(id) })
      void queryClient.invalidateQueries({ queryKey: participantKeys.count(id) })
      if (data.project_id != null) {
        void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
        void queryClient.invalidateQueries({ queryKey: projectKeys.detail(data.project_id) })
        void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
        void queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
      }
      if (data.stockpile_id != null) {
        void queryClient.invalidateQueries({ queryKey: stockpileKeys.lists() })
        void queryClient.invalidateQueries({ queryKey: stockpileKeys.detail(data.stockpile_id) })
        void queryClient.invalidateQueries({
          queryKey: stockpileResourceKeys.forStockpile(data.stockpile_id),
        })
      }
    },
  })
}
