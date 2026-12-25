import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useProjectsViewStore } from './projectsViewStore.ts'

describe('projectsViewStore', () => {
  beforeEach(() => {
    useProjectsViewStore.setState({ query: '', page: 1 })
  })

  it('обрезает запрос и сбрасывает страницу в setQuery', () => {
    useProjectsViewStore.getState().setPage(4)
    expect(useProjectsViewStore.getState().page).toBe(4)

    useProjectsViewStore.getState().setQuery('  доска  ')
    expect(useProjectsViewStore.getState()).toMatchObject({ query: 'доска', page: 1 })
  })

  it('устанавливает страницу через setPage', () => {
    useProjectsViewStore.getState().setPage(3)
    expect(useProjectsViewStore.getState()).toMatchObject({ query: '', page: 3 })
  })

  it('атомарно синхронизирует query и page через syncView', () => {
    const listener = vi.fn()
    const unsubscribe = useProjectsViewStore.subscribe(listener)
    try {
      useProjectsViewStore.getState().syncView('  доска  ', 4)
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'доска', page: 4 })
      expect(listener).toHaveBeenCalledTimes(1)

      useProjectsViewStore.getState().syncView('доска', 4)
      expect(listener).toHaveBeenCalledTimes(1)

      useProjectsViewStore.getState().syncView('доска', 0)
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'доска', page: 1 })
      expect(listener).toHaveBeenCalledTimes(2)
    } finally {
      unsubscribe()
    }
  })

  it('не уведомляет подписчиков при установке тех же значений', () => {
    const listener = vi.fn()
    const unsubscribe = useProjectsViewStore.subscribe(listener)
    try {
      useProjectsViewStore.getState().setPage(1)
      useProjectsViewStore.getState().setQuery('   ')
      expect(listener).not.toHaveBeenCalled()

      useProjectsViewStore.getState().setQuery('  доска  ')
      expect(listener).toHaveBeenCalledTimes(1)
      expect(useProjectsViewStore.getState()).toMatchObject({ query: 'доска', page: 1 })

      useProjectsViewStore.getState().setQuery(' доска ')
      expect(listener).toHaveBeenCalledTimes(1)

      useProjectsViewStore.getState().setPage(1)
      expect(listener).toHaveBeenCalledTimes(1)
    } finally {
      unsubscribe()
    }
  })

  it('уведомляет и сбрасывает страницу при том же запросе и странице не равной единице', () => {
    useProjectsViewStore.getState().setPage(4)
    const listener = vi.fn()
    const unsubscribe = useProjectsViewStore.subscribe(listener)
    try {
      useProjectsViewStore.getState().setQuery('')
      expect(listener).toHaveBeenCalledTimes(1)
      expect(useProjectsViewStore.getState()).toMatchObject({ query: '', page: 1 })

      useProjectsViewStore.getState().setPage(2)
      expect(listener).toHaveBeenCalledTimes(2)
    } finally {
      unsubscribe()
    }
  })
})
