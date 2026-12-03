// Модуль fetch-обёрток для HTTP API участников задач.
import type { ParticipantCountDTO, ParticipantStatusDTO } from '../generated/dto.ts'
import { request } from './http.ts'

/**
 * Возвращает число участников задачи.
 * GET /api/tasks/{id}/participants/count
 */
export async function getParticipantCount(taskId: number): Promise<ParticipantCountDTO> {
  return request<ParticipantCountDTO>(`/api/tasks/${taskId}/participants/count`)
}

/**
 * Возвращает статус участия текущего пользователя в задаче.
 * GET /api/tasks/{id}/participants/me
 */
export async function getMyParticipation(taskId: number): Promise<ParticipantStatusDTO> {
  return request<ParticipantStatusDTO>(`/api/tasks/${taskId}/participants/me`)
}

/**
 * Текущий пользователь вступает в задачу.
 * POST /api/tasks/{id}/participants
 */
export async function joinTask(taskId: number): Promise<void> {
  await request<void>(`/api/tasks/${taskId}/participants`, { method: 'POST' })
}

/**
 * Текущий пользователь выходит из задачи.
 * DELETE /api/tasks/{id}/participants
 */
export async function leaveTask(taskId: number): Promise<void> {
  await request<void>(`/api/tasks/${taskId}/participants`, { method: 'DELETE' })
}
