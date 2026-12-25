import { describe, expect, it } from 'vitest'
import { formatTaskCount, pluralizeRu } from './pluralizeRu.ts'

describe('pluralizeRu', () => {
  it('выбирает форму задача для чисел на 1', () => {
    for (const count of [1, 21, 31, 101]) {
      expect(pluralizeRu(count, ['задача', 'задачи', 'задач'])).toBe('задача')
    }
  })

  it('выбирает форму задачи для чисел на 2-4 кроме 11-14', () => {
    for (const count of [2, 3, 4, 22, 23, 24, 102, 103, 104]) {
      expect(pluralizeRu(count, ['задача', 'задачи', 'задач'])).toBe('задачи')
    }
  })

  it('выбирает форму задач для остальных чисел', () => {
    for (const count of [0, 5, 6, 11, 12, 13, 14, 25, 100, 111, 112, 113, 114]) {
      expect(pluralizeRu(count, ['задача', 'задачи', 'задач'])).toBe('задач')
    }
  })
})

describe('formatTaskCount', () => {
  it('форматирует количество задач по-русски', () => {
    expect(formatTaskCount(0)).toBe('0 задач')
    expect(formatTaskCount(1)).toBe('1 задача')
    expect(formatTaskCount(2)).toBe('2 задачи')
    expect(formatTaskCount(5)).toBe('5 задач')
    expect(formatTaskCount(11)).toBe('11 задач')
    expect(formatTaskCount(21)).toBe('21 задача')
  })

  it('возвращает прочерк для нечислового значения', () => {
    expect(formatTaskCount(Number.NaN)).toBe('—')
  })
})
