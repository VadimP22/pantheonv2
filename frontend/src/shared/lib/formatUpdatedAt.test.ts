import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { formatUpdatedAt } from './formatUpdatedAt.ts'

const NOW = new Date(2026, 11, 23, 12, 0, 0)
const HOUR_MS = 60 * 60 * 1000

describe('formatUpdatedAt', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(NOW)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it.each([
    ['', ''],
    ['not-a-date', ''],
  ])('возвращает пустую строку для %j', (iso, expected) => {
    expect(formatUpdatedAt(iso)).toBe(expected)
  })

  it('возвращает недавнее время для давности меньше часа', () => {
    const iso = new Date(NOW.getTime() - 30 * 60 * 1000).toISOString()
    expect(formatUpdatedAt(iso)).toBe('обновлено недавно')
  })

  it.each([
    [1, 'изменено 1 час назад'],
    [2, 'изменено 2 часа назад'],
    [5, 'изменено 5 часов назад'],
    [11, 'изменено 11 часов назад'],
    [21, 'изменено 21 час назад'],
  ])('склоняет часы для давности %i ч', (hours, expected) => {
    const iso = new Date(NOW.getTime() - hours * HOUR_MS).toISOString()
    expect(formatUpdatedAt(iso)).toBe(expected)
  })

  it('форматирует дату для давности больше суток', () => {
    const iso = new Date(2025, 0, 5, 12, 0, 0).toISOString()
    expect(formatUpdatedAt(iso)).toBe('изменено 05.01.2025')
  })

  it('переходит к форматированной дате ровно через сутки', () => {
    const iso = new Date(NOW.getTime() - 24 * HOUR_MS).toISOString()
    expect(formatUpdatedAt(iso)).toBe('изменено 22.12.2026')
  })
})
