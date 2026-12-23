import { useQuery } from '@tanstack/react-query'
import { fetchAllTasks } from '../../../shared/api/taskPages.ts'
import { taskLinkTasksKey } from '../lib/taskLinkQueryKeys.ts'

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
    queryFn: () => fetchAllTasks(),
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
