import { create } from 'zustand'

interface ProjectsViewState {
  query: string
  page: number
  setQuery: (value: string) => void
  setPage: (page: number) => void
}

export const useProjectsViewStore = create<ProjectsViewState>((set, get) => ({
  query: '',
  page: 1,
  setQuery: (value) => {
    const query = value.trim()
    const state = get()
    if (state.query === query && state.page === 1) return
    set({ query, page: 1 })
  },
  setPage: (page) => {
    if (get().page === page) return
    set({ page })
  },
}))
