import { ApiError } from '../../../shared/api/http.ts'

export type SaveProjectStage = 'project' | 'tasks'

export class SaveProjectError extends Error {
  readonly stage: SaveProjectStage

  constructor(stage: SaveProjectStage, cause: unknown) {
    super(cause instanceof Error ? cause.message : String(cause))
    this.name = 'SaveProjectError'
    this.stage = stage
  }
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message
  if (typeof error === 'string') return error
  return ''
}

function isNotFound(text: string): boolean {
  return text.includes('not found') || text.includes('404') || text.includes('не найден')
}

function isInvalidInput(text: string): boolean {
  return (
    text.includes('invalid input') ||
    text.includes('invalid body') ||
    text.includes('invalid json body') ||
    text.includes('400') ||
    text.includes('bad request')
  )
}

export function describeProjectLoadError(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) return 'Проект не найден.'
  const text = errorText(error).toLowerCase()
  if (isNotFound(text)) return 'Проект не найден.'
  return 'Не удалось загрузить проект. Попробуйте обновить страницу.'
}

export function describeCreateProjectError(error: unknown): string {
  if (error instanceof ApiError && error.status === 400) {
    return 'Не удалось создать проект: проверьте введённые данные.'
  }
  return 'Не удалось создать проект. Попробуйте ещё раз.'
}

export function describeProjectDeleteError(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) {
    return 'Проект не найден. Возможно, он уже был удалён.'
  }
  return 'Не удалось удалить проект. Попробуйте ещё раз.'
}

export function describeProjectsListError(error: unknown): string {
  if (error instanceof ApiError && error.status === 400) {
    return 'Не удалось загрузить проекты: проверьте параметры поиска.'
  }
  return 'Не удалось загрузить проекты. Попробуйте ещё раз.'
}

export function describeTasksLoadError(): string {
  return 'Не удалось загрузить задачи. Попробуйте обновить страницу.'
}

export function describeSaveError(error: unknown): string {
  const text = errorText(error).toLowerCase()
  if (error instanceof SaveProjectError && error.stage === 'tasks') {
    if (isInvalidInput(text)) {
      return 'Параметры проекта сохранены, но не удалось обновить привязку задач: возможно, некоторые задачи уже привязаны к другому проекту или были удалены. Проверьте список задач и попробуйте сохранить ещё раз.'
    }
    return 'Параметры проекта сохранены, но не удалось обновить привязку задач. Попробуйте сохранить ещё раз.'
  }

  if (isNotFound(text)) return 'Проект не найден. Возможно, он был удалён.'
  if (isInvalidInput(text)) return 'Не удалось сохранить параметры проекта: проверьте введённые данные.'
  return 'Не удалось сохранить параметры проекта. Попробуйте ещё раз.'
}
