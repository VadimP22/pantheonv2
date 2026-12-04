import { useQuery } from '@tanstack/react-query'
import { projectKeys } from '../../../shared/api/keys'
import { listProjects } from '../../../shared/api/projects'

/**
 * Хук списка проектов (TanStack Query).
 * queryKey: projectKeys.list(params); queryFn: listProjects(params).
 * Непустой trimmed query добавляется и в ключ, и в запрос.
 */
export function useProjects(page: number, pageSize: number, query?: string) {
  const trimmedQuery = query?.trim() || undefined
  const params = trimmedQuery ? { page, pageSize, query: trimmedQuery } : { page, pageSize }

  return useQuery({
    queryKey: projectKeys.list(params),
    queryFn: () => listProjects(params),
  })
}
