import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { projectKeys } from '../../../shared/api/keys.ts'

export function useTaskProject(projectId: number | undefined) {
  const parsed = projectId ?? 0
  return useQuery({
    queryKey: projectKeys.detail(parsed),
    queryFn: () => getProject(parsed),
    enabled: Number.isFinite(parsed) && parsed > 0,
  })
}

export default useTaskProject
