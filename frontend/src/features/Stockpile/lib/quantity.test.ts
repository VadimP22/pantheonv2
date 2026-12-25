import { describe, expect, it } from 'vitest'
import { MAX_RESOURCE_COUNT, validateQuantity } from './quantity.ts'

describe('validateQuantity', () => {
  it.each([
    ['пустая строка', '', null, 'Укажите количество.'],
    ['пробелы', '   ', null, 'Укажите количество.'],
    ['ноль', '0', null, 'Количество должно быть не меньше 1.'],
    ['отрицательное', '-5', null, 'Количество должно быть целым числом.'],
    ['дробное', '1.9', null, 'Количество должно быть целым числом.'],
    ['экспонента', '1e2', null, 'Количество должно быть целым числом.'],
    ['плюс', '+1', null, 'Количество должно быть целым числом.'],
    ['текст', 'abc', null, 'Количество должно быть целым числом.'],
    ['единица', '1', 1, null],
    ['обычное число', '64', 64, null],
    ['максимум', String(MAX_RESOURCE_COUNT), MAX_RESOURCE_COUNT, null],
    [
      'больше максимума',
      String(MAX_RESOURCE_COUNT + 1),
      null,
      'Количество не должно превышать 1 000 000 000.',
    ],
  ])('%s', (_name, raw, expectedValue, expectedError) => {
    expect(validateQuantity(raw)).toEqual({ value: expectedValue, error: expectedError })
  })
})
