export const LOGIN_PATH = '/login'

const REDIRECT_BASE = 'http://pantheon.invalid'
const MAX_DECODE_PASSES = 3

function hasUnsafeCharacters(value: string): boolean {
  for (let index = 0; index < value.length; index += 1) {
    const code = value.charCodeAt(index)
    if (code <= 0x1f || code === 0x7f || code === 0x5c) return true
  }
  return false
}

function isLoginPath(pathname: string): boolean {
  const lower = pathname.toLowerCase()
  return lower === LOGIN_PATH || lower.startsWith(`${LOGIN_PATH}/`)
}

function decodePathRepeatedly(value: string): string | null {
  let current = value
  for (let pass = 0; pass < MAX_DECODE_PASSES; pass += 1) {
    try {
      const next = decodeURIComponent(current)
      if (next === current) return current
      current = next
    } catch {
      return null
    }
  }
  return current
}

function trySanitizeRedirectTarget(raw: unknown): string | null {
  if (typeof raw !== 'string') return null
  if (raw.length === 0 || raw.trim() !== raw) return null
  if (!raw.startsWith('/') || raw.startsWith('//')) return null
  if (hasUnsafeCharacters(raw)) return null

  let parsed: URL
  try {
    parsed = new URL(raw, REDIRECT_BASE)
  } catch {
    return null
  }
  if (parsed.origin !== REDIRECT_BASE) return null
  if (parsed.pathname.startsWith('//')) return null
  if (isLoginPath(parsed.pathname)) return null

  const decoded = decodePathRepeatedly(parsed.pathname)
  if (decoded === null) return null
  if (hasUnsafeCharacters(decoded) || decoded.startsWith('//')) return null
  if (isLoginPath(decoded)) return null

  let decodedParsed: URL
  try {
    decodedParsed = new URL(decoded, REDIRECT_BASE)
  } catch {
    return null
  }
  if (decodedParsed.origin !== REDIRECT_BASE) return null
  if (decodedParsed.pathname.startsWith('//')) return null
  if (isLoginPath(decodedParsed.pathname)) return null

  return `${parsed.pathname}${parsed.search}${parsed.hash}`
}

export function sanitizeRedirectTarget(raw: unknown): string {
  return trySanitizeRedirectTarget(raw) ?? '/'
}

function readStateFrom(state: unknown): unknown {
  if (state != null && typeof state === 'object' && 'from' in state) {
    return (state as { from?: unknown }).from
  }
  return undefined
}

export function resolveLoginRedirectTarget(state: unknown, search: string): string {
  const stateFrom = readStateFrom(state)
  if (stateFrom !== undefined && stateFrom !== null) {
    return sanitizeRedirectTarget(stateFrom)
  }
  const queryFrom = new URLSearchParams(search).get('from')
  return sanitizeRedirectTarget(queryFrom)
}
