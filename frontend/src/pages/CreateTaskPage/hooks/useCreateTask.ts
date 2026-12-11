import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { CreateTaskInputDTO, TaskDTO } from '../../../shared/generated/dto.ts'
import { createTask } from '../../../shared/api/tasks.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'

/** Мутация создания новой задачи с инвалидацией задач и проектов после успеха. */
export function useCreateTask() {
  const queryClient = useQueryClient()
  return useMutation<TaskDTO, Error, CreateTaskInputDTO>({
    mutationFn: (input: CreateTaskInputDTO) => createTask(input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.all })
      void queryClient.invalidateQueries({ queryKey: projectKeys.all })
    },
  })
}