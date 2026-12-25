import { describe, expect, it } from 'vitest'
import { ApiError } from '../../../shared/api/http.ts'
import {
  describeCreateStockpileError,
  describeDepositResourceError,
  describeStockpileDeleteError,
  describeStockpileLoadError,
  describeWithdrawResourceError,
  isNotFoundError,
} from './stockpileErrors.ts'

describe('stockpileErrors', () => {
  it('определяет ошибку 404', () => {
    expect(isNotFoundError(new ApiError('склад не найден', 404))).toBe(true)
    expect(isNotFoundError(new ApiError('ошибка', 400))).toBe(false)
    expect(isNotFoundError(new Error('404'))).toBe(false)
  })

  it.each([
    ['400', new ApiError('некорректные данные склада', 400), 'Не удалось создать склад: проверьте введённые данные и попробуйте ещё раз.'],
    ['409', new ApiError('конфликт при сохранении склада', 409), 'Не удалось создать склад: конфликт при сохранении. Проверьте данные и попробуйте ещё раз.'],
    ['500', new ApiError('internal error', 500), 'Не удалось создать склад. Попробуйте ещё раз.'],
    ['обычная ошибка', new Error('network'), 'Не удалось создать склад. Попробуйте ещё раз.'],
  ])('ошибка создания склада: %s', (_name, error, expected) => {
    expect(describeCreateStockpileError(error)).toBe(expected)
  })

  it.each([
    ['400', new ApiError('некорректные данные ресурса', 400), 'Не удалось внести ресурс: проверьте выбранный предмет и количество.'],
    ['404', new ApiError('склад или ресурс не найден', 404), 'Склад или ресурс не найден.'],
    ['409', new ApiError('конфликт при изменении ресурсов склада', 409), 'Не удалось внести ресурс: конфликт при изменении ресурсов склада. Попробуйте ещё раз.'],
    ['500', new ApiError('internal error', 500), 'Не удалось внести ресурс. Попробуйте ещё раз.'],
    ['обычная ошибка', new Error('network'), 'Не удалось внести ресурс. Попробуйте ещё раз.'],
  ])('ошибка внесения ресурса: %s', (_name, error, expected) => {
    expect(describeDepositResourceError(error)).toBe(expected)
  })

  it.each([
    [
      '409',
      new ApiError('недостаточно ресурсов для списания', 409),
      'Не удалось списать ресурс: недостаточно ресурсов для списания.',
    ],
    ['400', new ApiError('некорректные данные ресурса', 400), 'Не удалось списать ресурс: проверьте количество.'],
    ['404', new ApiError('склад или ресурс не найден', 404), 'Склад или ресурс не найден.'],
    ['500', new ApiError('internal error', 500), 'Не удалось списать ресурс. Попробуйте ещё раз.'],
    ['обычная ошибка', new Error('network'), 'Не удалось списать ресурс. Попробуйте ещё раз.'],
  ])('ошибка списания ресурса: %s', (_name, error, expected) => {
    expect(describeWithdrawResourceError(error)).toBe(expected)
  })

  it('описывает 404 склада с идентификатором', () => {
    expect(describeStockpileLoadError(new ApiError('склад не найден', 404), 999)).toEqual({
      title: 'Склад не найден',
      description: 'Склад с идентификатором 999 не найден. Возможно, он был удалён.',
    })
    expect(describeWithdrawResourceError(new ApiError('недостаточно ресурсов для списания', 409))).toContain(
      'недостаточно ресурсов для списания',
    )
  })

  it('описывает прочую ошибку загрузки склада', () => {
    expect(describeStockpileLoadError(new ApiError('internal error', 500), 7)).toEqual({
      title: 'Не удалось загрузить склад',
      description:
        'Не удалось загрузить данные склада. Попробуйте вернуться к списку и повторить позже.',
    })
  })

  it.each([
    ['404', new ApiError('stockpiles: not found', 404), 'Склад не найден. Возможно, он уже был удалён.'],
    ['400', new ApiError('invalid input', 400), 'Не удалось удалить склад. Попробуйте ещё раз.'],
    ['409', new ApiError('conflict', 409), 'Не удалось удалить склад. Попробуйте ещё раз.'],
    ['500', new ApiError('internal error', 500), 'Не удалось удалить склад. Попробуйте ещё раз.'],
    ['обычная ошибка', new Error('network'), 'Не удалось удалить склад. Попробуйте ещё раз.'],
  ])('ошибка удаления склада: %s', (_name, error, expected) => {
    expect(describeStockpileDeleteError(error)).toBe(expected)
  })
})
