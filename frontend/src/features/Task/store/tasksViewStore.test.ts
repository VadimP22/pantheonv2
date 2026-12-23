import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useTasksViewStore } from './tasksViewStore.ts'

describe('tasksViewStore', () => {
  beforeEach(() => {
    useTasksViewStore.setState({ tab: 'all', page: 1 })
  })

  it('сбрасывает страницу при смене вкладки', () => {
    useTasksViewStore.getState().setPage(5)
    expect(useTasksViewStore.getState().page).toBe(5)

    useTasksViewStore.getState().setTab('mine')
    expect(useTasksViewStore.getState()).toMatchObject({ tab: 'mine', page: 1 })
  })

  it('устанавливает страницу через setPage', () => {
    useTasksViewStore.getState().setPage(2)
    expect(useTasksViewStore.getState()).toMatchObject({ tab: 'all', page: 2 })
  })

  it('не уведомляет подписчиков при установке тех же значений', () => {
    const listener = vi.fn()
    const unsubscribe = useTasksViewStore.subscribe(listener)
    try {
      useTasksViewStore.getState().setPage(1)
      useTasksViewStore.getState().setTab('all')
      expect(listener).not.toHaveBeenCalled()

      useTasksViewStore.getState().setPage(2)
      expect(listener).toHaveBeenCalledTimes(1)

      useTasksViewStore.getState().setPage(2)
      expect(listener).toHaveBeenCalledTimes(1)
    } finally {
      unsubscribe()
    }
  })

  it('уведомляет и сбрасывает страницу при той же вкладке и странице не равной единице', () => {
    useTasksViewStore.getState().setPage(3)
    const listener = vi.fn()
    const unsubscribe = useTasksViewStore.subscribe(listener)
    try {
      useTasksViewStore.getState().setTab('all')
      expect(listener).toHaveBeenCalledTimes(1)
      expect(useTasksViewStore.getState()).toMatchObject({ tab: 'all', page: 1 })
    } finally {
      unsubscribe()
    }
  })
})
