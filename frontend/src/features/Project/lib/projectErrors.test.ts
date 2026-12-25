import { describe, expect, it } from 'vitest'
import { ApiError } from '../../../shared/api/http.ts'
import { describeProjectDeleteError } from './projectErrors.ts'

describe('projectErrors', () => {
  it.each([
    ['404', new ApiError('projects: not found', 404), 'Проект не найден. Возможно, он уже был удалён.'],
    ['400', new ApiError('invalid input', 400), 'Не удалось удалить проект. Попробуйте ещё раз.'],
    ['409', new ApiError('conflict', 409), 'Не удалось удалить проект. Попробуйте ещё раз.'],
    ['500', new ApiError('internal error', 500), 'Не удалось удалить проект. Попробуйте ещё раз.'],
    ['обычная ошибка', new Error('network'), 'Не удалось удалить проект. Попробуйте ещё раз.'],
  ])('ошибка удаления проекта: %s', (_name, error, expected) => {
    expect(describeProjectDeleteError(error)).toBe(expected)
  })
})
