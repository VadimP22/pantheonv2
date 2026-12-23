import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { projectKeys } from '../../../shared/api/keys'
import { createProject } from '../../../shared/api/projects'
import type { CreateProjectInputDTO } from '../../../shared/generated/dto'

export function useCreateProject() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  return useMutation({
    mutationFn: (input: CreateProjectInputDTO) => createProject(input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
      navigate('/projects')
    },
  })
}
