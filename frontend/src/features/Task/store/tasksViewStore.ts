import { create } from 'zustand'

/** Режим отображения списка задач. */
export type TasksViewTab = 'all' | 'mine'

/** Состояние представлений списка задач: активная вкладка и страница. */
interface TasksViewState {
  /** Активная вкладка: все задачи или только мои. */
  tab: TasksViewTab
  /** Текущая страница списка (с 1). */
  page: number
  /** Выбрать вкладку и сбросить страницу на первую. */
  setTab: (tab: TasksViewTab) => void
  /** Установить номер страницы. */
  setPage: (page: number) => void
}

/** Хранилище вкладки и страницы списка задач (без сохранения в localStorage). */
export const useTasksViewStore = create<TasksViewState>((set) => ({
  tab: 'all',
  page: 1,
  setTab: (tab) => set({ tab, page: 1 }),
  setPage: (page) => set({ page }),
}))
