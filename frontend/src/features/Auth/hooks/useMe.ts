import { useQuery } from '@tanstack/react-query'
import { getMe } from '../../../shared/api/auth.ts'
import { authKeys } from '../../../shared/api/keys.ts'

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
