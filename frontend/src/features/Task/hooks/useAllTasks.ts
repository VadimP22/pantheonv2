import { useQuery } from '@tanstack/react-query'
import { taskKeys } from '../../../shared/api/keys.ts'
import { fetchAllTasks } from '../../../shared/api/taskPages.ts'

export function useAllTasks(id: number) {
  return useQuery({
    queryKey: taskKeys.allPages(),
    queryFn: () => fetchAllTasks(),
    enabled: Number.isFinite(id) && id > 0,
  })
}
