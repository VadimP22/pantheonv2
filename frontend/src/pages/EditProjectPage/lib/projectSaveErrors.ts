import { ApiError } from '../../../shared/api/http.ts'

const conflictMessage =
  'Проект был изменён другим пользователем. Данные обновлены — проверьте форму и попробуйте сохранить ещё раз.'
const invalidInputMessage =
  'Не удалось сохранить параметры проекта: проверьте введённые данные и привязку задач.'
const notFoundMessage = 'Проект не найден. Возможно, он был удалён.'
const genericMessage = 'Не удалось сохранить параметры проекта. Попробуйте ещё раз.'

export function describeProjectSaveError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 409) return conflictMessage
    if (error.status === 400) return invalidInputMessage
    if (error.status === 404) return notFoundMessage
  }
  return genericMessage
}

export function isProjectSaveConflict(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409
}
