import { useMutation, useQueryClient } from '@tanstack/react-query'
import { deleteAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys, markdownFileKeys } from '../../../shared/api/keys.ts'

export interface DeleteAnnouncementVariables {
  id: number
  markdownFileId: number
}

export function useDeleteAnnouncement() {
  const queryClient = useQueryClient()
  return useMutation<void, Error, DeleteAnnouncementVariables>({
    mutationFn: ({ id }) => deleteAnnouncement(id),
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: announcementKeys.list() })
      void queryClient.invalidateQueries({ queryKey: announcementKeys.detail(variables.id) })
      if (variables.markdownFileId > 0) {
        void queryClient.invalidateQueries({
          queryKey: markdownFileKeys.detail(variables.markdownFileId),
        })
      }
    },
  })
}
