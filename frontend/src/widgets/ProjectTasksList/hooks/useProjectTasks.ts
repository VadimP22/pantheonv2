import { useQuery } from '@tanstack/react-query'
import type { ListTasksParams } from '../../../shared/api/tasks.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

const params: ListTasksParams = { page: 1, pageSize: 100 }

export function useProjectTasks() {
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
  })
}
