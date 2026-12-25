import { describe, expect, it } from 'vitest'
import { formatItemStacks } from './formatItemStacks.ts'

describe('formatItemStacks', () => {
  it.each([
    [0, '0 предметов'],
    [1, '1 предмет'],
    [2, '2 предмета'],
    [5, '5 предметов'],
    [62, '62 предмета'],
    [64, '1 стак'],
    [65, '1 стак + 1 предмет'],
    [70, '1 стак + 6 предметов'],
    [128, '2 стака'],
    [129, '2 стака + 1 предмет'],
    [704, '11 стаков'],
    [1344, '21 стак'],
    [1408, '22 стака'],
    [Number.NaN, '—'],
    [Number.POSITIVE_INFINITY, '—'],
    [-1, '—'],
  ])('%s → %s', (count, expected) => {
    expect(formatItemStacks(count)).toBe(expected)
  })
})
