import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { createAnnouncement } from '../../../shared/api/announcements.ts'
import { createMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import { announcementKeys } from '../../../shared/api/keys.ts'

export interface CreateAnnouncementDraftDTO {
  title: string
  description: string
  content: string
}

export function useCreateAnnouncement() {
  const queryClient = useQueryClient()
  return useMutation<AnnouncementDTO, Error, CreateAnnouncementDraftDTO>({
    mutationFn: async (draft) => {
      const file = await createMarkdownFile({ content: draft.content })
      return createAnnouncement({
        title: draft.title,
        description: draft.description,
        markdown_file_id: file.id,
      })
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: announcementKeys.all })
    },
  })
}
