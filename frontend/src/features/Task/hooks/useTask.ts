import { useQuery } from '@tanstack/react-query'
import { getTask } from '../../../shared/api/tasks.ts'
import { taskKeys } from '../../../shared/api/keys.ts'
import { isValidTaskId } from '../lib/taskValidation.ts'

export function useTask(id: number) {
  return useQuery({
    queryKey: taskKeys.detail(id),
    queryFn: () => getTask(id),
    enabled: isValidTaskId(id),
  })
}
