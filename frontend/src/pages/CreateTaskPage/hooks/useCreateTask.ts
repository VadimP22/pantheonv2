import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { CreateTaskInputDTO, TaskDTO } from '../../../shared/generated/dto.ts'
import { createTask } from '../../../shared/api/tasks.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'

export function useCreateTask() {
  const queryClient = useQueryClient()
  return useMutation<TaskDTO, Error, CreateTaskInputDTO>({
    mutationFn: (input: CreateTaskInputDTO) => createTask(input),
    onSuccess: (data, variables) => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
      const projectId = data?.project_id ?? variables.project_id
      if (projectId != null) {
        void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
        void queryClient.invalidateQueries({ queryKey: projectKeys.detail(projectId) })
        void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
        void queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
      }
    },
  })
}
