import { useQuery } from '@tanstack/react-query'
import { getProject } from '../../../shared/api/projects.ts'
import { taskLinkProjectKey } from '../lib/taskLinkQueryKeys.ts'

export function useTaskLinkProject(scope: string, projectId: number | undefined) {
  const parsed = projectId ?? 0
  return useQuery({
    queryKey: taskLinkProjectKey(scope, parsed),
    queryFn: () => getProject(parsed),
    enabled: Number.isFinite(parsed) && parsed > 0,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  })
}
