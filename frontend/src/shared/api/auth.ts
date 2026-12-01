import { request } from './http'
import type { UserDTO, LoginInputDTO } from '../../shared/generated/dto'

export function login(input: LoginInputDTO): Promise<UserDTO> {
  return request<UserDTO>('/api/auth/login', { method: 'POST', body: JSON.stringify(input) })
}

export function logout(): Promise<void> {
  return request<void>('/api/auth/logout', { method: 'POST' })
}

export function getMe(): Promise<UserDTO> {
  return request<UserDTO>('/api/auth/me')
}
