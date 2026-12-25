const PROJECT_ID_PATTERN = /^[1-9]\d*$/

export function parseProjectId(raw: string | undefined): number | null {
  if (raw == null || !PROJECT_ID_PATTERN.test(raw)) return null
  const id = Number(raw)
  return Number.isSafeInteger(id) && id > 0 ? id : null
}

export function isValidProjectId(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0
}
