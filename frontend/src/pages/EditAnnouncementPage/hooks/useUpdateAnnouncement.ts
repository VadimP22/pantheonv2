import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { AnnouncementDTO, UpdateAnnouncementInputDTO } from '../../../shared/generated/dto.ts'
import { updateAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys, markdownFileKeys } from '../../../shared/api/keys.ts'

export interface UpdateAnnouncementVariables {
  input: UpdateAnnouncementInputDTO
  previousMarkdownFileId: number
}

export function useUpdateAnnouncement(id: number) {
  const queryClient = useQueryClient()
  return useMutation<AnnouncementDTO, Error, UpdateAnnouncementVariables>({
    mutationFn: ({ input }) => updateAnnouncement(id, input),
    onSuccess: (updated, variables) => {
      void queryClient.invalidateQueries({ queryKey: announcementKeys.list() })
      void queryClient.invalidateQueries({ queryKey: announcementKeys.detail(id) })
      if (variables.previousMarkdownFileId > 0) {
        void queryClient.invalidateQueries({
          queryKey: markdownFileKeys.detail(variables.previousMarkdownFileId),
        })
      }
      if (
        updated.markdown_file_id > 0 &&
        updated.markdown_file_id !== variables.previousMarkdownFileId
      ) {
        void queryClient.invalidateQueries({
          queryKey: markdownFileKeys.detail(updated.markdown_file_id),
        })
      }
    },
  })
}
