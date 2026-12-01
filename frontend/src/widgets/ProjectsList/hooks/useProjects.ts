import { useQuery } from '@tanstack/react-query'
import { projectKeys } from '../../../shared/api/keys'
import { listProjects } from '../../../shared/api/projects'

/**
 * Хук списка проектов (TanStack Query).
 * queryKey: projectKeys.list({ page, pageSize }); queryFn: listProjects.
 */
export function useProjects(page: number, pageSize: number) {
  return useQuery({
    queryKey: projectKeys.list({ page, pageSize }),
    queryFn: () => listProjects({ page, pageSize }),
  })
}
