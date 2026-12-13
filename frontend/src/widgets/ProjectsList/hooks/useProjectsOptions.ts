import { useQuery } from '@tanstack/react-query'
import { projectKeys } from '../../../shared/api/keys'
import { listProjects } from '../../../shared/api/projects'

export function useProjectsOptions() {
  return useQuery({
    queryKey: projectKeys.list({ pageSize: 100 }),
    queryFn: () => listProjects({ pageSize: 100 }),
  })
}
