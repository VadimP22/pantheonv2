import { describe, expect, it } from 'vitest'
import {
  resolveLoginRedirectTarget,
  sanitizeRedirectTarget,
} from './loginRedirect.ts'

describe('sanitizeRedirectTarget', () => {
  it.each([
    ['/', '/'],
    ['/projects', '/projects'],
    ['/tasks/1?tab=1#top', '/tasks/1?tab=1#top'],
    ['/login/../projects', '/projects'],
  ])('принимает внутренний путь %s', (raw, expected) => {
    expect(sanitizeRedirectTarget(raw)).toBe(expected)
  })

  it.each([
    undefined,
    null,
    42,
    '',
    '   ',
    ' /projects',
    '/projects ',
    'https://evil.example/path',
    'http://evil.example/path',
    'javascript:alert(1)',
    'data:text/html,1',
    'projects',
    '//evil.example/path',
    '///evil.example/path',
    '/\\evil.example/path',
    '/login',
    '/login?from=/projects',
    '/login/extra',
    '/LOGIN',
    '/LoGiN/extra',
    '/%6cogin',
    '/%2F%2Fevil.example',
    '/%5Cevil.example',
    '/%252F%252Fevil.example',
    '/login/../login',
    '/..//evil.example',
    '/projects\u0000',
    '/projects\nnext',
    '/%E0%A4%A',
  ])('отклоняет небезопасный target %s', (raw) => {
    expect(sanitizeRedirectTarget(raw)).toBe('/')
  })
})

describe('resolveLoginRedirectTarget', () => {
  it('отдаёт приоритет state.from', () => {
    expect(resolveLoginRedirectTarget({ from: '/tasks/5?tab=1#top' }, '?from=%2Fprojects')).toBe(
      '/tasks/5?tab=1#top',
    )
  })

  it('использует query from при отсутствии state.from', () => {
    expect(resolveLoginRedirectTarget(undefined, '?from=%2Fprojects%3Fpage%3D2')).toBe(
      '/projects?page=2',
    )
    expect(resolveLoginRedirectTarget({}, '?from=%2Ftasks')).toBe('/tasks')
  })

  it('не использует query, если state.from передан и небезопасен', () => {
    expect(resolveLoginRedirectTarget({ from: 'https://evil.example' }, '?from=%2Fprojects')).toBe(
      '/',
    )
    expect(resolveLoginRedirectTarget({ from: '/login' }, '?from=%2Fprojects')).toBe('/')
  })

  it('возвращает / при отсутствии target', () => {
    expect(resolveLoginRedirectTarget(undefined, '')).toBe('/')
  })
})
