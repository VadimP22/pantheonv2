import { request } from './http.ts'
import type { UserCountDTO } from '../generated/dto.ts'

/**
 * Возвращает общее количество пользователей.
 * GET /api/users/count
 */
export async function getUsersCount(): Promise<UserCountDTO> {
  return request<UserCountDTO>('/api/users/count')
}
