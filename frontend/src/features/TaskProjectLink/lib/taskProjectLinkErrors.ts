import { ApiError } from '../../../shared/api/http.ts'

const notFoundMessage = 'Проект не найден. Возможно, он был удалён.'
const invalidInputMessage =
  'Не удалось изменить привязку задачи к проекту: возможно, задача уже привязана к другому проекту или удалена. Обновите страницу и попробуйте ещё раз.'
const conflictMessage =
  'Проект был изменён другим пользователем. Данные обновлены — проверьте привязку задач и попробуйте ещё раз.'
const genericMessage = 'Не удалось изменить привязку задачи к проекту. Попробуйте ещё раз.'

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message
  if (typeof error === 'string') return error
  return ''
}

function isNotFoundText(text: string): boolean {
  return text.includes('not found') || text.includes('404') || text.includes('не найден')
}

function isInvalidInputText(text: string): boolean {
  return (
    text.includes('invalid input') ||
    text.includes('invalid body') ||
    text.includes('invalid json body') ||
    text.includes('400') ||
    text.includes('bad request')
  )
}

export function describeTaskProjectLinkError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 404) return notFoundMessage
    if (error.status === 400) return invalidInputMessage
    if (error.status === 409) return conflictMessage
    return genericMessage
  }
  const text = errorText(error).toLowerCase()
  if (text.includes('conflict')) return conflictMessage
  if (isInvalidInputText(text)) return invalidInputMessage
  if (isNotFoundText(text)) return notFoundMessage
  return genericMessage
}
