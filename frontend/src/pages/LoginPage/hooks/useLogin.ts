import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useLocation, useNavigate } from 'react-router-dom'
import { login } from '../../../shared/api/auth'
import { authKeys } from '../../../shared/api/keys'
import type { LoginInputDTO } from '../../../shared/generated/dto'
import { resolveLoginRedirectTarget } from '../../../features/Auth/lib/loginRedirect.ts'

export function useLogin() {
  const navigate = useNavigate()
  const location = useLocation()
  const queryClient = useQueryClient()
  const target = resolveLoginRedirectTarget(location.state, location.search)

  return useMutation({
    mutationFn: (input: LoginInputDTO) => login(input),
    onSuccess: (user) => {
      queryClient.removeQueries()
      queryClient.setQueryData(authKeys.me(), user)
      navigate(target, { replace: true })
    },
  })
}
