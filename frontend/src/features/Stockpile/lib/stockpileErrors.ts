import { ApiError } from '../../../shared/api/http.ts'

export interface StockpileLoadErrorState {
  title: string
  description: string
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404
}

export function describeStockpileLoadError(error: unknown, id: number): StockpileLoadErrorState {
  if (isNotFoundError(error)) {
    return {
      title: 'Склад не найден',
      description: `Склад с идентификатором ${id} не найден. Возможно, он был удалён.`,
    }
  }
  return {
    title: 'Не удалось загрузить склад',
    description:
      'Не удалось загрузить данные склада. Попробуйте вернуться к списку и повторить позже.',
  }
}

export function describeCreateStockpileError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 400) {
      return 'Не удалось создать склад: проверьте введённые данные и попробуйте ещё раз.'
    }
    if (error.status === 409) {
      return 'Не удалось создать склад: конфликт при сохранении. Проверьте данные и попробуйте ещё раз.'
    }
  }
  return 'Не удалось создать склад. Попробуйте ещё раз.'
}

export function describeDepositResourceError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 400) {
      return 'Не удалось внести ресурс: проверьте выбранный предмет и количество.'
    }
    if (error.status === 404) return 'Склад или ресурс не найден.'
    if (error.status === 409) {
      return 'Не удалось внести ресурс: конфликт при изменении ресурсов склада. Попробуйте ещё раз.'
    }
  }
  return 'Не удалось внести ресурс. Попробуйте ещё раз.'
}

export function describeWithdrawResourceError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 409) {
      return 'Не удалось списать ресурс: недостаточно ресурсов для списания.'
    }
    if (error.status === 400) return 'Не удалось списать ресурс: проверьте количество.'
    if (error.status === 404) return 'Склад или ресурс не найден.'
  }
  return 'Не удалось списать ресурс. Попробуйте ещё раз.'
}

export function describeStockpileDeleteError(error: unknown): string {
  if (error instanceof ApiError && error.status === 404) {
    return 'Склад не найден. Возможно, он уже был удалён.'
  }
  return 'Не удалось удалить склад. Попробуйте ещё раз.'
}
