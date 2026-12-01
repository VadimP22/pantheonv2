import { useQuery } from '@tanstack/react-query'
import type { ListTasksParams } from '../../../shared/api/tasks.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'

/** Параметры полной выгрузки задач (без пагинации, page_size — максимум API). */
const params: ListTasksParams = { page: 1, pageSize: 100 }

/**
 * Хук подгрузки задач (серверного фильтра по проекту нет; фильтрация по
 * task.project_id выполняется клиентски в виджете ProjectTasksList).
 */
export function useProjectTasks() {
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
  })
}
