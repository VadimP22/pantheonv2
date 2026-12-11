import { useMutation, useQueryClient } from '@tanstack/react-query'
import { deleteTask } from '../../../shared/api/tasks.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'

/** Мутация удаления задачи с инвалидацией задач и проектов. */
export function useDeleteTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deleteTask(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: taskKeys.all })
      void queryClient.invalidateQueries({ queryKey: projectKeys.all })
    },
  })
}