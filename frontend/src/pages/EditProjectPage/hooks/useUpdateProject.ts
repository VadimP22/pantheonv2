import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { projectKeys, taskKeys } from '../../../shared/api/keys.ts'
import { replaceProjectTasks, updateProject } from '../../../shared/api/projects.ts'
import type { UpdateProjectInputDTO } from '../../../shared/generated/dto.ts'
import { SaveProjectError } from '../../../features/Project/lib/projectErrors.ts'

export function useUpdateProject(id: number) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  return useMutation({
    mutationFn: async ({
      fields,
      taskIds,
    }: {
      fields: UpdateProjectInputDTO
      taskIds: number[]
    }) => {
      try {
        await updateProject(id, fields)
      } catch (error) {
        throw new SaveProjectError('project', error)
      }
      try {
        await replaceProjectTasks(id, { task_ids: taskIds })
      } catch (error) {
        throw new SaveProjectError('tasks', error)
      }
    },
    onError: (error) => {
      if (error instanceof SaveProjectError && error.stage === 'tasks') {
        queryClient.invalidateQueries({ queryKey: projectKeys.all })
        queryClient.invalidateQueries({ queryKey: taskKeys.all })
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: projectKeys.all })
      queryClient.invalidateQueries({ queryKey: taskKeys.all })
      navigate(`/projects/${id}`)
    },
  })
}
