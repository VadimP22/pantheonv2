import { request } from './http.ts'
import type { UserCountDTO } from '../generated/dto.ts'

export async function getUsersCount(): Promise<UserCountDTO> {
  return request<UserCountDTO>('/api/users/count')
}
