export const PROJECTS_PAGE_PARAM = 'page'
export const PROJECTS_QUERY_PARAM = 'query'
const PROJECTS_PAGE_PATTERN = /^[1-9]\d*$/

export function parseProjectsPage(raw: string | null): number {
  if (raw == null || !PROJECTS_PAGE_PATTERN.test(raw)) return 1
  const page = Number(raw)
  return Number.isSafeInteger(page) && page > 0 ? page : 1
}

export function parseProjectsQuery(raw: string | null): string {
  return raw?.trim() ?? ''
}

export function projectsUrlNeedsNormalization(
  params: URLSearchParams,
  page: number,
  query: string,
): boolean {
  const expectedPage = page > 1 ? String(page) : null
  const expectedQuery = query !== '' ? query : null
  return params.get(PROJECTS_PAGE_PARAM) !== expectedPage ||
    params.get(PROJECTS_QUERY_PARAM) !== expectedQuery
}

export function buildProjectsSearchParams(
  current: URLSearchParams,
  page: number,
  query: string,
): URLSearchParams {
  const next = new URLSearchParams(current)
  if (page > 1) next.set(PROJECTS_PAGE_PARAM, String(page))
  else next.delete(PROJECTS_PAGE_PARAM)
  const trimmed = query.trim()
  if (trimmed !== '') next.set(PROJECTS_QUERY_PARAM, trimmed)
  else next.delete(PROJECTS_QUERY_PARAM)
  return next
}
