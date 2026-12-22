import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'

export const editProjectKey = (id: number) =>
  ['projects', 'editPage', 'detail', id] as const

export function useEditProject(id: number) {
  return useQuery({
    queryKey: editProjectKey(id),
    queryFn: () => getProject(id),
    enabled: Number.isFinite(id) && id > 0,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  })
}
