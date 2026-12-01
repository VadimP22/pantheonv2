import { useQuery } from '@tanstack/react-query'
import { getMe } from '../../../shared/api/auth.ts'
import { authKeys } from '../../../shared/api/keys.ts'

/**
 * Одноразовая проверка авторизации.
 * Запрос GET /api/auth/me выполняется один раз за загрузку страницы и не
 * повторяется при навигации, фокусе окна, перемонтировании и переподключении.
 */
export function useMe() {
  return useQuery({
    queryKey: authKeys.me(),
    queryFn: () => getMe(),
    retry: false,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    refetchOnMount: false,
    refetchOnReconnect: false,
  })
}
