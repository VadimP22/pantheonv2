import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { ListTasksParams } from '../../../shared/api/tasks.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

export const TASKS_PAGE_SIZE = 6

export function useTasks(params: ListTasksParams) {
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
    placeholderData: keepPreviousData,
  })
}
