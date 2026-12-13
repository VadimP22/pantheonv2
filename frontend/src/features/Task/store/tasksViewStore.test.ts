import { beforeEach, describe, expect, it } from 'vitest'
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
})
