import { QueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { describe, expect, it } from 'vitest'
import { taskLinkProjectKey, taskLinkTasksKey } from '../../features/TaskProjectLink/lib/taskLinkQueryKeys.ts'
import { editProjectKey } from '../../pages/EditProjectPage/hooks/useEditProject.ts'
import { editProjectTasksKey } from '../../pages/EditProjectPage/hooks/useProjectTasks.ts'
import {
  projectKeys,
  stockpileKeys,
  stockpileResourceKeys,
  taskKeys,
} from './keys.ts'

function clientWith(keys: QueryKey[]): QueryClient {
  const queryClient = new QueryClient()
  for (const queryKey of keys) {
    queryClient.setQueryData(queryKey, { items: [] })
  }
  return queryClient
}

function isInvalidated(queryClient: QueryClient, queryKey: QueryKey): boolean {
  const queries = queryClient.getQueryCache().findAll({ queryKey })
  return queries.length > 0 && queries.every((query) => query.state.isInvalidated)
}

function isUntouched(queryClient: QueryClient, queryKey: QueryKey): boolean {
  const queries = queryClient.getQueryCache().findAll({ queryKey })
  return queries.length > 0 && queries.every((query) => !query.state.isInvalidated)
}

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

  it('taskKeys.lists покрывает списки с projectId и не затрагивает другие семейства', () => {
    const queryClient = clientWith([
      taskKeys.list({ page: 1, pageSize: 100 }),
      taskKeys.list({ page: 2, pageSize: 100, projectId: 42 }),
      taskKeys.allPages(),
      taskKeys.detail(3),
      taskLinkTasksKey('attach', 3, 42),
      editProjectTasksKey(42),
    ])

    queryClient.invalidateQueries({ queryKey: taskKeys.lists() })

    expect(isInvalidated(queryClient, taskKeys.list({ page: 1, pageSize: 100 }))).toBe(true)
    expect(isInvalidated(queryClient, taskKeys.list({ page: 2, pageSize: 100, projectId: 42 }))).toBe(true)
    expect(isUntouched(queryClient, taskKeys.allPages())).toBe(true)
    expect(isUntouched(queryClient, taskKeys.detail(3))).toBe(true)
    expect(isUntouched(queryClient, taskLinkTasksKey('attach', 3, 42))).toBe(true)
    expect(isUntouched(queryClient, editProjectTasksKey(42))).toBe(true)
  })

  it('taskKeys.details покрывает детальные ключи задач', () => {
    const queryClient = clientWith([taskKeys.detail(3), taskKeys.list({ page: 1 })])
    queryClient.invalidateQueries({ queryKey: taskKeys.details() })
    expect(isInvalidated(queryClient, taskKeys.detail(3))).toBe(true)
    expect(isUntouched(queryClient, taskKeys.list({ page: 1 }))).toBe(true)
  })

  it('taskKeys.taskLink покрывает custom-ключ задач привязки', () => {
    const queryClient = clientWith([taskLinkTasksKey('attach', 3, 42), taskKeys.allPages()])
    queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
    expect(isInvalidated(queryClient, taskLinkTasksKey('attach', 3, 42))).toBe(true)
    expect(isUntouched(queryClient, taskKeys.allPages())).toBe(true)
  })

  it('taskKeys.editProject покрывает custom-ключ задач редактирования проекта', () => {
    const queryClient = clientWith([editProjectTasksKey(42), taskKeys.list({ page: 1 })])
    queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
    expect(isInvalidated(queryClient, editProjectTasksKey(42))).toBe(true)
    expect(isUntouched(queryClient, taskKeys.list({ page: 1 }))).toBe(true)
  })

  it('projectKeys.lists покрывает списки проектов', () => {
    const queryClient = clientWith([
      projectKeys.list({ page: 1 }),
      projectKeys.detail(42),
      taskLinkProjectKey('attach', 42),
      editProjectKey(42),
    ])
    queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
    expect(isInvalidated(queryClient, projectKeys.list({ page: 1 }))).toBe(true)
    expect(isUntouched(queryClient, projectKeys.detail(42))).toBe(true)
    expect(isUntouched(queryClient, taskLinkProjectKey('attach', 42))).toBe(true)
    expect(isUntouched(queryClient, editProjectKey(42))).toBe(true)
  })

  it('projectKeys.taskLink покрывает custom-ключ проекта привязки', () => {
    const queryClient = clientWith([taskLinkProjectKey('attach', 42), projectKeys.detail(42)])
    queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
    expect(isInvalidated(queryClient, taskLinkProjectKey('attach', 42))).toBe(true)
    expect(isUntouched(queryClient, projectKeys.detail(42))).toBe(true)
  })

  it('projectKeys.editPage покрывает custom-ключ редактирования проекта', () => {
    const queryClient = clientWith([editProjectKey(42), projectKeys.detail(42)])
    queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
    expect(isInvalidated(queryClient, editProjectKey(42))).toBe(true)
    expect(isUntouched(queryClient, projectKeys.detail(42))).toBe(true)
  })

  it('stockpileKeys.lists покрывает списки складов, не затрагивая детали', () => {
    const queryClient = clientWith([
      stockpileKeys.list({ page: 1 }),
      stockpileKeys.detail(7),
    ])
    queryClient.invalidateQueries({ queryKey: stockpileKeys.lists() })
    expect(isInvalidated(queryClient, stockpileKeys.list({ page: 1 }))).toBe(true)
    expect(isUntouched(queryClient, stockpileKeys.detail(7))).toBe(true)
  })

  it('stockpileResourceKeys.forStockpile покрывает оба варианта запроса своего склада', () => {
    const queryClient = clientWith([
      stockpileResourceKeys.list(7),
      stockpileResourceKeys.list(7, 'доска'),
      stockpileResourceKeys.list(8),
    ])
    queryClient.invalidateQueries({ queryKey: stockpileResourceKeys.forStockpile(7) })
    expect(isInvalidated(queryClient, stockpileResourceKeys.list(7))).toBe(true)
    expect(isInvalidated(queryClient, stockpileResourceKeys.list(7, 'доска'))).toBe(true)
    expect(isUntouched(queryClient, stockpileResourceKeys.list(8))).toBe(true)
  })
})
