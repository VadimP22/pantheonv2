import { QueryClient } from '@tanstack/react-query'
import { describe, expect, it } from 'vitest'
import { projectKeys, stockpileResourceKeys } from './keys.ts'

describe('keys', () => {
  it('строит трёхэлементный ключ списка ресурсов склада без запроса', () => {
    expect(stockpileResourceKeys.list(7)).toEqual(['stockpileResources', 'list', 7])
  })

  it('строит четырёхэлементный ключ списка ресурсов склада с запросом', () => {
    expect(stockpileResourceKeys.list(7, 'доска')).toEqual([
      'stockpileResources',
      'list',
      7,
      'доска',
    ])
  })

  it('трактует пустой запрос как отсутствие запроса', () => {
    expect(stockpileResourceKeys.list(7, '')).toEqual(['stockpileResources', 'list', 7])
  })

  it('инвалидирует оба варианта ключа stockpileResourceKeys через реальный QueryClient', () => {
    const queryClient = new QueryClient()

    queryClient.setQueryData(stockpileResourceKeys.list(7), { items: [] })
    queryClient.setQueryData(stockpileResourceKeys.list(7, 'доска'), { items: [] })
    queryClient.setQueryData(projectKeys.list({ page: 1 }), { items: [] })

    queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.all })

    const cache = queryClient.getQueryCache()
    const invalidated = cache.findAll({ queryKey: stockpileResourceKeys.all })
    expect(invalidated).toHaveLength(2)
    expect(invalidated.every((query) => query.state.isInvalidated)).toBe(true)

    const control = cache.findAll({ queryKey: projectKeys.all })
    expect(control).toHaveLength(1)
    expect(control[0]?.state.isInvalidated).toBe(false)
  })
})
