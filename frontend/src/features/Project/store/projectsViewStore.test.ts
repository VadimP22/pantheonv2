import { beforeEach, describe, expect, it } from 'vitest'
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
})
