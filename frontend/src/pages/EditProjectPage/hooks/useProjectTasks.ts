import { useQuery } from '@tanstack/react-query'
import { fetchAllTasks } from '../../../shared/api/taskPages.ts'
import { isValidProjectId } from '../../../features/Project/lib/projectId.ts'

export const editProjectTasksKey = (projectId: number) =>
  ['tasks', 'editProject', projectId, 'allPages'] as const

export function useProjectTasks(projectId: number, enabled: boolean) {
  const active = isValidProjectId(projectId) && enabled
  const query = useQuery({
    queryKey: editProjectTasksKey(projectId),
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
