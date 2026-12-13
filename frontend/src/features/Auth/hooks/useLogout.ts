import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { logout } from '../../../shared/api/auth.ts'
import { authKeys } from '../../../shared/api/keys.ts'

export function useLogout() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: () => logout(),
    onSuccess: () => {
      navigate('/login', { replace: true })
      queryClient.removeQueries({ queryKey: authKeys.all })
    },
  })
}
