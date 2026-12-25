import { ApiError } from '../../../shared/api/http.ts'

export const MAX_TASK_ITEM_COUNT = 1_000_000_000

export type TaskMutationAction = 'create' | 'update' | 'delete' | 'deposit'

export interface TaskFormFieldErrors {
  name?: string
  iconItemName?: string
  itemId?: string
  itemCount?: string
  targetItemCount?: string
  stockpileId?: string
}

export interface TaskFormValidationInput {
  name: string
  isCheckbox: boolean
  iconItemName: string
  itemId: string
  itemCount: string
  targetItemCount: string
  stockpileId: string
}

export interface TaskFormValidationResult {
  errors: TaskFormFieldErrors
  itemCount: number
  targetItemCount: number
}

export function isValidTaskId(id: number): boolean {
  return Number.isSafeInteger(id) && id > 0
}

export function parseTaskId(raw: string | undefined): number | null {
  const value = raw?.trim() ?? ''
  if (!/^\d+$/.test(value)) return null
  const id = Number(value)
  return isValidTaskId(id) ? id : null
}

export function parseStrictCount(
  raw: string,
  min: number,
  max: number = MAX_TASK_ITEM_COUNT,
): number | null {
  const value = raw.trim()
  if (value === '' || !/^\d+$/.test(value)) return null
  const parsed = Number(value)
  if (!Number.isSafeInteger(parsed) || parsed < min || parsed > max) return null
  return parsed
}

export function parseTaskFormCount(raw: string): number | null {
  if (raw.trim() === '') return 0
  return parseStrictCount(raw, 0, MAX_TASK_ITEM_COUNT)
}

export function isValidTaskName(raw: string): boolean {
  return raw.trim() !== ''
}

export function validateTaskFormFields(input: TaskFormValidationInput): TaskFormValidationResult {
  const errors: TaskFormFieldErrors = {}
  if (!isValidTaskName(input.name)) {
    errors.name = 'Укажите название задачи.'
  }

  if (input.isCheckbox) {
    if (input.iconItemName.trim() === '') {
      errors.iconItemName = 'Укажите иконку (item name).'
    }
    return { errors, itemCount: 0, targetItemCount: 0 }
  }

  if (input.itemId.trim() === '') {
    errors.itemId = 'Укажите ID предмета.'
  }
  if (input.stockpileId === '') {
    errors.stockpileId = 'Выберите склад для ресурсной задачи'
  }

  const itemCount = parseTaskFormCount(input.itemCount)
  if (itemCount == null) {
    errors.itemCount = 'Количество должно быть целым числом от 0 до 1 000 000 000.'
  }
  const targetItemCount = parseTaskFormCount(input.targetItemCount)
  if (targetItemCount == null) {
    errors.targetItemCount = 'Количество должно быть целым числом от 0 до 1 000 000 000.'
  }

  return {
    errors,
    itemCount: itemCount ?? 0,
    targetItemCount: targetItemCount ?? 0,
  }
}

function errorStatus(error: unknown): number | null {
  return error instanceof ApiError ? error.status : null
}

export function describeTaskLoadError(error: unknown): string {
  if (errorStatus(error) === 404) {
    return 'Задача не найдена. Возможно, она была удалена.'
  }
  return 'Не удалось загрузить задачу. Попробуйте ещё раз.'
}

export function describeTaskMutationError(error: unknown, action: TaskMutationAction): string {
  const status = errorStatus(error)
  switch (action) {
    case 'create':
      if (status === 400) return 'Проверьте правильность заполнения полей задачи.'
      if (status === 409) {
        return 'Задача была изменена другим пользователем. Обновите страницу и попробуйте ещё раз.'
      }
      return 'Не удалось создать задачу. Попробуйте ещё раз.'
    case 'update':
      if (status === 400) return 'Проверьте правильность заполнения полей задачи.'
      if (status === 404) return 'Задача не найдена. Возможно, она была удалена.'
      if (status === 409) {
        return 'Задача была изменена другим пользователем. Обновите страницу и попробуйте ещё раз.'
      }
      return 'Не удалось сохранить задачу. Попробуйте ещё раз.'
    case 'deposit':
      if (status === 400) return 'Проверьте количество и попробуйте ещё раз.'
      if (status === 404) return 'Задача не найдена. Возможно, она была удалена.'
      return 'Не удалось внести ресурс. Попробуйте ещё раз.'
    case 'delete':
      if (status === 404) return 'Задача не найдена. Возможно, она уже была удалена.'
      if (status === 400) {
        return 'Не удалось удалить задачу: проверьте данные и попробуйте ещё раз.'
      }
      if (status === 409) return 'Не удалось удалить задачу из-за конфликта. Попробуйте ещё раз.'
      return 'Не удалось удалить задачу. Попробуйте ещё раз.'
  }
}
