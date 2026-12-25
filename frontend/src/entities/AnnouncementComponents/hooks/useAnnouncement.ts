import { useQuery } from '@tanstack/react-query'
import { getAnnouncement } from '../../../shared/api/announcements.ts'
import { announcementKeys } from '../../../shared/api/keys.ts'

export function useAnnouncement(id: number) {
  const isValid = Number.isFinite(id) && id > 0
  return useQuery({
    queryKey: announcementKeys.detail(id),
    queryFn: () => getAnnouncement(id),
    enabled: isValid,
  })
}
