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

function isNotFound(error: unknown): boolean {
  const text = errorText(error).toLowerCase()
  return text.includes('not found') || text.includes('404') || text.includes('не найден')
}

function isInvalidInput(error: unknown): boolean {
  const text = errorText(error).toLowerCase()
  return (
    text.includes('invalid input') ||
    text.includes('invalid body') ||
    text.includes('invalid json body') ||
    text.includes('400') ||
    text.includes('bad request')
  )
}

export function describeProjectLoadError(error: unknown): string {
  if (isNotFound(error)) return 'Проект не найден.'
  return 'Не удалось загрузить проект. Попробуйте обновить страницу.'
}

export function describeTasksLoadError(): string {
  return 'Не удалось загрузить задачи. Попробуйте обновить страницу.'
}

export function describeSaveError(error: unknown): string {
  if (error instanceof SaveProjectError && error.stage === 'tasks') {
    if (isInvalidInput(error)) {
      return 'Параметры проекта сохранены, но не удалось обновить привязку задач: возможно, некоторые задачи уже привязаны к другому проекту или были удалены. Проверьте список задач и попробуйте сохранить ещё раз.'
    }
    return 'Параметры проекта сохранены, но не удалось обновить привязку задач. Попробуйте сохранить ещё раз.'
  }

  if (isNotFound(error)) return 'Проект не найден. Возможно, он был удалён.'
  if (isInvalidInput(error)) return 'Не удалось сохранить параметры проекта: проверьте введённые данные.'
  return 'Не удалось сохранить параметры проекта. Попробуйте ещё раз.'
}
