import { useQuery } from '@tanstack/react-query'
import { getParticipantCount } from '../../../shared/api/participants.ts'
import { participantKeys } from '../../../shared/api/keys.ts'

/** Хук числа участников задачи. */
export function useParticipantCount(taskId: number) {
  return useQuery({
    queryKey: participantKeys.count(taskId),
    queryFn: () => getParticipantCount(taskId),
    enabled: Number.isFinite(taskId) && taskId > 0,
  })
}
