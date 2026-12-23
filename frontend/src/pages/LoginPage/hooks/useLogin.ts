import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { login } from '../../../shared/api/auth'
import { authKeys } from '../../../shared/api/keys'
import type { LoginInputDTO } from '../../../shared/generated/dto'

export function useLogin() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (input: LoginInputDTO) => login(input),
    onSuccess: (user) => {
      queryClient.removeQueries()
      queryClient.setQueryData(authKeys.me(), user)
      navigate('/')
    },
  })
}
