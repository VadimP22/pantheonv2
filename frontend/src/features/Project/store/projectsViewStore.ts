import { create } from 'zustand'

/** Состояние представлений списка проектов: поисковый запрос и страница. */
interface ProjectsViewState {
  /** Нормализованный (trimmed) поисковый запрос по названию проекта; пустая строка — без фильтра. */
  query: string
  /** Текущая страница списка (с 1). */
  page: number
  /** Установить поисковый запрос и сбросить страницу на первую. */
  setQuery: (value: string) => void
  /** Установить номер страницы. */
  setPage: (page: number) => void
}

/** Хранилище поискового запроса и страницы списка проектов (без сохранения в localStorage). */
export const useProjectsViewStore = create<ProjectsViewState>((set) => ({
  query: '',
  page: 1,
  setQuery: (value) => set({ query: value.trim(), page: 1 }),
  setPage: (page) => set({ page }),
}))
