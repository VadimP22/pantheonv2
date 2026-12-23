import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { TaskDTO, UpdateTaskInputDTO } from '../../../shared/generated/dto.ts'
import { updateTask } from '../../../shared/api/tasks.ts'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'

export interface UpdateTaskVariables {
  id: number
  input: UpdateTaskInputDTO
  previousProjectId?: number | null
}

export function useUpdateTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: UpdateTaskVariables) => updateTask(id, input),
    onSuccess: (data, variables) => {
      const { id, previousProjectId } = variables
      void queryClient.invalidateQueries({ queryKey: taskKeys.detail(id) })
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })

      const oldProjectId =
        previousProjectId ??
        queryClient.getQueryData<TaskDTO>(taskKeys.detail(id))?.project_id ??
        null
      const newProjectId = data.project_id ?? null
      const affected = new Set<number>()
      if (oldProjectId != null && oldProjectId > 0) affected.add(oldProjectId)
      if (newProjectId != null && newProjectId > 0) affected.add(newProjectId)
      if (affected.size === 0) return

      void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
      for (const projectId of affected) {
        void queryClient.invalidateQueries({ queryKey: projectKeys.detail(projectId) })
      }
      void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
    },
  })
}
