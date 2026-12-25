import { useQuery } from '@tanstack/react-query'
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

export function useGlobalSearch(
  query: string,
  filter: GlobalSearchFilterId,
  isOpen = true,
) {
  const rawTrimmed = query.trim()
  const debouncedQuery = useDebouncedValue(
    query,
    300,
    !isOpen || rawTrimmed.length === 0,
  )
  const debouncedTrimmed = debouncedQuery.trim()
  const active = isOpen && rawTrimmed.length > 0
  const isDebouncing = active && rawTrimmed !== debouncedTrimmed
  const params: GlobalSearchRequestDTO = {
    query: rawTrimmed,
    categories: categoriesByFilter[filter],
  }

  const queryResult = useQuery({
    queryKey: globalSearchKeys.search(params),
    queryFn: () => searchGlobal(params),
    enabled:
      active &&
      !isDebouncing &&
      debouncedTrimmed.length > 0 &&
      rawTrimmed === debouncedTrimmed,
    staleTime: 0,
  })

  const isLoading =
    active &&
    (isDebouncing || queryResult.isPending || queryResult.isFetching)
  const isFetching =
    active && !isDebouncing && queryResult.isFetching
  const failed =
    active &&
    !isDebouncing &&
    !queryResult.isFetching &&
    queryResult.isError
  const settledSuccess =
    active &&
    !isDebouncing &&
    !queryResult.isPending &&
    !queryResult.isFetching &&
    !queryResult.isError &&
    queryResult.isSuccess

  return {
    sections: settledSuccess ? (queryResult.data?.sections ?? []) : [],
    isLoading,
    isFetching,
    isError: failed,
    errorMessage: failed ? SEARCH_ERROR : null,
  }
}
