import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ParticipantStatusDTO } from '../../../shared/generated/dto.ts'
import { joinTask, leaveTask } from '../../../shared/api/participants.ts'
import { participantKeys, taskKeys } from '../../../shared/api/keys.ts'

export function useToggleParticipation(taskId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (joined: boolean) => (joined ? joinTask(taskId) : leaveTask(taskId)),
    onMutate: (joined) => {
      const previous = queryClient.getQueryData<ParticipantStatusDTO>(participantKeys.me(taskId))
      queryClient.setQueryData<ParticipantStatusDTO>(participantKeys.me(taskId), { is_participant: joined })
      return { previous }
    },
    onError: (_err, _joined, context) => {
      if (context) {
        queryClient.setQueryData(participantKeys.me(taskId), context.previous)
      }
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: participantKeys.me(taskId) })
      void queryClient.invalidateQueries({ queryKey: participantKeys.count(taskId) })
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
    },
  })
}