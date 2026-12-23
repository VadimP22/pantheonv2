import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { createAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys } from '../../../shared/api/keys.ts'

export interface CreateAnnouncementDraftDTO {
  title: string
  description: string
  content: string
}

export function useCreateAnnouncement() {
  const queryClient = useQueryClient()
  return useMutation<AnnouncementDTO, Error, CreateAnnouncementDraftDTO>({
    mutationFn: (draft) =>
      createAnnouncement({
        title: draft.title,
        description: draft.description,
        content: draft.content,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: announcementKeys.list() })
    },
  })
}
