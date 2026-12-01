import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { projectKeys } from '../../../shared/api/keys.ts'

/**
 * Хук подгрузки проекта, к которому привязана задача.
 * Не выполняет запрос, если projectId не задан (0/undefined).
 */
export function useTaskProject(projectId: number | undefined) {
  const parsed = projectId ?? 0
  return useQuery({
    queryKey: projectKeys.detail(parsed),
    queryFn: () => getProject(parsed),
    enabled: Number.isFinite(parsed) && parsed > 0,
  })
}

export default useTaskProject
