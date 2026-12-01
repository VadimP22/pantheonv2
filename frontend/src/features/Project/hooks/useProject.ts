import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { projectKeys } from '../../../shared/api/keys.ts'

/** Хук подгрузки одного проекта по идентификатору. */
export function useProject(id: number) {
  return useQuery({
    queryKey: projectKeys.detail(id),
    queryFn: () => getProject(id),
    enabled: Number.isFinite(id) && id > 0,
  })
}
