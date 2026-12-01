import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { projectKeys } from '../../../shared/api/keys'
import { createProject } from '../../../shared/api/projects'
import type { CreateProjectInputDTO } from '../../../shared/generated/dto'

/**
 * Мутация создания проекта.
 * onSuccess: инвалидация projectKeys.all + navigate('/projects').
 */
export function useCreateProject() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  return useMutation({
    mutationFn: (input: CreateProjectInputDTO) => createProject(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: projectKeys.all })
      navigate('/projects')
    },
  })
}
