import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { projectKeys } from '../../../shared/api/keys.ts'
import { isValidProjectId } from '../lib/projectId.ts'

export function useProject(id: number | null) {
  const validId = id != null && isValidProjectId(id) ? id : null
  return useQuery({
    queryKey: projectKeys.detail(validId ?? 0),
    queryFn: () => getProject(validId ?? 0),
    enabled: validId != null,
  })
}
