// Модуль fetch-обёрток для HTTP API объявлений.
import type {
  AnnouncementDTO,
  CreateAnnouncementInputDTO,
  UpdateAnnouncementInputDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

/**
 * Возвращает все объявления.
 * GET /api/announcements
 */
export async function listAnnouncements(): Promise<AnnouncementDTO[]> {
  return request<AnnouncementDTO[]>('/api/announcements')
}

/**
 * Возвращает объявление по идентификатору.
 * GET /api/announcements/{id}
 */
export async function getAnnouncement(id: number): Promise<AnnouncementDTO> {
  return request<AnnouncementDTO>(`/api/announcements/${id}`)
}

/**
 * Создаёт объявление.
 * POST /api/announcements
 */
export async function createAnnouncement(
  input: CreateAnnouncementInputDTO,
): Promise<AnnouncementDTO> {
  return request<AnnouncementDTO>('/api/announcements', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

/**
 * Обновляет объявление по идентификатору.
 * PUT /api/announcements/{id}
 */
export async function updateAnnouncement(
  id: number,
  input: UpdateAnnouncementInputDTO,
): Promise<AnnouncementDTO> {
  return request<AnnouncementDTO>(`/api/announcements/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

/**
 * Удаляет объявление по идентификатору (ответ 204).
 * DELETE /api/announcements/{id}
 */
export async function deleteAnnouncement(id: number): Promise<void> {
  await request<void>(`/api/announcements/${id}`, { method: 'DELETE' })
}
