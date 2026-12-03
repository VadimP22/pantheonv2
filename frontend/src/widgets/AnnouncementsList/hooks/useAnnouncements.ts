import { useQuery } from '@tanstack/react-query'
import { listAnnouncements } from '../../../shared/api/announcements.ts'
import { announcementKeys } from '../../../shared/api/keys.ts'

/** Хук подгрузки списка объявлений. */
export function useAnnouncements() {
  return useQuery({
    queryKey: announcementKeys.list(),
    queryFn: () => listAnnouncements(),
  })
}
