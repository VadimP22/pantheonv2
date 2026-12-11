import type { ListProjectsParams } from './projects.ts'
import type { ListStockpilesParams } from './stockpile.ts'
import type { ListTasksParams } from './tasks.ts'
import type { ItemCompletionsParams } from './itemCompletions.ts'

/** Ключи TanStack Query для запросов к складам. */
export const stockpileKeys = {
  all: ['stockpiles'] as const,
  list: (params: ListStockpilesParams) => ['stockpiles', 'list', params] as const,
  detail: (id: number) => ['stockpiles', 'detail', id] as const,
}

/** Ключи TanStack Query для запросов ресурсов складов. */
export const stockpileResourceKeys = {
  all: ['stockpileResources'] as const,
  /**
   * Ключ списка ресурсов склада. Без query — 3-элементный ключ (полный список),
   * с непустым trimmed query — 4-элементный (поиск). Мутации депозита/вывода
   * инвалидируют `stockpileResourceKeys.all` — общий префикс обоих вариантов.
   */
  list: (stockpileId: number, query?: string) =>
    query
      ? (['stockpileResources', 'list', stockpileId, query] as const)
      : (['stockpileResources', 'list', stockpileId] as const),
}

/** Ключи TanStack Query для запросов задач. */
export const taskKeys = {
  all: ['tasks'] as const,
  list: (params: ListTasksParams) => ['tasks', 'list', params] as const,
  detail: (id: number) => ['tasks', 'detail', id] as const,
  delete: (id: number) => ['tasks', 'delete', id] as const,
}

/** Ключи TanStack Query для запросов локализаций предметов. */
export const itemLocalizationKeys = {
  all: ['itemLocalizations'] as const,
  detail: (lang: string, itemId: string) => ['itemLocalizations', 'detail', lang, itemId] as const,
}

/** Ключи TanStack Query для автодополнения названий предметов (substring search). */
export const itemCompletionKeys = {
  all: ['itemCompletions'] as const,
  list: (params: ItemCompletionsParams) => ['itemCompletions', 'list', params] as const,
}

/** Ключи TanStack Query для запросов проектов. */
export const projectKeys = {
  all: ['projects'] as const,
  list: (params: ListProjectsParams) => ['projects', 'list', params] as const,
  detail: (id: number) => ['projects', 'detail', id] as const,
}

/** Ключи TanStack Query для аутентификации. */
export const authKeys = {
  all: ['auth'] as const,
  me: () => ['auth', 'me'] as const,
}

/** Ключи TanStack Query для запросов пользователей. */
export const userKeys = {
  all: ['users'] as const,
  count: () => ['users', 'count'] as const,
}

/** Ключи TanStack Query для участников задач. */
export const participantKeys = {
  all: ['participants'] as const,
  count: (taskId: number) => ['participants', 'count', taskId] as const,
  me: (taskId: number) => ['participants', 'me', taskId] as const,
}

/** Ключи TanStack Query для markdown-файлов. */
export const markdownFileKeys = {
  all: ['markdownFiles'] as const,
  detail: (id: number) => ['markdownFiles', 'detail', id] as const,
}

/** Ключи TanStack Query для объявлений. */
export const announcementKeys = {
  all: ['announcements'] as const,
  list: () => ['announcements', 'list'] as const,
  detail: (id: number) => ['announcements', 'detail', id] as const,
}
