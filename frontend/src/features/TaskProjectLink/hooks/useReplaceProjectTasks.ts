import { useMutation, useQueryClient } from '@tanstack/react-query'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { replaceProjectTasks } from '../../../shared/api/projects.ts'

export interface ReplaceProjectTasksVariables {
  projectId: number
  taskIds: number[]
  expectedVersion: string
}

export function useReplaceProjectTasks() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ projectId, taskIds, expectedVersion }: ReplaceProjectTasksVariables) =>
      replaceProjectTasks(projectId, {
        task_ids: taskIds,
        expected_version: expectedVersion,
      }),
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.details() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.detail(variables.projectId) })
      void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
    },
  })
}
