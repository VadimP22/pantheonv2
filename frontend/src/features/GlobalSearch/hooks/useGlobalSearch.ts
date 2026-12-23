import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { GlobalSearchFilterId } from '../../../entities/GlobalSearchComponents/ui/GlobalSearchDialog.tsx'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { globalSearchKeys } from '../../../shared/api/keys.ts'
import type { GlobalSearchRequestDTO } from '../../../shared/generated/dto.ts'
import { useDebouncedValue } from './useDebouncedValue.ts'

const SEARCH_ERROR = 'Не удалось выполнить поиск. Попробуйте ещё раз.'

const categoriesByFilter: Record<GlobalSearchFilterId, string[]> = {
  everywhere: [],
  projects: ['projects'],
  tasks: ['tasks'],
  stockpiles: ['stockpiles'],
}

export function useGlobalSearch(query: string, filter: GlobalSearchFilterId) {
  const debouncedQuery = useDebouncedValue(query, 300)
  const trimmed = debouncedQuery.trim()
  const rawTrimmed = query.trim()
  const isDebouncing = rawTrimmed !== trimmed
  const params: GlobalSearchRequestDTO = {
    query: trimmed,
    categories: categoriesByFilter[filter],
  }

  const { data, isPending, isFetching, isError } = useQuery({
    queryKey: globalSearchKeys.search(params),
    queryFn: () => searchGlobal(params),
    enabled: trimmed.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 0,
  })

  const active = rawTrimmed.length > 0
  const failed = active && !isDebouncing && isError

  return {
    sections: active ? (data?.sections ?? []) : [],
    isLoading: active && (isDebouncing || isPending),
    isFetching,
    isError: failed,
    errorMessage: failed ? SEARCH_ERROR : null,
  }
}
