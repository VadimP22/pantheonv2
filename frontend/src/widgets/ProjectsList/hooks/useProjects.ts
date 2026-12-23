import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { projectKeys } from '../../../shared/api/keys'
import { listProjects } from '../../../shared/api/projects'

export function useProjects(page: number, pageSize: number, query?: string) {
  const trimmedQuery = query?.trim() || undefined
  const params = trimmedQuery ? { page, pageSize, query: trimmedQuery } : { page, pageSize }

  return useQuery({
    queryKey: projectKeys.list(params),
    queryFn: () => listProjects(params),
    placeholderData: keepPreviousData,
  })
}
