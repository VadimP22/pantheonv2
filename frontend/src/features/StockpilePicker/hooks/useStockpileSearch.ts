import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { globalSearchKeys } from '../../../shared/api/keys.ts'
import type {
  GlobalSearchRequestDTO,
  GlobalSearchResultDTO,
} from '../../../shared/generated/dto.ts'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'

const SEARCH_CATEGORIES = ['stockpiles']
const SEARCH_DEBOUNCE_MS = 200
const STOCKPILES_SECTION_ID = 'stockpiles'

export interface UseStockpileSearchResult {
  options: GlobalSearchResultDTO[]
  isLoading: boolean
  isError: boolean
  isSuccess: boolean
}

export function useStockpileSearch(query: string): UseStockpileSearchResult {
  const rawTrimmed = query.trim()
  const debouncedQuery = useDebounce(query, SEARCH_DEBOUNCE_MS)
  const debouncedTrimmed = debouncedQuery.trim()
  const active = rawTrimmed.length > 0
  const isDebouncing = active && rawTrimmed !== debouncedTrimmed
  const params: GlobalSearchRequestDTO = {
    query: debouncedTrimmed,
    categories: SEARCH_CATEGORIES,
  }
  const queryResult = useQuery({
    queryKey: globalSearchKeys.search(params),
    queryFn: () => searchGlobal(params),
    enabled: active && !isDebouncing && debouncedTrimmed.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 0,
  })

  const isLoading =
    active && (isDebouncing || queryResult.isPending || queryResult.isFetching)
  const isError =
    active && !isDebouncing && !queryResult.isFetching && queryResult.isError
  const isSuccess =
    active &&
    !isDebouncing &&
    !queryResult.isPending &&
    !queryResult.isFetching &&
    !queryResult.isError &&
    queryResult.isSuccess

  const section = queryResult.data?.sections.find(
    (item) => item.id === STOCKPILES_SECTION_ID,
  )
  const options = isSuccess ? (section?.results ?? []) : []

  return { options, isLoading, isError, isSuccess }
}
