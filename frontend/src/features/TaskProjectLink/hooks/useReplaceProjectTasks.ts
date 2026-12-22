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
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.all })
      void queryClient.invalidateQueries({ queryKey: projectKeys.all })
    },
  })
}
