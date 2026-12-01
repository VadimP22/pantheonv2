import { useQuery } from '@tanstack/react-query'
import { projectKeys } from '../../../shared/api/keys'
import { listProjects } from '../../../shared/api/projects'

/**
 * Хук опций проектов для выпадающих списков.
 * Загружает listProjects({ pageSize: 100 }) без пагинации UI.
 */
export function useProjectsOptions() {
  return useQuery({
    queryKey: projectKeys.list({ pageSize: 100 }),
    queryFn: () => listProjects({ pageSize: 100 }),
  })
}
