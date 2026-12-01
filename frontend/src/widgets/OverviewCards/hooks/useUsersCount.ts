import { useQuery } from '@tanstack/react-query'
import { getUsersCount } from '../../../shared/api/users.ts'
import { userKeys } from '../../../shared/api/keys.ts'

/** Хук: общее количество участников клана (для счётчика на карточке обзора). */
export function useUsersCount() {
  return useQuery({
    queryKey: userKeys.count(),
    queryFn: () => getUsersCount(),
    select: (data) => data.count,
  })
}
