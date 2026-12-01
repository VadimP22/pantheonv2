import { useQuery } from '@tanstack/react-query'
import { listProjects } from '../../../shared/api/projects.ts'
import { projectKeys } from '../../../shared/api/keys.ts'

/** Хук: общее количество проектов (для счётчика на карточке обзора). */
export function useProjectsCount() {
  return useQuery({
    queryKey: projectKeys.list({ page: 1, pageSize: 1 }),
    queryFn: () => listProjects({ page: 1, pageSize: 1 }),
    select: (data) => data.total,
  })
}
