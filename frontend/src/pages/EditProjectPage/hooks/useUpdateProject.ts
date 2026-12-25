import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { updateProject } from '../../../shared/api/projects.ts'
import type { UpdateProjectInputDTO } from '../../../shared/generated/dto.ts'

export interface UpdateProjectVariables {
  fields: UpdateProjectInputDTO
  taskIds: number[]
  expectedVersion: string
}

export function useUpdateProject(id: number) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  return useMutation({
    mutationFn: ({ fields, taskIds, expectedVersion }: UpdateProjectVariables) =>
      updateProject(id, {
        ...fields,
        task_ids: taskIds,
        expected_version: expectedVersion,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.details() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.detail(id) })
      void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
      navigate(`/projects/${id}`)
    },
  })
}
