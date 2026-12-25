import { useQuery } from '@tanstack/react-query'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

export function useTasksCount() {
  const params = { page: 1, pageSize: 1, done: false } as const
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
    select: (data) => data.total,
  })
}
