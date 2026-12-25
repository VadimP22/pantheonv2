import { describe, expect, it } from 'vitest'
import { ApiError } from '../../../shared/api/http.ts'
import {
  MAX_TASK_ITEM_COUNT,
  describeTaskLoadError,
  describeTaskMutationError,
  isValidTaskId,
  parseStrictCount,
  parseTaskFormCount,
  parseTaskId,
  validateTaskFormFields,
} from './taskValidation.ts'

describe('taskValidation', () => {
  it.each([
    ['1', 1],
    ['01', 1],
    ['999', 999],
  ])('разбирает валидный id %s', (raw, expected) => {
    expect(parseTaskId(raw)).toBe(expected)
  })

  it.each(['', 'abc', '1.5', '0', '-1', '1e2', '9007199254740993'])(
    'отклоняет невалидный id %s',
    (raw) => {
      expect(parseTaskId(raw)).toBeNull()
    },
  )

  it('проверяет числовой id', () => {
    expect(isValidTaskId(1)).toBe(true)
    expect(isValidTaskId(0)).toBe(false)
    expect(isValidTaskId(-1)).toBe(false)
    expect(isValidTaskId(1.5)).toBe(false)
    expect(isValidTaskId(Number.NaN)).toBe(false)
  })

  it.each([
    ['1', 1, 1],
    ['0', 0, 0],
    ['01', 0, 1],
    ['64', 1, 64],
    [String(MAX_TASK_ITEM_COUNT), 0, MAX_TASK_ITEM_COUNT],
  ])('разбирает строгое количество %s', (raw, min, expected) => {
    expect(parseStrictCount(raw, min)).toBe(expected)
  })

  it.each(['', '   ', '-1', '1.9', '1e3', '+1', 'abc', '1000000001', '1 000'])(
    'отклоняет невалидное количество %s',
    (raw) => {
      expect(parseStrictCount(raw, 1)).toBeNull()
    },
  )

  it('пустое количество формы равно нулю', () => {
    expect(parseTaskFormCount('')).toBe(0)
    expect(parseTaskFormCount('   ')).toBe(0)
    expect(parseTaskFormCount('0')).toBe(0)
    expect(parseTaskFormCount('64')).toBe(64)
    expect(parseTaskFormCount('-1')).toBeNull()
    expect(parseTaskFormCount('1.5')).toBeNull()
    expect(parseTaskFormCount('1000000001')).toBeNull()
  })

  it('валидирует обязательные поля и количества формы', () => {
    const result = validateTaskFormFields({
      name: '   ',
      isCheckbox: false,
      iconItemName: '',
      itemId: '',
      itemCount: '-1',
      targetItemCount: '1.5',
      stockpileId: '',
    })
    expect(result.errors).toEqual({
      name: 'Укажите название задачи.',
      itemId: 'Укажите ID предмета.',
      stockpileId: 'Выберите склад для ресурсной задачи',
      itemCount: 'Количество должно быть целым числом от 0 до 1 000 000 000.',
      targetItemCount: 'Количество должно быть целым числом от 0 до 1 000 000 000.',
    })
  })

  it('игнорирует количества и предмет для checkbox-задачи', () => {
    const result = validateTaskFormFields({
      name: 'Чекбокс',
      isCheckbox: true,
      iconItemName: '',
      itemId: '',
      itemCount: '-1',
      targetItemCount: '1.5',
      stockpileId: '',
    })
    expect(result.errors).toEqual({ iconItemName: 'Укажите иконку (item name).' })
    expect(result.itemCount).toBe(0)
    expect(result.targetItemCount).toBe(0)
  })

  it('разбирает пустые количества ресурсной задачи как ноль', () => {
    const result = validateTaskFormFields({
      name: 'Задача',
      isCheckbox: false,
      iconItemName: '',
      itemId: 'minecraft:stick',
      itemCount: '',
      targetItemCount: '',
      stockpileId: '3',
    })
    expect(result.errors).toEqual({})
    expect(result.itemCount).toBe(0)
    expect(result.targetItemCount).toBe(0)
  })

  it('маппит ошибки загрузки', () => {
    expect(describeTaskLoadError(new ApiError('not found', 404))).toBe(
      'Задача не найдена. Возможно, она была удалена.',
    )
    expect(describeTaskLoadError(new Error('boom'))).toBe(
      'Не удалось загрузить задачу. Попробуйте ещё раз.',
    )
  })

  it('маппит ошибки мутаций', () => {
    expect(describeTaskMutationError(new ApiError('bad', 400), 'create')).toBe(
      'Проверьте правильность заполнения полей задачи.',
    )
    expect(describeTaskMutationError(new ApiError('conflict', 409), 'update')).toBe(
      'Задача была изменена другим пользователем. Обновите страницу и попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new ApiError('missing', 404), 'update')).toBe(
      'Задача не найдена. Возможно, она была удалена.',
    )
    expect(describeTaskMutationError(new Error('boom'), 'create')).toBe(
      'Не удалось создать задачу. Попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new Error('boom'), 'update')).toBe(
      'Не удалось сохранить задачу. Попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new ApiError('missing', 404), 'delete')).toBe(
      'Задача не найдена. Возможно, она уже была удалена.',
    )
    expect(describeTaskMutationError(new ApiError('bad', 400), 'delete')).toBe(
      'Не удалось удалить задачу: проверьте данные и попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new ApiError('conflict', 409), 'delete')).toBe(
      'Не удалось удалить задачу из-за конфликта. Попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new Error('boom'), 'delete')).toBe(
      'Не удалось удалить задачу. Попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new ApiError('bad', 400), 'deposit')).toBe(
      'Проверьте количество и попробуйте ещё раз.',
    )
    expect(describeTaskMutationError(new Error('boom'), 'deposit')).toBe(
      'Не удалось внести ресурс. Попробуйте ещё раз.',
    )
  })
})
