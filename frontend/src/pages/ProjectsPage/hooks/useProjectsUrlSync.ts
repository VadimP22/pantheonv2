import { useCallback, useEffect, useRef } from 'react'
import { useNavigationType, useSearchParams } from 'react-router-dom'
import {
  buildProjectsSearchParams,
  parseProjectsPage,
  parseProjectsQuery,
  PROJECTS_PAGE_PARAM,
  PROJECTS_QUERY_PARAM,
  projectsUrlNeedsNormalization,
} from '../../../features/Project/lib/projectsUrl.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'

type NavigationKind = ReturnType<typeof useNavigationType>

interface PageNavigationOptions {
  replace?: boolean
}

interface ResolvedProjectsView {
  query: string
  page: number
}

function resolveProjectsView(
  searchParams: URLSearchParams,
  navigationType: NavigationKind,
): ResolvedProjectsView {
  const hasPage = searchParams.has(PROJECTS_PAGE_PARAM)
  const hasQuery = searchParams.has(PROJECTS_QUERY_PARAM)
  if (navigationType === 'PUSH' && !hasPage && !hasQuery) {
    const store = useProjectsViewStore.getState()
    if (store.page !== 1 || store.query !== '') {
      return { query: store.query, page: store.page }
    }
  }
  return {
    query: parseProjectsQuery(searchParams.get(PROJECTS_QUERY_PARAM)),
    page: parseProjectsPage(searchParams.get(PROJECTS_PAGE_PARAM)),
  }
}

export function useProjectsUrlSync() {
  const navigationType = useNavigationType()
  const [searchParams, setSearchParams] = useSearchParams()
  const view = resolveProjectsView(searchParams, navigationType)
  const skipSyncRef = useRef(false)

  useEffect(() => {
    if (skipSyncRef.current) {
      skipSyncRef.current = false
      return
    }
    const state = useProjectsViewStore.getState()
    if (state.query !== view.query || state.page !== view.page) {
      state.syncView(view.query, view.page)
    }
    if (projectsUrlNeedsNormalization(searchParams, view.page, view.query)) {
      setSearchParams(
        (prev) => buildProjectsSearchParams(prev, view.page, view.query),
        { replace: true },
      )
    }
  }, [searchParams, setSearchParams, view.page, view.query])

  const handleQueryChange = useCallback((value: string) => {
    const nextQuery = value.trim()
    if (view.query === nextQuery) return
    skipSyncRef.current = true
    useProjectsViewStore.getState().syncView(nextQuery, 1)
    setSearchParams(
      (prev) => buildProjectsSearchParams(prev, 1, nextQuery),
      { replace: true },
    )
  }, [setSearchParams, view.query])

  const handlePageChange = useCallback((
    nextPage: number,
    options?: PageNavigationOptions,
  ) => {
    const safePage = Number.isSafeInteger(nextPage) && nextPage > 0 ? nextPage : 1
    if (view.page === safePage) return
    skipSyncRef.current = true
    useProjectsViewStore.getState().syncView(view.query, safePage)
    setSearchParams(
      (prev) => buildProjectsSearchParams(prev, safePage, view.query),
      { replace: options?.replace ?? false },
    )
  }, [setSearchParams, view.page, view.query])

  return {
    query: view.query,
    page: view.page,
    handleQueryChange,
    handlePageChange,
  }
}
