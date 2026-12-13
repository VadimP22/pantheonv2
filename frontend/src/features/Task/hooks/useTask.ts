import { useQuery } from '@tanstack/react-query'
import { getTask } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

export function useTask(id: number) {
  return useQuery({
    queryKey: taskKeys.detail(id),
    queryFn: () => getTask(id),
    enabled: Number.isFinite(id) && id > 0,
  })
}
