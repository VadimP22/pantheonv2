import { useQuery } from '@tanstack/react-query'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { globalSearchKeys } from '../../../shared/api/keys.ts'
import type { GlobalSearchRequestDTO } from '../../../shared/generated/dto.ts'

const PROJECT_CATEGORIES: string[] = ['projects']

export function useProjectSuggestions(query: string) {
  const trimmed = query.trim()
  const params: GlobalSearchRequestDTO = {
    query: trimmed,
    categories: PROJECT_CATEGORIES,
  }
  return useQuery({
    queryKey: globalSearchKeys.search(params),
    queryFn: () => searchGlobal(params),
    enabled: trimmed.length > 0,
    staleTime: 0,
  })
}
