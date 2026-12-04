import { useQuery } from '@tanstack/react-query'
import type { ListTasksParams } from '../../../shared/api/tasks.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

/** Размер страницы списка задач (сетка 3×2); общий для TasksPage и TasksList. */
export const TASKS_PAGE_SIZE = 6

/** Хук подгрузки страницы задач с серверной пагинацией. */
export function useTasks(params: ListTasksParams) {
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
  })
}
