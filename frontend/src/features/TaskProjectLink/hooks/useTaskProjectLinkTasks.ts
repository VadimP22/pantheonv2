import { useAllTasks } from '../../Task/hooks/useAllTasks.ts'

export function useTaskProjectLinkTasks(taskId: number) {
  const {
    data: allTasks,
    isPending,
    isFetching,
    isError,
    refetch,
  } = useAllTasks(taskId)
  const tasksReady = allTasks != null && !isPending && !isFetching && !isError
  return {
    allTasks,
    isTasksPending: isPending,
    isTasksFetching: isFetching,
    isTasksError: isError,
    tasksReady,
    refetch,
  }
}
