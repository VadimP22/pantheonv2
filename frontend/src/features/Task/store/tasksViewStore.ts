import { create } from 'zustand'

export type TasksViewTab = 'all' | 'mine'

interface TasksViewState {
  tab: TasksViewTab
  page: number
  setTab: (tab: TasksViewTab) => void
  setPage: (page: number) => void
}

export const useTasksViewStore = create<TasksViewState>((set) => ({
  tab: 'all',
  page: 1,
  setTab: (tab) => set({ tab, page: 1 }),
  setPage: (page) => set({ page }),
}))
