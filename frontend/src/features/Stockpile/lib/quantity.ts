export const MAX_RESOURCE_COUNT = 1_000_000_000

export interface QuantityValidationResult {
  value: number | null
  error: string | null
}

const integerPattern = /^\d+$/

export function validateQuantity(raw: string): QuantityValidationResult {
  const trimmed = raw.trim()
  if (trimmed === '') return { value: null, error: 'Укажите количество.' }
  if (!integerPattern.test(trimmed)) {
    return { value: null, error: 'Количество должно быть целым числом.' }
  }
  const parsed = Number(trimmed)
  if (!Number.isSafeInteger(parsed) || parsed > MAX_RESOURCE_COUNT) {
    return { value: null, error: 'Количество не должно превышать 1 000 000 000.' }
  }
  if (parsed < 1) return { value: null, error: 'Количество должно быть не меньше 1.' }
  return { value: parsed, error: null }
}
