import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { isValidProjectId } from '../../../features/Project/lib/projectId.ts'

export const editProjectKey = (id: number) =>
  ['projects', 'editPage', 'detail', id] as const

export function useEditProject(id: number | null) {
  const validId = id != null && isValidProjectId(id) ? id : null
  return useQuery({
    queryKey: editProjectKey(validId ?? 0),
    queryFn: () => getProject(validId ?? 0),
    enabled: validId != null,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  })
}
