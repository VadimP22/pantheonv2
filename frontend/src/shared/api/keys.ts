import type { ListProjectsParams } from './projects.ts'
import type { ListStockpilesParams } from './stockpile.ts'
import type { ListTasksParams } from './tasks.ts'
import type { ItemCompletionsParams } from './itemCompletions.ts'
import type { GlobalSearchRequestDTO } from '../generated/dto.ts'

export const stockpileKeys = {
  all: ['stockpiles'] as const,
  lists: () => ['stockpiles', 'list'] as const,
  list: (params: ListStockpilesParams) => ['stockpiles', 'list', params] as const,
  detail: (id: number) => ['stockpiles', 'detail', id] as const,
}

export const stockpileResourceKeys = {
  all: ['stockpileResources'] as const,
  lists: () => ['stockpileResources', 'list'] as const,
  forStockpile: (stockpileId: number) =>
    ['stockpileResources', 'list', stockpileId] as const,
  list: (stockpileId: number, query?: string) =>
    query
      ? (['stockpileResources', 'list', stockpileId, query] as const)
      : (['stockpileResources', 'list', stockpileId] as const),
}

export const taskKeys = {
  all: ['tasks'] as const,
  lists: () => ['tasks', 'list'] as const,
  allPages: () => ['tasks', 'allPages'] as const,
  list: (params: ListTasksParams) => ['tasks', 'list', params] as const,
  details: () => ['tasks', 'detail'] as const,
  detail: (id: number) => ['tasks', 'detail', id] as const,
  taskLink: () => ['tasks', 'taskLink'] as const,
  editProject: () => ['tasks', 'editProject'] as const,
  delete: (id: number) => ['tasks', 'delete', id] as const,
}

export const itemLocalizationKeys = {
  all: ['itemLocalizations'] as const,
  detail: (lang: string, itemId: string) => ['itemLocalizations', 'detail', lang, itemId] as const,
}

export const itemCompletionKeys = {
  all: ['itemCompletions'] as const,
  list: (params: ItemCompletionsParams) => ['itemCompletions', 'list', params] as const,
}

export const projectKeys = {
  all: ['projects'] as const,
  lists: () => ['projects', 'list'] as const,
  list: (params: ListProjectsParams) => ['projects', 'list', params] as const,
  details: () => ['projects', 'detail'] as const,
  detail: (id: number) => ['projects', 'detail', id] as const,
  taskLink: () => ['projects', 'taskLink'] as const,
  editPage: () => ['projects', 'editPage'] as const,
}

export const authKeys = {
  all: ['auth'] as const,
  me: () => ['auth', 'me'] as const,
}

export const userKeys = {
  all: ['users'] as const,
  count: () => ['users', 'count'] as const,
}

export const participantKeys = {
  all: ['participants'] as const,
  count: (taskId: number) => ['participants', 'count', taskId] as const,
  me: (taskId: number) => ['participants', 'me', taskId] as const,
}

export const markdownFileKeys = {
  all: ['markdownFiles'] as const,
  detail: (id: number) => ['markdownFiles', 'detail', id] as const,
}

export const announcementKeys = {
  all: ['announcements'] as const,
  list: () => ['announcements', 'list'] as const,
  detail: (id: number) => ['announcements', 'detail', id] as const,
}

export const globalSearchKeys = {
  all: ['globalSearch'] as const,
  search: (params: GlobalSearchRequestDTO) =>
    ['globalSearch', 'search', params] as const,
}
