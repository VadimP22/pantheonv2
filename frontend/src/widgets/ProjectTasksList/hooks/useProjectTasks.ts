import { useQuery } from '@tanstack/react-query'
import { listTasks } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'
import { isValidProjectId } from '../../../features/Project/lib/projectId.ts'

export function useProjectTasks(projectId: number) {
  const params = { page: 1, pageSize: 100, projectId }
  return useQuery({
    queryKey: taskKeys.list(params),
    queryFn: () => listTasks(params),
    enabled: isValidProjectId(projectId),
  })
}
