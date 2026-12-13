import type {
  AnnouncementDTO,
  CreateAnnouncementInputDTO,
  UpdateAnnouncementInputDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

export async function listAnnouncements(): Promise<AnnouncementDTO[]> {
  return request<AnnouncementDTO[]>('/api/announcements')
}

export async function getAnnouncement(id: number): Promise<AnnouncementDTO> {
  return request<AnnouncementDTO>(`/api/announcements/${id}`)
}

export async function createAnnouncement(
  input: CreateAnnouncementInputDTO,
): Promise<AnnouncementDTO> {
  return request<AnnouncementDTO>('/api/announcements', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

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

export async function deleteAnnouncement(id: number): Promise<void> {
  await request<void>(`/api/announcements/${id}`, { method: 'DELETE' })
}
