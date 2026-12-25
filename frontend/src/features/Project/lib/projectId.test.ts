import { describe, expect, it } from 'vitest'
import { isValidProjectId, parseProjectId } from './projectId.ts'

describe('parseProjectId', () => {
  it('принимает канонические положительные безопасные целые', () => {
    expect(parseProjectId('1')).toBe(1)
    expect(parseProjectId('42')).toBe(42)
    expect(parseProjectId('9007199254740991')).toBe(9007199254740991)
  })

  it('отклоняет неканонические и небезопасные идентификаторы', () => {
    const invalid = [
      undefined,
      '',
      '0',
      '-1',
      '042',
      '1.5',
      '1e3',
      'abc',
      '42abc',
      ' 42',
      '42 ',
      '+42',
      '9007199254740992',
      '999999999999999999999',
    ]
    for (const raw of invalid) {
      expect(parseProjectId(raw)).toBeNull()
    }
  })
})

describe('isValidProjectId', () => {
  it('проверяет число как положительный безопасный целый id', () => {
    expect(isValidProjectId(1)).toBe(true)
    expect(isValidProjectId(9007199254740991)).toBe(true)
    expect(isValidProjectId(0)).toBe(false)
    expect(isValidProjectId(-1)).toBe(false)
    expect(isValidProjectId(1.5)).toBe(false)
    expect(isValidProjectId(Number.NaN)).toBe(false)
    expect(isValidProjectId('42')).toBe(false)
  })
})
