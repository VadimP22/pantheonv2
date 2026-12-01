import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { login } from '../../../shared/api/auth'
import { authKeys } from '../../../shared/api/keys'
import type { LoginInputDTO } from '../../../shared/generated/dto'

/**
 * Мутация входа.
 * onSuccess: засеивает кэш авторизации возвращённым пользователем и
 * переходит на '/', чтобы одноразовый гейт сразу увидел вход.
 */
export function useLogin() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (input: LoginInputDTO) => login(input),
    onSuccess: (user) => {
      queryClient.setQueryData(authKeys.me(), user)
      navigate('/')
    },
  })
}
