import { create } from 'zustand'

interface ProjectsViewState {
  query: string
  page: number
  setQuery: (value: string) => void
  setPage: (page: number) => void
}

export const useProjectsViewStore = create<ProjectsViewState>((set) => ({
  query: '',
  page: 1,
  setQuery: (value) => set({ query: value.trim(), page: 1 }),
  setPage: (page) => set({ page }),
}))
