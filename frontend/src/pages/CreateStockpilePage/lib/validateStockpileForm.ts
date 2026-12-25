import type { CreateStockpileInputDTO } from '../../../shared/generated/dto.ts'

export interface StockpileFormValues {
  name: string
  dimension: string
  iconName: string
  x: string
  y: string
  z: string
}

export type StockpileFieldKey = keyof StockpileFormValues
export type StockpileFieldErrors = Partial<Record<StockpileFieldKey, string>>

export interface StockpileValidationResult {
  errors: StockpileFieldErrors
  input: CreateStockpileInputDTO | null
}

export const COORDINATE_MIN = -30_000_000
export const COORDINATE_MAX = 30_000_000

const decimalPattern = /^[+-]?(?:\d+\.?\d*|\.\d+)$/

function parseCoordinate(
  raw: string,
  axis: string,
): { value: number | null; error: string | null } {
  const trimmed = raw.trim()
  if (trimmed === '') return { value: null, error: `Укажите координату ${axis}.` }
  if (!decimalPattern.test(trimmed)) {
    return { value: null, error: `Координата ${axis} должна быть числом.` }
  }
  const value = Number(trimmed)
  if (!Number.isFinite(value)) {
    return { value: null, error: `Координата ${axis} должна быть числом.` }
  }
  if (value < COORDINATE_MIN || value > COORDINATE_MAX) {
    return {
      value: null,
      error: `Координата ${axis} должна быть в диапазоне от -30 000 000 до 30 000 000.`,
    }
  }
  return { value, error: null }
}

export function validateStockpileForm(values: StockpileFormValues): StockpileValidationResult {
  const errors: StockpileFieldErrors = {}
  const name = values.name.trim()
  const dimension = values.dimension.trim()
  const iconName = values.iconName.trim()
  if (name === '') errors.name = 'Укажите название склада.'
  if (dimension === '') errors.dimension = 'Укажите измерение.'
  if (iconName === '') errors.iconName = 'Укажите иконку.'
  const x = parseCoordinate(values.x, 'X')
  const y = parseCoordinate(values.y, 'Y')
  const z = parseCoordinate(values.z, 'Z')
  if (x.error != null) errors.x = x.error
  if (y.error != null) errors.y = y.error
  if (z.error != null) errors.z = z.error
  if (Object.keys(errors).length > 0 || x.value == null || y.value == null || z.value == null) {
    return { errors, input: null }
  }
  return {
    errors,
    input: { name, dimension, icon_name: iconName, x: x.value, y: y.value, z: z.value },
  }
}
