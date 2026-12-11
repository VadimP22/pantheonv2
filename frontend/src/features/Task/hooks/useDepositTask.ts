import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { DepositTaskInputDTO } from '../../../shared/generated/dto.ts'
import { depositTask } from '../../../shared/api/tasks.ts'
import { participantKeys, projectKeys, stockpileKeys, stockpileResourceKeys, taskKeys } from '../../../shared/api/keys.ts'

/** Мутация внесения ресурса в задачу; после успеха инвалидирует задачи, склады и их ресурсы, участников и проекты. */
export function useDepositTask(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: DepositTaskInputDTO) => depositTask(id, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.all })
      void queryClient.invalidateQueries({ queryKey: stockpileKeys.all })
      void queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.all })
      void queryClient.invalidateQueries({ queryKey: participantKeys.all })
      void queryClient.invalidateQueries({ queryKey: projectKeys.all })
    },
  })
}
