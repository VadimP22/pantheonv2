import { useQuery } from '@tanstack/react-query'
import { listTasks } from '../../../shared/api/tasks.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { taskLinkTasksKey } from '../lib/taskLinkQueryKeys.ts'

const PAGE_SIZE = 100

async function fetchAllTasks(): Promise<TaskDTO[]> {
  const first = await listTasks({ page: 1, pageSize: PAGE_SIZE })
  const items = [...first.items]
  let page = 1
  let totalPages = first.total_pages
  while (page < totalPages) {
    page += 1
    const next = await listTasks({ page, pageSize: PAGE_SIZE })
    if (next.items.length === 0) {
      break
    }
    items.push(...next.items)
    totalPages = next.total_pages
  }
  return items
}

export function useTaskProjectLinkTasks(
  scope: string,
  taskId: number,
  projectId: number,
  enabled: boolean,
) {
  const active =
    Number.isFinite(taskId) &&
    taskId > 0 &&
    Number.isFinite(projectId) &&
    projectId > 0 &&
    enabled
  const query = useQuery({
    queryKey: taskLinkTasksKey(scope, taskId, projectId),
    queryFn: fetchAllTasks,
    enabled: active,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  })
  const tasksReady =
    active &&
    query.data != null &&
    query.status === 'success' &&
    !query.isFetching &&
    !query.isError
  return {
    allTasks: query.data,
    isTasksPending: active && query.isPending,
    isTasksFetching: active && query.isFetching,
    isTasksError: active && query.isError,
    tasksReady,
    refetch: query.refetch,
  }
}
