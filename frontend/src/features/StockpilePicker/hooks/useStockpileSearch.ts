import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { globalSearchKeys } from '../../../shared/api/keys.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import type {
  GlobalSearchRequestDTO,
  GlobalSearchResponseDTO,
  GlobalSearchResultDTO,
  StockpileDTO,
} from '../../../shared/generated/dto.ts'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'

const SEARCH_CATEGORIES = ['stockpiles']
const SEARCH_DEBOUNCE_MS = 200
const STOCKPILES_SECTION_ID = 'stockpiles'
const PAGE_SIZE = 100
const PICKER_LIST_KEY = ['stockpiles', 'list', 'picker'] as const

export interface UseStockpileSearchResult {
  options: GlobalSearchResultDTO[]
  isLoading: boolean
  isError: boolean
  isSuccess: boolean
}

function toSearchResult(stockpile: StockpileDTO): GlobalSearchResultDTO {
  return {
    id: String(stockpile.id),
    kind: 'stockpile',
    glyph: stockpile.icon_name,
    title: stockpile.name,
    description: '',
    meta: stockpile.dimension,
  }
}

async function fetchAllStockpiles(): Promise<GlobalSearchResultDTO[]> {
  const first = await listStockpiles({ page: 1, pageSize: PAGE_SIZE })
  const remainingPages =
    first.total_pages > 1
      ? await Promise.all(
          Array.from({ length: first.total_pages - 1 }, (_, index) =>
            listStockpiles({ page: index + 2, pageSize: PAGE_SIZE }),
          ),
        )
      : []
  return [first, ...remainingPages].flatMap((page) => page.items).map(toSearchResult)
}

export function useStockpileSearch(query: string, active = true): UseStockpileSearchResult {
  const rawTrimmed = query.trim()
  const debouncedQuery = useDebounce(query, SEARCH_DEBOUNCE_MS)
  const debouncedTrimmed = debouncedQuery.trim()
  const isBlank = rawTrimmed.length === 0
  const isDebouncing = !isBlank && rawTrimmed !== debouncedTrimmed
  const effectiveQuery = isBlank ? '' : debouncedTrimmed
  const isSearch = effectiveQuery.length > 0
  const params: GlobalSearchRequestDTO = {
    query: effectiveQuery,
    categories: SEARCH_CATEGORIES,
  }
  const queryResult = useQuery({
    queryKey: isSearch ? globalSearchKeys.search(params) : PICKER_LIST_KEY,
    queryFn: async (): Promise<GlobalSearchResponseDTO> => {
      if (isSearch) {
        return searchGlobal(params)
      }
      const results = await fetchAllStockpiles()
      return {
        sections: [{ id: STOCKPILES_SECTION_ID, title: 'Склады', results }],
      }
    },
    enabled: active && !isDebouncing,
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
