import { describe, expect, it } from 'vitest'
import { validateStockpileForm } from './validateStockpileForm.ts'
import type { StockpileFormValues } from './validateStockpileForm.ts'

const validValues: StockpileFormValues = {
  name: '  База  ',
  dimension: '  overworld  ',
  iconName: '  minecraft:chest  ',
  x: ' 10 ',
  y: '64.5',
  z: '-5',
}

describe('validateStockpileForm', () => {
  it('возвращает ошибки для пустых и пробельных обязательных полей', () => {
    const result = validateStockpileForm({
      ...validValues,
      name: '   ',
      dimension: '',
      iconName: '  ',
    })
    expect(result.input).toBeNull()
    expect(result.errors).toEqual({
      name: 'Укажите название склада.',
      dimension: 'Укажите измерение.',
      iconName: 'Укажите иконку.',
    })
  })

  it.each([
    ['пустая строка', '', 'Укажите координату X.'],
    ['пробелы', '   ', 'Укажите координату X.'],
    ['буквы', 'abc', 'Координата X должна быть числом.'],
    ['Infinity', 'Infinity', 'Координата X должна быть числом.'],
    ['NaN', 'NaN', 'Координата X должна быть числом.'],
    ['экспонента с переполнением', '1e309', 'Координата X должна быть числом.'],
    [
      'больше максимума',
      '30000000.1',
      'Координата X должна быть в диапазоне от -30 000 000 до 30 000 000.',
    ],
    [
      'меньше минимума',
      '-30000001',
      'Координата X должна быть в диапазоне от -30 000 000 до 30 000 000.',
    ],
    [
      'выход за диапазон',
      '99999999',
      'Координата X должна быть в диапазоне от -30 000 000 до 30 000 000.',
    ],
  ])('координата X: %s', (_name, raw, expectedError) => {
    const result = validateStockpileForm({ ...validValues, x: raw })
    expect(result.input).toBeNull()
    expect(result.errors).toEqual({ x: expectedError })
  })

  it('проверяет координаты Y и Z', () => {
    const result = validateStockpileForm({ ...validValues, y: 'abc', z: '40000000' })
    expect(result.input).toBeNull()
    expect(result.errors).toEqual({
      y: 'Координата Y должна быть числом.',
      z: 'Координата Z должна быть в диапазоне от -30 000 000 до 30 000 000.',
    })
  })

  it.each([
    ['-30000000', -30_000_000],
    ['30000000', 30_000_000],
    ['-5', -5],
    ['64.5', 64.5],
    ['.5', 0.5],
    ['+2', 2],
  ])('принимает допустимую координату %s', (raw, expected) => {
    const result = validateStockpileForm({ ...validValues, x: raw })
    expect(result.errors).toEqual({})
    expect(result.input).toEqual({
      name: 'База',
      dimension: 'overworld',
      icon_name: 'minecraft:chest',
      x: expected,
      y: 64.5,
      z: -5,
    })
  })

  it('обрезает пробелы в name, dimension и iconName', () => {
    const result = validateStockpileForm(validValues)
    expect(result.errors).toEqual({})
    expect(result.input).toEqual({
      name: 'База',
      dimension: 'overworld',
      icon_name: 'minecraft:chest',
      x: 10,
      y: 64.5,
      z: -5,
    })
  })
})
