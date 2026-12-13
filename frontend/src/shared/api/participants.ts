import type { ParticipantCountDTO, ParticipantStatusDTO } from '../generated/dto.ts'
import { request } from './http.ts'

export async function getParticipantCount(taskId: number): Promise<ParticipantCountDTO> {
  return request<ParticipantCountDTO>(`/api/tasks/${taskId}/participants/count`)
}

export async function getMyParticipation(taskId: number): Promise<ParticipantStatusDTO> {
  return request<ParticipantStatusDTO>(`/api/tasks/${taskId}/participants/me`)
}

export async function joinTask(taskId: number): Promise<void> {
  await request<void>(`/api/tasks/${taskId}/participants`, { method: 'POST' })
}

export async function leaveTask(taskId: number): Promise<void> {
  await request<void>(`/api/tasks/${taskId}/participants`, { method: 'DELETE' })
}
