import { create } from 'zustand'

export type TasksViewTab = 'all' | 'mine'

interface TasksViewState {
  tab: TasksViewTab
  page: number
  setTab: (tab: TasksViewTab) => void
  setPage: (page: number) => void
}

export const useTasksViewStore = create<TasksViewState>((set, get) => ({
  tab: 'all',
  page: 1,
  setTab: (tab) => {
    const state = get()
    if (state.tab === tab && state.page === 1) return
    set({ tab, page: 1 })
  },
  setPage: (page) => {
    if (get().page === page) return
    set({ page })
  },
}))
