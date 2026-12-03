import { useQuery } from '@tanstack/react-query'
import { getMyParticipation } from '../../../shared/api/participants.ts'
import { participantKeys } from '../../../shared/api/keys.ts'

/** Хук статуса участия текущего пользователя в задаче. */
export function useMyParticipation(taskId: number) {
  return useQuery({
    queryKey: participantKeys.me(taskId),
    queryFn: () => getMyParticipation(taskId),
    enabled: Number.isFinite(taskId) && taskId > 0,
  })
}
