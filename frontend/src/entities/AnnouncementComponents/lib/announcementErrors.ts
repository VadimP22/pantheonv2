import { ApiError } from '../../../shared/api/http.ts'

export function isAnnouncementNotFound(error: unknown): boolean {
  if (error instanceof ApiError && error.status === 404) return true
  const text = error instanceof Error ? error.message.toLowerCase() : String(error).toLowerCase()
  return text.includes('не найдено') || text.includes('not found') || text.includes('404')
}

export function describeAnnouncementLoadError(error: unknown): string {
  if (isAnnouncementNotFound(error)) {
    return 'Объявление не найдено. Возможно, оно было удалено.'
  }
  return 'Не удалось загрузить объявление. Попробуйте обновить страницу.'
}
